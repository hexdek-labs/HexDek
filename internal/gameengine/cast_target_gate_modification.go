package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// cast_target_gate_modification.go — the required target of a spell whose
// body exported as an untyped Modification ("Target creature phases out":
// Galadriel's Dismissal's phase_out_typed). The announcement gate reads
// targets off typed effects' filters, so a Modification body carried none
// and the spell was cast with no legal target (tape r10 g902: Galadriel's
// Dismissal on turn 1 with no creature anywhere). CR 601.2c.
//
// Read conservatively: only a body sentence that STARTS with its target
// ("target creature phases out", "target creature can't block this turn")
// is gated, through the same target phrase reader as placeholder spells.

// modificationSpellTargetFilter returns the required target of card's
// spell body when that body is a Modification whose sentence starts with
// "target ...".
func modificationSpellTargetFilter(card *Card) (gameast.Filter, bool) {
	if card == nil || card.AST == nil || !(cardHasType(card, "instant") || cardHasType(card, "sorcery")) {
		return gameast.Filter{}, false
	}
	for _, ab := range card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || len(st.Modification.Args) == 0 {
			continue
		}
		if st.Modification.ModKind != "typed_spell_effect" && st.Modification.ModKind != "spell_effect" {
			// A spell body exported straight as a kind with string args
			// ("Target creature you control gains protection from the
			// color of your choice": Emerge Unscathed's
			// protection_from_scope) is read the same way when its
			// sentence starts with its target. It was cast, and
			// rebound-cast, with no creature (tapes r16 g1502, r17 g1602).
			if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(st.Raw)), "target ") || modArgsHaveEffect(st.Modification.Args) {
				continue
			}
		} else if _, ok := st.Modification.Args[0].(*gameast.Modification); !ok {
			return gameast.Filter{}, false // the body is a typed effect: the normal gate reads it
		}
		// "target artifact or creature's owner" (Lost in Space) is refused
		// by leadingTargetFilter (activation_target_gate.go).
		return leadingTargetFilter(st.Raw)
	}
	return gameast.Filter{}, false
}

// modArgsHaveEffect: some arg is a typed effect (the normal gate reads
// those).
func modArgsHaveEffect(args []interface{}) bool {
	for _, a := range args {
		if _, ok := a.(gameast.Effect); ok {
			return true
		}
	}
	return false
}

// kickedInsteadAffordable: card has "if this spell was kicked, ...
// instead" (the kicked spell needs a different target) and seatIdx can
// pay its mana cost plus kicker now, so the unkicked target isn't required.
func kickedInsteadAffordable(gs *GameState, seatIdx int, card *Card) bool {
	if card == nil || card.AST == nil || !HasKickerKeyword(card) {
		return false
	}
	insteadLine := false
	for _, ab := range card.AST.Abilities {
		if st, ok := ab.(*gameast.Static); ok {
			raw := strings.ToLower(st.Raw)
			if strings.Contains(raw, "kicked") && strings.Contains(raw, "instead") {
				insteadLine = true
				break
			}
		}
	}
	if !insteadLine || gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return false
	}
	return EnsureTypedPool(gs.Seats[seatIdx]).Total() >= manaCostOf(card)+KickerCost(card)
}
