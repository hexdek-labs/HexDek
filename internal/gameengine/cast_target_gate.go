package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// reChooseNGraveyardCreatures is the exporter's "choose-n-gy-creatures"
// sentence: "choose two target creature cards in your graveyard"
// (Victimize, Sinister Waltz).
var reChooseNGraveyardCreatures = regexp.MustCompile(`^choose (a|one|two|three|four|five|\d+) target creature cards? in your graveyards?$`)

// chosenGraveyardCreatureTargetsExist: a spell that chooses N target
// creature cards in its caster's graveyard needs N of them to be cast
// (CR 601.2c; #1507: Victimize was cast with one creature card, or none).
func chosenGraveyardCreatureTargetsExist(gs *GameState, seatIdx int, card *Card) bool {
	if gs == nil || card == nil || card.AST == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return true
	}
	for _, ab := range card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "choose-n-gy-creatures" {
			continue
		}
		m := reChooseNGraveyardCreatures.FindStringSubmatch(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(st.Raw)), "."))
		if m == nil {
			continue
		}
		need, ok := chooseCountWord(m[1])
		if !ok || need <= 0 {
			continue
		}
		have := 0
		for _, c := range gs.Seats[seatIdx].Graveyard {
			if c != nil && cardHasType(c, "creature") {
				have++
			}
		}
		if have < need {
			return false
		}
	}
	return true
}

func chooseCountWord(w string) (int, bool) {
	switch w {
	case "a", "one":
		return 1, true
	case "two":
		return 2, true
	case "three":
		return 3, true
	case "four":
		return 4, true
	case "five":
		return 5, true
	}
	n := 0
	for _, r := range w {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	return n, n > 0
}

// cast_target_gate.go — #1291: a spell that requires a target can't be
// cast without one.
//
// CastSpell validated targets only when the caller passed some; nothing
// checked that a required target existed, so the AI cast Rapid
// Hybridization with no creature anywhere and it fizzled. The gate asks
// the same legal sets the announcement uses (announce_targets.go) — plus
// a matching graveyard card for card-in-graveyard targets, the same
// allowance the resolution-time fizzle check makes — and refuses the cast
// before any cost is paid when none exists. Shapes the announcement does
// not enumerate (multi-target, forced references) are never refused.

// requiredCastTargetsExist: every required single target of the spell's
// body (the effect itself, or each sentence of a multi-sentence body —
// "Destroy target creature. That creature's controller creates …") has at
// least one legal choice.
func requiredCastTargetsExist(gs *GameState, seatIdx int, card *Card, eff gameast.Effect) bool {
	// A modal text spell needs enough modes with legal targets
	// (modal_text_legality.go: Kolaghan's Command).
	if !modalTextCastable(gs, seatIdx, card) {
		return false
	}
	// "Counter target spell" with nothing on the stack (counter_cast_gate.go).
	if counterBodyNeedsSpell(eff) && !stackHasCounterableSpell(gs) {
		return false
	}
	// A placeholder spell's target lives only in its oracle text
	// (placeholder_targets.go: Reality Shift, Distortion Strike).
	if f, ok := placeholderSpellTargetFilter(card); ok && !hasLegalCastTarget(gs, seatIdx, card, f) {
		return false
	}
	// A Modification body that starts with its target ("target creature
	// phases out"; cast_target_gate_modification.go).
	if f, ok := modificationSpellTargetFilter(card); ok && !hasLegalCastTarget(gs, seatIdx, card, f) &&
		!kickedInsteadAffordable(gs, seatIdx, card) {
		return false
	}
	if !chosenGraveyardCreatureTargetsExist(gs, seatIdx, card) {
		return false
	}
	if !reanimateCastTargetsExist(gs, seatIdx, card) {
		return false
	}
	// An Aura spell targets what it will enchant (aura_cast_gate.go).
	if !auraCastTargetExists(gs, seatIdx, card) {
		return false
	}
	if eff == nil {
		return true
	}
	// A Choice-bodied modal spell needs a mode it can legally choose
	// (choice_mode_legality.go: Soul Transfer with an empty graveyard).
	if node := castChoiceNode(gs, &Permanent{Card: card, Controller: seatIdx, Owner: seatIdx, Flags: map[string]int{}}, eff); node != nil {
		return len(legalChoiceOptions(gs, seatIdx, card, node)) > 0
	}
	return effectTargetsExist(gs, seatIdx, card, eff)
}

// effectTargetsExist: every required single target of eff (or of each
// step of a Sequence) has a legal choice.
func effectTargetsExist(gs *GameState, seatIdx int, card *Card, eff gameast.Effect) bool {
	if eff == nil {
		return true
	}
	effs := []gameast.Effect{eff}
	if seq, ok := eff.(*gameast.Sequence); ok {
		effs = seq.Items
	}
	for _, e := range effs {
		if b, ok := e.(*gameast.Bounce); ok && filterHasExtra(b.Target, "from_graveyard") &&
			!graveyardReturnTargetExists(gs, seatIdx, b.Target) {
			return false
		}
		if x, ok := e.(*gameast.Exile); ok && filterHasExtra(x.Target, "from_graveyard") &&
			!graveyardReturnTargetExists(gs, seatIdx, x.Target) {
			return false
		}
		// "Create a token that's a copy of target creature you control"
		// (Cackling Counterpart, Quasiduplicate, Heat Shimmer, Spitting
		// Image ...): the copied creature is the spell's target. Cast by
		// flashback with no creature (tape r19 g1801 #1258).
		if ct, ok := e.(*gameast.CreateToken); ok && ct.IsCopyOf != nil &&
			isRequiredSingleTargetFilter(*ct.IsCopyOf) && !hasLegalCastTarget(gs, seatIdx, card, *ct.IsCopyOf) {
			return false
		}
		if f, ok := announceTargetFilter(&StackItem{Effect: e, Card: card, Controller: seatIdx}); ok &&
			!hasLegalCastTarget(gs, seatIdx, card, f) {
			return false
		}
	}
	return true
}

func hasLegalCastTarget(gs *GameState, seatIdx int, card *Card, f gameast.Filter) bool {
	if gs == nil {
		return true
	}
	switch f.Quantifier {
	case "", "one":
	default:
		return true
	}
	switch f.Base {
	case "equipped_creature", "equipped creature",
		"enchanted_creature", "enchanted creature",
		"enchanted_permanent", "enchanted_land", "enchanted",
		"self", "it", "this",
		"that_creature", "that creature",
		"this_creature", "this creature",
		"that_thing", "that", "them",
		"pronoun", "pronoun_it":
		return true
	}
	src := &Permanent{Card: card, Owner: card.Owner, Controller: seatIdx, Flags: map[string]int{}}
	if card != nil {
		src.Owner = card.Owner
	}
	switch {
	case isPlayerFilter(f):
		return len(legalSinglePlayerTargets(gs, f, seatIdx)) > 0
	case isAnyTargetShape(f):
		return len(legalAnyTargets(gs, seatIdx, src)) > 0
	}
	return len(legalSinglePermanentTargets(gs, f, seatIdx, src)) > 0 || cardTargetInGraveyard(gs, seatIdx, f)
}

// graveyardReturnTargetExists: a "return target [X] card from your
// graveyard to your hand" spell needs a matching card in that graveyard.
func graveyardReturnTargetExists(gs *GameState, seatIdx int, f gameast.Filter) bool {
	if gs == nil {
		return true
	}
	for i, s := range gs.Seats {
		if s == nil || s.LeftGame || (f.YouControl && i != seatIdx) || (f.OpponentControls && i == seatIdx) {
			continue
		}
		for _, c := range s.Graveyard {
			if cardMatchesFilter(c, f) {
				return true
			}
		}
	}
	return false
}
