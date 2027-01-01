package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// residual_any_number.go — text clauses whose count is the player's
// choice, resolved through the amount decision (amount_choice.go):
//
//	"sacrifice any number of <permanents>[, then draw that many cards]
//	 [. you gain N life for each <noun> sacrificed this way]"
//	     (Renounce, Reprocess, Pitiless Carnage, Scapeshift, God-Eternal
//	      Bontu, Plunge into Darkness's first mode)
//	"discard any number of [land/creature] cards[, then draw that many
//	 cards[ plus one]]"  (Cavalier of Flame, Into the Night, Celes)
//
// The number chosen is recorded on the effect chain, so a following
// "draw a card for each permanent sacrificed this way", "you gain that
// much life" or "deals that much damage" reads it.

var (
	reAnySacrifice = regexp.MustCompile(`^(?:you may )?sacrifice any number of (other )?(.+?)(?: you control)?` +
		`(?:,? then draw that many cards|\. you gain (\d+) life for each [a-z ]+? sacrificed this way)?$`)
	reLookThatMany = regexp.MustCompile(`^look at that many cards from the top of your library\. put one of those cards into your hand( and exile the rest)?$`)
	reAnyDiscard   = regexp.MustCompile(`^(?:you may )?discard any number of (?:(land|creature|nonland) )?cards` +
		`(?:,? then draw that many cards( plus one)?)?$`)
)

func resolveAnyNumberResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || src == nil {
		return false
	}
	s := strings.TrimRight(strings.ToLower(strings.TrimSpace(raw)), ". ")
	if m := reAnySacrifice.FindStringSubmatch(s); m != nil {
		return resolveAnySacrifice(gs, src, m[1] != "", m[2], s, m[3])
	}
	if m := reLookThatMany.FindStringSubmatch(s); m != nil {
		return resolveLookThatMany(gs, src, m[1] != "")
	}
	if m := reAnyDiscard.FindStringSubmatch(s); m != nil {
		per := ""
		if strings.Contains(s, "then draw") {
			per = "draw"
		}
		return resolveAnyDiscard(gs, src, m[1], per, strings.Contains(s, "then draw"), m[2] != "")
	}
	return false
}

// anyNumberNoun turns "artifacts, creatures, and/or lands", "untapped
// forests", "permanents" into the singular phrase sacFilterFromPhrase reads.
func anyNumberNoun(phrase string) string {
	p := strings.NewReplacer("and/or", "or", ",", " ").Replace(phrase)
	var out []string
	for _, w := range strings.Fields(p) {
		if w == "and" {
			w = "or"
		}
		if s := strings.TrimSuffix(w, "s"); w != "or" && sacNouns[s] {
			w = s
		}
		out = append(out, w)
	}
	return strings.Join(out, " ")
}

func resolveAnySacrifice(gs *GameState, src *Permanent, other bool, noun, whole, lifeEach string) bool {
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	match, ok := sacFilterFromPhrase(gs, anyNumberNoun(noun))
	if !ok {
		return false
	}
	var cands []*Permanent
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.PhasedOut || (other && p == src) || !match(p) {
			continue
		}
		cands = append(cands, p)
	}
	sortSacrificeCandidates(gs, cands)
	per := anyNumberPer(src, whole)
	if lifeEach != "" {
		per = "life"
	}
	n := chooseAmount(gs, seat, AmountRequest{Card: src.Card, Kind: "sacrifice", Min: 0, Max: len(cands), Per: per, Permanents: cands})
	sacrificed := 0
	for _, p := range cands[:n] {
		chainRecordSacrificed(gs, p)
		if sacrificePermanentImpl(gs, p, src, "any_number") {
			sacrificed++
		}
	}
	chainSetChosenAmount(gs, sacrificed)
	if strings.Contains(whole, "then draw that many cards") {
		for i := 0; i < sacrificed; i++ {
			if _, ok := gs.drawOne(seat); !ok {
				break
			}
		}
	}
	if lifeEach != "" {
		if each, err := strconv.Atoi(lifeEach); err == nil && sacrificed > 0 {
			GainLife(gs, seat, each*sacrificed, sourceName(src))
		}
	}
	return true
}

func resolveAnyDiscard(gs *GameState, src *Permanent, kind, per string, draw, plusOne bool) bool {
	seat := controllerSeat(src)
	if gs == nil {
		return false
	}
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	var cands []*Card
	for _, c := range gs.Seats[seat].Hand {
		if c == nil {
			continue
		}
		switch kind {
		case "land":
			if !cardHasType(c, "land") {
				continue
			}
		case "creature":
			if !cardHasType(c, "creature") {
				continue
			}
		case "nonland":
			if cardHasType(c, "land") {
				continue
			}
		}
		cands = append(cands, c)
	}
	sortDiscardCandidates(cands)
	var card *Card
	if src != nil {
		card = src.Card
	}
	n := chooseAmount(gs, seat, AmountRequest{Card: card, Kind: "discard", Min: 0, Max: len(cands), Per: per, Cards: cands})
	// The n least valuable candidates (lands first): the count is the
	// player's decision, and its default is counted on that order.
	picks := cands[:n]
	for _, c := range append([]*Card(nil), picks...) {
		DiscardCard(gs, c, seat)
	}
	chainSetChosenAmount(gs, n)
	if draw {
		total := n
		if plusOne {
			total++
		}
		for i := 0; i < total; i++ {
			if _, ok := gs.drawOne(seat); !ok {
				break
			}
		}
	}
	return true
}

// anyNumberPer guesses what each unit buys from the card's text.
func anyNumberPer(src *Permanent, whole string) string {
	text := whole
	if src != nil && src.Card != nil {
		text += " " + OracleTextLower(src.Card)
	}
	switch {
	case strings.Contains(text, "that many land cards") || strings.Contains(text, "that many basic land"):
		return "replace"
	case strings.Contains(text, "draw that many") || strings.Contains(text, "draw a card for each"):
		return "draw"
	case strings.Contains(text, "that much damage"):
		return "damage"
	case strings.Contains(text, "life for each") || strings.Contains(text, "that much life"):
		return "life"
	case strings.Contains(text, "+1/+1 counter"):
		return "counters"
	}
	return ""
}

// resolveLookThatMany: "look at that many cards from the top of your
// library. Put one of those cards into your hand [and exile the rest]"
// (Plunge into Darkness, after "pay any amount of life"). "That many" is
// the amount recorded just before. The best card (a nonland, highest mana
// value) goes to hand; the rest are exiled now or kept for a following
// "exile the rest".
func resolveLookThatMany(gs *GameState, src *Permanent, exileNow bool) bool {
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	n := 0
	if ch := currentChain(gs); ch != nil && ch.hasLastAmount {
		n = ch.lastAmount
	}
	lib := gs.Seats[seat].Library
	if n > len(lib) {
		n = len(lib)
	}
	if n <= 0 {
		return true
	}
	looked := append([]*Card(nil), lib[:n]...)
	best := 0
	for i, c := range looked {
		b := looked[best]
		if (cardHasType(b, "land") && !cardHasType(c, "land")) ||
			(cardHasType(b, "land") == cardHasType(c, "land") && ManaCostOf(c) > ManaCostOf(b)) {
			best = i
		}
	}
	MoveCard(gs, looked[best], seat, "library", "hand", "look_pick")
	var rest []*Card
	for i, c := range looked {
		if i != best {
			rest = append(rest, c)
		}
	}
	if exileNow {
		for _, c := range rest {
			MoveCard(gs, c, seat, "library", "exile", "look_rest")
		}
		return true
	}
	if ch := currentChain(gs); ch != nil {
		ch.lookRest = rest
	}
	return true
}

// exileLookRest exiles the cards a look-and-pick left ("exile the rest").
func exileLookRest(gs *GameState, src *Permanent) {
	ch := currentChain(gs)
	if ch == nil || len(ch.lookRest) == 0 {
		return
	}
	seat := controllerSeat(src)
	for _, c := range ch.lookRest {
		owner := c.Owner
		if owner < 0 {
			owner = seat
		}
		MoveCard(gs, c, owner, "library", "exile", "look_rest")
	}
	ch.lookRest = nil
}
