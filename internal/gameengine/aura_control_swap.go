package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// aura_control_swap.go — "You control enchanted creature / permanent /
// artifact" (Mind Control, Treachery, Confiscate, Dream Leash, Steal
// Artifact, Persuasion, Enslave + 27 more).
//
// The parser exports the clause as a Static aura_control_swap, which had no
// reader: the Aura stayed on the creature and nothing changed hands. It is
// a layer-2 control-changing effect (CR 613.1b) that lasts while the Aura
// is attached: the enchanted permanent comes under the Aura's controller,
// through the same reparent every steal uses (ApplyControlChange), with a
// source grant so the permanent goes back when the Aura leaves the
// battlefield (RevertControlForLeavingSource).

// applyAuraControlSwap takes control of the permanent p (an Aura with the
// clause) is attached to.
func applyAuraControlSwap(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil || p.AttachedTo == nil {
		return
	}
	if !hasAuraControlSwap(p.Card.AST) || IsFaceDown(p) || gs.HasLostAllAbilities(p) {
		return
	}
	target := p.AttachedTo
	old := target.Controller
	if old == p.Controller || !onSomeBattlefield(gs, target) {
		return
	}
	if !ApplyControlChange(gs, target, p.Controller) {
		return
	}
	RegisterSourceControlGrant(gs, target, old, p.Timestamp)
	gs.LogEvent(Event{
		Kind:   "gain_control",
		Seat:   p.Controller,
		Target: old,
		Source: p.Card.DisplayName(),
		Details: map[string]interface{}{
			"target_card": target.Card.DisplayName(),
			"rule":        "613.1b",
		},
	})
}

func hasAuraControlSwap(ast *gameast.CardAST) bool {
	for _, ab := range ast.Abilities {
		if st, ok := ab.(*gameast.Static); ok && st.Modification != nil && st.Modification.ModKind == "aura_control_swap" {
			return true
		}
	}
	return false
}
