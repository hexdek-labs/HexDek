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
			continue
		}
		if _, ok := st.Modification.Args[0].(*gameast.Modification); !ok {
			return gameast.Filter{}, false // the body is a typed effect: the normal gate reads it
		}
		raw := strings.ToLower(strings.TrimSpace(st.Raw))
		if !strings.HasPrefix(raw, "target ") {
			return gameast.Filter{}, false
		}
		if i := strings.Index(raw, ". "); i >= 0 {
			raw = raw[:i]
		}
		// "target artifact or creature's owner" (Lost in Space), "target
		// spell or permanent": the phrase reader would keep only the first
		// type.
		if loc := placeholderTargetRE.FindStringIndex(raw); loc == nil || strings.HasPrefix(raw[loc[1]:], " or ") {
			return gameast.Filter{}, false
		}
		return placeholderTargetFilter(raw)
	}
	return gameast.Filter{}, false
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
