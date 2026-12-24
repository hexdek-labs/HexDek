package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// cast_timing_restriction.go — #1291 (Take the Bait cast in its
// controller's own draw step). "Cast this spell only during combat / an
// opponent's turn / the declare blockers step / …" parses to a
// cast_timing_restriction Modification that nothing read, so every such
// spell (42 nodes in the prod corpus) could be cast at any time its
// type allowed. CastTimingRestrictionOK evaluates the restriction against
// the current turn, phase and step. A wording it does not recognise is
// allowed, exactly as before.

// castTimingRestrictionText returns the card's restriction text, lowercased.
func castTimingRestrictionText(card *Card) string {
	if card == nil || card.AST == nil {
		return ""
	}
	for _, ab := range card.AST.Abilities {
		if st, ok := ab.(*gameast.Static); ok && st != nil && st.Modification != nil &&
			st.Modification.ModKind == "cast_timing_restriction" {
			return strings.ToLower(modArgString(st.Modification.Args, 0))
		}
	}
	return ""
}

func castTimingInCombat(gs *GameState) bool {
	return gs.Phase == "combat" || gs.Step == "beginning_of_combat" || gs.Step == "declare_attackers" ||
		gs.Step == "declare_blockers" || gs.Step == "combat_damage" || gs.Step == "first_strike_damage" ||
		gs.Step == "end_of_combat"
}

func castTimingBeforeBlockers(gs *GameState) bool {
	return gs.Step == "beginning_of_combat" || gs.Step == "declare_attackers"
}

func castTimingAfterBlockers(gs *GameState) bool {
	return gs.Step == "declare_blockers" || gs.Step == "combat_damage" ||
		gs.Step == "first_strike_damage" || gs.Step == "end_of_combat"
}

// seatAttackedNow reports whether a creature is attacking seat.
func seatAttackedNow(gs *GameState, seat int) bool {
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.Flags == nil || p.Flags["attacking"] == 0 {
				continue
			}
			if d, ok := AttackerDefender(p); ok && d == seat {
				return true
			}
		}
	}
	return false
}

// CastTimingRestrictionOK reports whether seat may cast card now under the
// card's own "cast this spell only …" restriction.
func CastTimingRestrictionOK(gs *GameState, seat int, card *Card) bool {
	r := castTimingRestrictionText(card)
	if r == "" || gs == nil {
		return true
	}
	yours := gs.Active == seat
	switch {
	case strings.Contains(r, "opponent's turn") && yours:
		return false
	case strings.Contains(r, "on your turn") && !yours:
		return false
	}
	switch {
	case strings.Contains(r, "declare attackers step"):
		if gs.Step != "declare_attackers" {
			return false
		}
		if strings.Contains(r, "attacked this step") && !seatAttackedNow(gs, seat) {
			return false
		}
	case strings.Contains(r, "declare blockers step"):
		if gs.Step != "declare_blockers" {
			return false
		}
	case strings.Contains(r, "after combat"):
		if gs.Phase != "postcombat_main" && gs.Step != "postcombat_main" && gs.Phase != "ending" {
			return false
		}
	case strings.Contains(r, "combat"):
		if !castTimingInCombat(gs) {
			return false
		}
		if strings.Contains(r, "before blockers") && !castTimingBeforeBlockers(gs) {
			return false
		}
		if strings.Contains(r, "after blockers") && !castTimingAfterBlockers(gs) {
			return false
		}
	case strings.Contains(r, "after their upkeep"):
		if gs.Step == "untap" || gs.Step == "upkeep" {
			return false
		}
	case strings.Contains(r, "upkeep"):
		if gs.Step != "upkeep" {
			return false
		}
	case strings.Contains(r, "end step"):
		if gs.Step != "end" {
			return false
		}
	}
	return true
}
