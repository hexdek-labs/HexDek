package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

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
	// A placeholder spell's target lives only in its oracle text
	// (placeholder_targets.go: Reality Shift, Distortion Strike).
	if f, ok := placeholderSpellTargetFilter(card); ok && !hasLegalCastTarget(gs, seatIdx, card, f) {
		return false
	}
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
	src := &Permanent{Card: card, Controller: seatIdx, Flags: map[string]int{}}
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
