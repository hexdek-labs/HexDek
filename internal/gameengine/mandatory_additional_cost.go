package gameengine

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Mandatory additional costs printed on a spell: "As an additional cost to
// cast this spell, sacrifice a creature." (Diabolic Intent, Village Rites,
// Deadly Dispute, Bone Splinters, Harrow, Demand Answers, ...).
//
// The parser keeps the sentence as a Static{additional_cost} node holding
// the raw text, and nothing read it: those spells were cast without the
// sacrifice / discard / life, including with nothing to sacrifice. An
// additional cost is paid with the mana cost (CR 118.8): CR 601.2b
// announces it, CR 601.2f adds it to the total cost, and CR 601.2h pays
// it. A cost the player lacks the resources for can't be paid (CR 118.3),
// so the spell can't be cast.
//
// Only shapes this file can pay exactly are recognised. Anything else
// (mana alternatives, X, qualifiers such as "with mana value X" or "that
// dealt damage this turn", optional "you may" costs) is left alone, so an
// unrecognised cost behaves as before.

type mandatoryCostOption struct {
	kind  string   // "sacrifice", "discard", "discard_random", "pay_life", "exile_graveyard"
	types []string // sacrifice: any-of type phrases; exile_graveyard: card type ("" = any)
	n     int
}

type mandatoryCost struct {
	raw     string
	options []mandatoryCostOption // pay any one (printed "or")
}

var (
	mandatoryCostPrefixRE = regexp.MustCompile(`^as an additional cost to cast this (spell|card), `)
	mandatorySacRE        = regexp.MustCompile(`^sacrifice (a|an|one|two|three) (.+)$`)
	mandatoryDiscardRE    = regexp.MustCompile(`^discard (a|one|two|three) cards?( at random)?$`)
	mandatoryLifeRE       = regexp.MustCompile(`^pay (\d+) life$`)
	mandatoryLifeXRE      = regexp.MustCompile(`^pay x life$`)
	mandatoryExileGYRE    = regexp.MustCompile(`^exile (a|an) (creature |artifact |land |instant or sorcery )?card from your graveyard$`)
)

var mandatoryCountWords = map[string]int{"a": 1, "an": 1, "one": 1, "two": 2, "three": 3}

// mandatorySacTypeWords are the single words a sacrifice phrase may be
// built from ("legendary creature", "green creature", "nonland permanent").
var mandatorySacTypeWords = map[string]bool{
	"creature": true, "creatures": true, "artifact": true, "artifacts": true,
	"land": true, "lands": true, "enchantment": true, "enchantments": true,
	"planeswalker": true, "permanent": true, "permanents": true,
	"nonland": true, "legendary": true, "white": true, "blue": true,
	"black": true, "red": true, "green": true,
}

// mandatorySacSubtypes are creature types seen in corpus sacrifice costs.
var mandatorySacSubtypes = map[string]bool{"goblin": true, "goblins": true}

func parseMandatoryCostOption(s string) (mandatoryCostOption, bool) {
	s = strings.TrimSpace(s)
	if m := mandatorySacRE.FindStringSubmatch(s); m != nil {
		n := mandatoryCountWords[m[1]]
		var types []string
		for _, phrase := range strings.Split(m[2], " or ") {
			phrase = strings.TrimSpace(phrase)
			words := strings.Fields(phrase)
			if len(words) == 0 {
				return mandatoryCostOption{}, false
			}
			for _, w := range words {
				if !mandatorySacTypeWords[w] && !mandatorySacSubtypes[w] {
					return mandatoryCostOption{}, false
				}
			}
			types = append(types, phrase)
		}
		return mandatoryCostOption{kind: "sacrifice", types: types, n: n}, true
	}
	if m := mandatoryDiscardRE.FindStringSubmatch(s); m != nil {
		kind := "discard"
		if m[2] != "" {
			kind = "discard_random"
		}
		return mandatoryCostOption{kind: kind, n: mandatoryCountWords[m[1]]}, true
	}
	if m := mandatoryLifeRE.FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1])
		return mandatoryCostOption{kind: "pay_life", n: n}, n > 0
	}
	if mandatoryLifeXRE.MatchString(s) {
		// The amount is the X announced while casting (CR 601.2b); see
		// chooseAdditionalCostLifeX.
		return mandatoryCostOption{kind: "pay_life_x"}, true
	}
	if m := mandatoryExileGYRE.FindStringSubmatch(s); m != nil {
		return mandatoryCostOption{kind: "exile_graveyard", types: []string{strings.TrimSpace(m[2])}, n: 1}, true
	}
	// "tap an untapped creature you control" (Collective Effort's escalate):
	// the tap_untapped_cost.go reader; tapping for a cost is not {T}, so a
	// summoning-sick creature can pay it.
	if c, ok := parseTapUntappedCost(s); ok && !c.other {
		return mandatoryCostOption{kind: "tap_untapped", types: []string{c.phrase}, n: c.n}, true
	}
	return mandatoryCostOption{}, false
}

// tapCostCandidates: seat's untapped permanents matching a tap_untapped
// option's noun phrase.
func tapCostCandidates(gs *GameState, seat *Seat, opt mandatoryCostOption) []*Permanent {
	if len(opt.types) == 0 {
		return nil
	}
	pred, ok := tapUntappedCost{n: opt.n, phrase: opt.types[0]}.predicate(gs, nil)
	if !ok {
		return nil
	}
	var out []*Permanent
	for _, p := range seat.Battlefield {
		if p != nil && !p.Tapped && !p.PhasedOut && pred(p) {
			out = append(out, p)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return gs.PowerOf(out[i]) < gs.PowerOf(out[j]) })
	return out
}

var mandatoryCostVerbRE = regexp.MustCompile(`^(sacrifice|discard|pay|exile) `)

// parseMandatoryCost parses one additional_cost sentence. Alternatives are
// joined by " or "; a segment that doesn't start with a cost verb belongs
// to the previous segment ("sacrifice an artifact or creature").
func parseMandatoryCost(raw string) (mandatoryCost, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.TrimSuffix(s, ".")
	s = mandatoryCostPrefixRE.ReplaceAllString(s, "")
	if s == "" || strings.Contains(s, "{") || strings.Contains(s, ".") || strings.HasPrefix(s, "you may") {
		return mandatoryCost{}, false
	}
	var segments []string
	for _, part := range strings.Split(s, " or ") {
		if len(segments) > 0 && !mandatoryCostVerbRE.MatchString(part) {
			segments[len(segments)-1] += " or " + part
			continue
		}
		segments = append(segments, part)
	}
	out := mandatoryCost{raw: raw}
	for _, seg := range segments {
		opt, ok := parseMandatoryCostOption(seg)
		if !ok {
			return mandatoryCost{}, false
		}
		out.options = append(out.options, opt)
	}
	return out, len(out.options) > 0
}

// mandatoryAdditionalCosts returns the recognised mandatory additional
// costs printed on card.
func mandatoryAdditionalCosts(card *Card) []mandatoryCost {
	if card == nil || card.AST == nil {
		return nil
	}
	var out []mandatoryCost
	for _, ab := range card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "additional_cost" {
			continue
		}
		raw := st.Raw
		if len(st.Modification.Args) > 0 {
			if s, ok := st.Modification.Args[0].(string); ok && s != "" {
				raw = s
			}
		}
		if c, ok := parseMandatoryCost(raw); ok {
			out = append(out, c)
		}
	}
	return out
}

func sacPhraseMatches(gs *GameState, p *Permanent, phrase string) bool {
	if p == nil || p.Card == nil {
		return false
	}
	for _, w := range strings.Fields(phrase) {
		w = strings.TrimSuffix(w, "s")
		switch w {
		case "permanent":
		case "nonland":
			if p.IsLand() {
				return false
			}
		case "creature":
			if !p.IsCreature() {
				return false
			}
		case "artifact":
			if !p.IsArtifact() {
				return false
			}
		case "land":
			if !p.IsLand() {
				return false
			}
		case "enchantment":
			if !p.IsEnchantment() {
				return false
			}
		case "planeswalker":
			if !p.IsPlaneswalker() {
				return false
			}
		case "legendary":
			if !p.IsLegendary() {
				return false
			}
		case "white", "blue", "black", "red", "green":
			code := map[string]string{"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G"}[w]
			if !CardHasColor(p.Card, code) {
				return false
			}
		default:
			if !p.hasType(w) {
				return false
			}
		}
	}
	return true
}

func sacCandidates(gs *GameState, seat *Seat, opt mandatoryCostOption) []*Permanent {
	var out []*Permanent
	for _, p := range seat.Battlefield {
		if p == nil || p.Controller != seat.Idx || p.PhasedOut {
			continue
		}
		for _, phrase := range opt.types {
			if sacPhraseMatches(gs, p, phrase) {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

func exileGraveyardCandidates(seat *Seat, opt mandatoryCostOption) []*Card {
	var out []*Card
	want := ""
	if len(opt.types) > 0 {
		want = opt.types[0]
	}
	for _, c := range seat.Graveyard {
		if c == nil {
			continue
		}
		switch want {
		case "":
			out = append(out, c)
		case "instant or sorcery":
			if cardHasType(c, "instant") || cardHasType(c, "sorcery") {
				out = append(out, c)
			}
		default:
			if cardHasType(c, want) {
				out = append(out, c)
			}
		}
	}
	return out
}

// canPayOption reports whether seat can pay opt now. spell is the card
// being cast (already off the hand when called from CastSpell; excluded
// from the discard count either way).
func canPayOption(gs *GameState, seat *Seat, spell *Card, opt mandatoryCostOption) bool {
	switch opt.kind {
	case "sacrifice":
		return len(sacCandidates(gs, seat, opt)) >= opt.n
	case "discard", "discard_random":
		n := 0
		for _, c := range seat.Hand {
			if c != nil && c != spell {
				n++
			}
		}
		return n >= opt.n
	case "pay_life":
		// CR 119.4: a player can pay life only if their life total is
		// greater than or equal to the payment.
		return seat.Life >= opt.n && (seat.Flags == nil || seat.Flags["life_cant_change"] <= 0)
	case "pay_life_x":
		// X may be 0, and paying 0 life is always possible (CR 119.4,
		// 107.1b); the X chosen is capped by the life total.
		return true
	case "exile_graveyard":
		return len(exileGraveyardCandidates(seat, opt)) >= opt.n
	case "tap_untapped":
		return len(tapCostCandidates(gs, seat, opt)) >= opt.n
	}
	return false
}

// CanPayMandatoryAdditionalCosts reports whether seatIdx can pay every
// recognised mandatory additional cost printed on card.
func CanPayMandatoryAdditionalCosts(gs *GameState, seatIdx int, card *Card) bool {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return true
	}
	seat := gs.Seats[seatIdx]
	for _, c := range mandatoryAdditionalCosts(card) {
		payable := false
		for _, opt := range c.options {
			if canPayOption(gs, seat, card, opt) {
				payable = true
				break
			}
		}
		if !payable {
			return false
		}
	}
	return true
}

func chooseSacrifice(gs *GameState, seat *Seat, candidates []*Permanent) *Permanent {
	if len(candidates) == 0 {
		return nil
	}
	if chooser, ok := seat.Hat.(SacrificeChooser); ok && len(candidates) > 1 {
		if p := chooser.ChooseSacrifice(gs, seat.Idx, nil, "additional_cost", candidates); p != nil {
			for _, c := range candidates {
				if c == p {
					return p
				}
			}
		}
	}
	// Default: tokens first, then the cheapest card.
	sorted := append([]*Permanent(nil), candidates...)
	sort.SliceStable(sorted, func(i, j int) bool {
		ti, tj := sorted[i].IsToken(), sorted[j].IsToken()
		if ti != tj {
			return ti
		}
		return sorted[i].Card.CMC < sorted[j].Card.CMC
	})
	return sorted[0]
}

// payMandatoryAdditionalCosts pays every recognised mandatory additional
// cost on card (CR 601.2h) and returns what was paid for CostMeta.
// Returns false if a cost could not be paid; the caller checked
// CanPayMandatoryAdditionalCosts first, so that means state changed.
//
// lifeX is the X announced for a "pay X life" cost (chooseAdditionalCostLifeX).
func payMandatoryAdditionalCosts(gs *GameState, seatIdx int, card *Card, lifeX int) (map[string]interface{}, bool) {
	costs := mandatoryAdditionalCosts(card)
	if len(costs) == 0 {
		return nil, true
	}
	seat := gs.Seats[seatIdx]
	meta := map[string]interface{}{"additional_cost_paid": true}
	for _, c := range costs {
		var opt *mandatoryCostOption
		for i := range c.options {
			if canPayOption(gs, seat, card, c.options[i]) {
				opt = &c.options[i]
				break
			}
		}
		if opt == nil {
			return meta, false
		}
		paid, ok := payCostOption(gs, seatIdx, card, *opt, lifeX, meta)
		if !ok {
			return meta, false
		}
		opt = &paid
		gs.LogEvent(Event{
			Kind:   "additional_cost_paid",
			Seat:   seatIdx,
			Source: card.DisplayName(),
			Amount: opt.n,
			Details: map[string]interface{}{
				"cost": c.raw,
				"paid": opt.kind,
				"rule": "601.2h",
			},
		})
	}
	return meta, true
}

// LifeXChooser is an optional Hat extension for "As an additional cost to
// cast this spell, pay X life" (Toxic Deluge, Fire Covenant, Hatred, Bond of
// Agony, Vicious Rivalry, Fix What's Broken, Necrologia). The mana cost has
// no {X}, so Hat.ChooseX — which is offered spare mana — does not fit: a
// greedy ChooseX would pay the whole life total. maxLife is the most the
// player can pay (CR 119.4).
type LifeXChooser interface {
	ChooseLifeX(gs *GameState, seatIdx int, card *Card, maxLife int) int
}

// hasPayLifeXCost reports whether card's printed mandatory additional cost
// is "pay X life".
func hasPayLifeXCost(card *Card) bool {
	for _, c := range mandatoryAdditionalCosts(card) {
		for _, o := range c.options {
			if o.kind == "pay_life_x" {
				return true
			}
		}
	}
	return false
}

// chooseAdditionalCostLifeX announces X for a "pay X life" additional cost
// while the spell is cast (CR 601.2b), before costs are paid. It returns 0
// for a spell without one, or whose mana cost already has {X} (then X is
// the mana X).
func chooseAdditionalCostLifeX(gs *GameState, seatIdx int, card *Card) int {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || ManaCostContainsX(card) || !hasPayLifeXCost(card) {
		return 0
	}
	seat := gs.Seats[seatIdx]
	maxLife := seat.Life
	if maxLife < 0 || (seat.Flags != nil && seat.Flags["life_cant_change"] > 0) {
		maxLife = 0
	}
	var x int
	if h, ok := seat.Hat.(LifeXChooser); ok {
		x = h.ChooseLifeX(gs, seatIdx, card, maxLife)
	} else {
		x = defaultLifeX(gs, seatIdx, card, maxLife)
	}
	return max(0, min(x, maxLife))
}

// defaultLifeX is the X a Hat without ChooseLifeX pays: enough to beat the
// toughest opposing creature for a -X/-X or X-damage spell (what the old
// Toxic Deluge handler chose), otherwise a quarter of the life total; never
// the whole life total.
func defaultLifeX(gs *GameState, seatIdx int, card *Card, maxLife int) int {
	text := OracleTextLower(card)
	x := maxLife / 4
	if strings.Contains(text, "-x/-x") || strings.Contains(text, "x damage") {
		x = 0
		for _, opp := range gs.Opponents(seatIdx) {
			for _, p := range gs.Seats[opp].Battlefield {
				if p != nil && gs.IsCreatureOf(p) {
					x = max(x, gs.ToughnessOf(p))
				}
			}
		}
	}
	return max(0, min(x, maxLife-1))
}

// payDiscardCost discards n cards other than card from seatIdx's hand as a
// cost: the player's picks (ChooseDiscard), topped up in hand order, or n
// at random. ok is false (nothing discarded) when the hand is too small.
func payDiscardCost(gs *GameState, seatIdx int, card *Card, n int, random bool) ([]*Card, bool) {
	seat := gs.Seats[seatIdx]
	hand := make([]*Card, 0, len(seat.Hand))
	for _, h := range seat.Hand {
		if h != nil && h != card {
			hand = append(hand, h)
		}
	}
	var picks []*Card
	if !random && seat.Hat != nil {
		picks = seat.Hat.ChooseDiscard(gs, seatIdx, hand, n)
	}
	if random && gs.Rng != nil {
		gs.Rng.Shuffle(len(hand), func(i, j int) { hand[i], hand[j] = hand[j], hand[i] })
	}
	// Keep only real hand cards, then top up in hand order.
	chosen := map[*Card]bool{}
	var final []*Card
	for _, p := range picks {
		for _, h := range hand {
			if p == h && !chosen[h] && len(final) < n {
				chosen[h] = true
				final = append(final, h)
			}
		}
	}
	for _, h := range hand {
		if len(final) >= n {
			break
		}
		if !chosen[h] {
			chosen[h] = true
			final = append(final, h)
		}
	}
	if len(final) < n {
		return nil, false
	}
	for _, d := range final {
		DiscardCard(gs, d, seatIdx)
	}
	return final, true
}

// payCostOption pays one non-mana cost option (sacrifice, discard, life,
// exile from graveyard, tap untapped permanents) for card, recording what
// was paid in meta. It returns the option as paid (pay X life carries the
// X) and false when it could not be paid.
func payCostOption(gs *GameState, seatIdx int, card *Card, opt mandatoryCostOption, lifeX int, meta map[string]interface{}) (mandatoryCostOption, bool) {
	seat := gs.Seats[seatIdx]
	switch opt.kind {
	case "sacrifice":
		for i := 0; i < opt.n; i++ {
			victim := chooseSacrifice(gs, seat, sacCandidates(gs, seat, opt))
			if victim == nil {
				return opt, false
			}
			cmc := victim.Card.CMC
			power := gs.PowerOf(victim)
			if !sacrificePermanentImpl(gs, victim, nil, "additional_cost") {
				return opt, false
			}
			if _, seen := meta["sacrificed_perm"]; !seen {
				meta["sacrificed_perm"] = victim
				meta["sac_cmc"] = cmc
				meta["sacrificed_power"] = power
			}
		}
	case "discard", "discard_random":
		final, ok := payDiscardCost(gs, seatIdx, card, opt.n, opt.kind == "discard_random")
		if !ok {
			return opt, false
		}
		meta["discarded_count"] = len(final)
	case "pay_life":
		LoseLife(gs, seatIdx, opt.n, card.DisplayName())
		meta["life_paid"] = opt.n
	case "pay_life_x":
		if lifeX > 0 {
			LoseLife(gs, seatIdx, lifeX, card.DisplayName())
		}
		meta["life_paid"] = lifeX
		opt = mandatoryCostOption{kind: opt.kind, n: lifeX}
	case "exile_graveyard":
		cands := exileGraveyardCandidates(seat, opt)
		if len(cands) < opt.n {
			return opt, false
		}
		for _, x := range cands[:opt.n] {
			MoveCard(gs, x, seatIdx, "graveyard", "exile", "additional_cost")
		}
	case "tap_untapped":
		cands := tapCostCandidates(gs, seat, opt)
		if len(cands) < opt.n {
			return opt, false
		}
		payTapUntappedCost(gs, seatIdx, &Permanent{Card: card, Controller: seatIdx, Owner: seatIdx}, cands[:opt.n])
	}
	return opt, true
}
