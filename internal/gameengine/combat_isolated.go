package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// hasCombatIsolatedStatic: p has the static "this creature can't block and
// can't be blocked" (ModKind combat_isolated — Changeling Outcast, #1322),
// read from its layer-effective abilities so an ability-removing effect
// (Humility) turns it off.
func hasCombatIsolatedStatic(gs *GameState, p *Permanent) bool {
	if p == nil || p.Card == nil {
		return false
	}
	var abs []gameast.Ability
	if gs != nil {
		abs = gs.AbilitiesOf(p)
	} else if p.Card.AST != nil {
		abs = p.Card.AST.Abilities
	}
	for _, ab := range abs {
		if st, ok := ab.(*gameast.Static); ok && st.Modification != nil && st.Modification.ModKind == "combat_isolated" {
			return true
		}
	}
	return false
}
