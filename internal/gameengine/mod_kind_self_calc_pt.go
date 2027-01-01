package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// mod_kind_self_calc_pt.go — generic handler for the `self_calculated_pt`
// static scaffold KIND: a characteristic-defining ability that sets this
// creature's power and/or toughness equal to a dynamic game-state count
// (Tarmogoyf, Mortivore, Lhurgoyf, Masticore-of-X, *-equal-to-lands, …).
//
// Worker hex-dev-5, category: static + continuous effects.
//
// 185 corpus cards. The Modification's arg is a RAW phrase such as
// "~'s power and toughness are each equal to the number of lands you
// control". The parser left the `layer` tag null, so these fell through
// the registerASTStaticEffects gate and the creatures sat at their
// printed base (usually 0/0 or */* → 0/0) — inert.
//
// This registers a §613 layer-7 sublayer-"a" continuous effect whose
// ApplyFn recomputes the count on every gs.PowerOf / gs.ToughnessOf
// query (combat + SBA are layer-aware, so P/T-defining is honored —
// unlike keyword grants). We recognize the common count phrases and
// SKIP anything unrecognized (leaving it inert rather than guessing) —
// conservative + additive.

// selfCalcSpec describes a parsed self_calculated_pt phrase.
type selfCalcSpec struct {
	setPower     bool
	setToughness bool
	// toughPlus: "its toughness is equal to that number plus N"
	// (Cosmogoyf, Lhurgoyf, Polygoyf ...).
	toughPlus int
	count     func(gs *GameState, src *Permanent) int
}

// parseSelfCalcSpec parses the raw phrase into which stats it defines and
// a count function. Returns ok=false for unrecognized count sources.
func parseSelfCalcSpec(phrase string) (selfCalcSpec, bool) {
	p := strings.ToLower(phrase)
	var spec selfCalcSpec
	switch {
	case strings.Contains(p, "power and toughness"):
		spec.setPower, spec.setToughness = true, true
	case strings.Contains(p, "power is equal"), strings.Contains(p, "power are equal"):
		spec.setPower = true
		// "... and its toughness is equal to that number plus 1": the
		// toughness half was dropped, leaving Cosmogoyf at its printed
		// toughness 0 and dying to SBA (tape r7 g604).
		if m := selfCalcThatNumberPlusRE.FindStringSubmatch(p); m != nil {
			spec.setToughness = true
			spec.toughPlus = selfCalcSmallNumber(m[1])
		}
	case strings.Contains(p, "toughness is equal"), strings.Contains(p, "toughness are equal"):
		spec.setToughness = true
	default:
		return spec, false
	}

	cnt, ok := parseSelfCalcCount(p)
	if !ok {
		return spec, false
	}
	spec.count = cnt
	return spec, true
}

// parseSelfCalcCount maps a recognized count phrase to a counter func.
func parseSelfCalcCount(p string) (func(gs *GameState, src *Permanent) int, bool) {
	switch {
	case strings.Contains(p, "basic land type") && strings.Contains(p, "among lands you control"):
		// Domain: the basic land types among the controller's lands.
		return func(gs *GameState, src *Permanent) int {
			return domainCount(gs, controllerSeat(src))
		}, true

	case strings.Contains(p, "total mana value of other permanents you control"),
		strings.Contains(p, "total mana value of permanents you control"):
		// Summon: Bahamut's Mega Flare.
		others := strings.Contains(p, "other permanents")
		return func(gs *GameState, src *Permanent) int {
			if src == nil || src.Controller < 0 || src.Controller >= len(gs.Seats) || gs.Seats[src.Controller] == nil {
				return 0
			}
			n := 0
			for _, q := range gs.Seats[src.Controller].Battlefield {
				if q == nil || q.Card == nil || q.PhasedOut || (others && q == src) {
					continue
				}
				// The permanent's mana value: manaCostOf falls back to an
				// activated ability's cost, which counted a land's "{2}{W}
				// {W}, {T}: ..." as mana value 4 (tape r10 g904 dealt 9
				// for a board whose real total was 3).
				n += q.ManaValue()
			}
			return n
		}, true

	case strings.Contains(p, "opponents you have"), strings.Contains(p, "opponent you have"):
		// Embereth Skyblazer (#1468): opponents still in the game.
		return func(gs *GameState, src *Permanent) int {
			if src == nil {
				return 0
			}
			return residualLiveOpponents(gs, src.Controller)
		}, true

	case strings.Contains(p, "your life total"):
		return func(gs *GameState, src *Permanent) int {
			if src == nil || src.Controller < 0 || src.Controller >= len(gs.Seats) {
				return 0
			}
			return gs.Seats[src.Controller].Life
		}, true

	case strings.Contains(p, "cards you own in exile"):
		// Cosmogoyf: every exiled card its controller owns, whichever
		// seat's exile zone holds it.
		return func(gs *GameState, src *Permanent) int {
			if src == nil {
				return 0
			}
			n := 0
			for _, s := range gs.Seats {
				if s == nil {
					continue
				}
				for _, c := range s.Exile {
					if c != nil && c.Owner == src.Controller {
						n++
					}
				}
			}
			return n
		}, true

	case strings.Contains(p, "cards in your hand"):
		return func(gs *GameState, src *Permanent) int { return countCardsInZone(gs, src, "hand", "you") }, true

	case strings.Contains(p, "card types among cards in all graveyards"),
		strings.Contains(p, "card types among cards in your graveyard"):
		allGY := strings.Contains(p, "all graveyards")
		return func(gs *GameState, src *Permanent) int { return countDistinctCardTypesInGraveyards(gs, src, allGY) }, true

	case strings.Contains(p, "creature cards in all graveyards"):
		return func(gs *GameState, src *Permanent) int { return countGraveyardCards(gs, src, true, true, "") }, true
	case strings.Contains(p, "creature cards in your graveyard"):
		return func(gs *GameState, src *Permanent) int { return countGraveyardCards(gs, src, false, true, "") }, true
	case strings.Contains(p, "land cards in your graveyard"):
		return func(gs *GameState, src *Permanent) int { return countGraveyardCards(gs, src, false, false, "land") }, true
	case strings.Contains(p, "cards in your graveyard"):
		return func(gs *GameState, src *Permanent) int { return countCardsInZone(gs, src, "graveyard", "you") }, true

	default:
		// "<noun> you control" battlefield count.
		if idx := strings.Index(p, "number of "); idx >= 0 {
			rest := p[idx+len("number of "):]
			if ci := strings.Index(rest, " you control"); ci >= 0 {
				noun := strings.TrimSpace(rest[:ci])
				if pred, ok := nounToPermPredicate(noun); ok {
					return func(gs *GameState, src *Permanent) int {
						if src == nil || src.Controller < 0 || src.Controller >= len(gs.Seats) {
							return 0
						}
						n := 0
						for _, q := range gs.Seats[src.Controller].Battlefield {
							if q != nil && pred(q) {
								n++
							}
						}
						return n
					}, true
				}
			}
		}
		return nil, false
	}
}

// nounToPermPredicate maps a (plural) battlefield noun to a predicate.
// Recognizes the card types, basic land types, "permanents", and a
// modest set of common creature subtypes; returns ok=false otherwise so
// the caller skips rather than guesses.
func nounToPermPredicate(noun string) (func(*Permanent) bool, bool) {
	n := strings.TrimSpace(noun)
	switch n { // irregular plurals ("the number of Elves you control")
	case "elves":
		n = "elf"
	case "dwarves":
		n = "dwarf"
	case "wolves":
		n = "wolf"
	}
	n = strings.TrimSuffix(n, "s") // depluralize
	switch n {
	case "permanent":
		return func(*Permanent) bool { return true }, true
	case "land":
		return func(p *Permanent) bool { return p.IsLand() }, true
	case "creature":
		return func(p *Permanent) bool { return p.IsCreature() }, true
	case "artifact":
		return func(p *Permanent) bool { return p.IsArtifact() }, true
	case "enchantment":
		return func(p *Permanent) bool { return p.IsEnchantment() }, true
	case "forest", "island", "swamp", "mountain", "plain":
		sub := n
		if sub == "plain" {
			sub = "plains"
		}
		return func(p *Permanent) bool { return p.IsLand() && permanentHasSubtype(p, sub) }, true
	case "elf", "goblin", "zombie", "vampire", "sliver", "dragon", "elemental", "soldier", "wizard", "snow permanent":
		sub := n
		if n == "snow permanent" {
			return func(p *Permanent) bool { return permanentHasSupertypeSnow(p) }, true
		}
		return func(p *Permanent) bool { return permanentHasSubtype(p, sub) }, true
	default:
		// Any other single-word noun is a subtype ("Spirits", "Sculptures",
		// "Treefolk"). Multi-word nouns ("artifacts and/or creatures",
		// "untapped creatures") stay unrecognised.
		if n != "" && strings.IndexFunc(n, func(r rune) bool { return r < 'a' || r > 'z' }) < 0 {
			sub := n
			return func(p *Permanent) bool {
				return p != nil && p.Card != nil && (cardHasType(p.Card, sub) || permanentHasSubtype(p, sub) ||
					permIsCreatureTypeByAbility(p, sub))
			}, true
		}
		return nil, false
	}
}

func permanentHasSupertypeSnow(p *Permanent) bool {
	if p == nil || p.Card == nil {
		return false
	}
	for _, t := range p.Card.Types {
		if t == "snow" {
			return true
		}
	}
	return false
}

// countGraveyardCards counts cards in graveyard(s). allGraveyards=false
// restricts to the controller's. creatureOnly / typeFilter narrow by card
// type ("" = any when creatureOnly is false).
func countGraveyardCards(gs *GameState, src *Permanent, allGraveyards, creatureOnly bool, typeFilter string) int {
	if src == nil {
		return 0
	}
	seats := []int{src.Controller}
	if allGraveyards {
		seats = seats[:0]
		for i := range gs.Seats {
			seats = append(seats, i)
		}
	}
	n := 0
	for _, si := range seats {
		if si < 0 || si >= len(gs.Seats) || gs.Seats[si] == nil || gs.Seats[si].LeftGame {
			continue
		}
		for _, c := range gs.Seats[si].Graveyard {
			if c == nil {
				continue
			}
			if creatureOnly && !cardHasType(c, "creature") {
				continue
			}
			if typeFilter != "" && !cardHasType(c, typeFilter) {
				continue
			}
			n++
		}
	}
	return n
}

// countDistinctCardTypesInGraveyards counts distinct CR §300.1 card types
// (the Tarmogoyf rule). allGraveyards=false restricts to the controller's.
func countDistinctCardTypesInGraveyards(gs *GameState, src *Permanent, allGraveyards bool) int {
	if src == nil {
		return 0
	}
	canonical := map[string]struct{}{
		"artifact": {}, "battle": {}, "creature": {}, "enchantment": {},
		"instant": {}, "land": {}, "planeswalker": {}, "sorcery": {},
		"kindred": {}, "tribal": {},
	}
	seats := []int{src.Controller}
	if allGraveyards {
		seats = seats[:0]
		for i := range gs.Seats {
			seats = append(seats, i)
		}
	}
	seen := map[string]struct{}{}
	for _, si := range seats {
		if si < 0 || si >= len(gs.Seats) || gs.Seats[si] == nil || gs.Seats[si].LeftGame {
			continue
		}
		for _, c := range gs.Seats[si].Graveyard {
			if c == nil {
				continue
			}
			for _, t := range c.Types {
				lt := strings.ToLower(t)
				if _, ok := canonical[lt]; ok {
					seen[lt] = struct{}{}
				}
			}
		}
	}
	return len(seen)
}

// registerSelfCalcPTStatic registers the layer-7a characteristic-defining
// continuous effect for a recognized self_calculated_pt phrase. Unknown
// phrases are skipped (left inert).
func registerSelfCalcPTStatic(gs *GameState, p *Permanent, args []interface{}) {
	if len(args) == 0 {
		return
	}
	phrase, ok := args[0].(string)
	if !ok || phrase == "" {
		return
	}
	spec, ok := parseSelfCalcSpec(phrase)
	if !ok {
		return
	}
	src := p
	applyFn := func(gs *GameState, _ *Permanent, chars *Characteristics) {
		if !charsHaveType(chars.Types, "creature") {
			return
		}
		n := spec.count(gs, src)
		if n < 0 {
			n = 0
		}
		if spec.setPower {
			chars.Power = n
			chars.BasePower = n
		}
		if spec.setToughness {
			chars.Toughness = n + spec.toughPlus
			chars.BaseToughness = n + spec.toughPlus
		}
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "a",
		Timestamp:      src.Timestamp,
		SourcePerm:     src,
		SourceCardName: src.Card.DisplayName(),
		ControllerSeat: src.Controller,
		HandlerID:      layerHandlerKey("ast-self-calc-pt", src),
		Predicate:      func(_ *GameState, t *Permanent) bool { return t == src },
		ApplyFn:        applyFn,
	})
}

var selfCalcThatNumberPlusRE = regexp.MustCompile(`toughness is equal to that number plus (\d+|one|two|three)`)

func selfCalcSmallNumber(w string) int {
	switch w {
	case "one":
		return 1
	case "two":
		return 2
	case "three":
		return 3
	}
	n, _ := strconv.Atoi(w)
	return n
}

// domainCount is the number of basic land types among the lands seat
// controls (domain, CR 207.2c ability word; CR 205.3i basic land types).
func domainCount(gs *GameState, seat int) int {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	n := 0
	for _, t := range []string{"plains", "island", "swamp", "mountain", "forest"} {
		for _, p := range gs.Seats[seat].Battlefield {
			if p != nil && !p.PhasedOut && gs.HasTypeOf(p, "land") && (gs.HasSubtypeOf(p, t) || cardHasType(p.Card, t)) {
				n++
				break
			}
		}
	}
	return n
}
