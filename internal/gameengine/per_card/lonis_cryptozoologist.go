package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerLonisCryptozoologist wires Lonis, Cryptozoologist.
//
// Oracle text:
//
//	Whenever another nontoken creature you control enters, investigate.
//	{T}, Sacrifice X Clues: Target opponent reveals the top X cards of
//	their library. You may put a nonland permanent card with mana value
//	X or less from among them onto the battlefield under your control.
//	That player puts the rest on the bottom of their library in a random
//	order.
//
// Implementation: ETB-trigger creates a clue token. The activated
// {T}, sac X Clues ability is non-trivial — emitPartial.
func registerLonisCryptozoologist(r *Registry) {
	// The investigate trigger is registered once, in
	// investigate_consumers_r60.go (it also fires investigate triggers).
	// A second registration here made two Clues per creature.
	r.OnActivated("Lonis, Cryptozoologist", lonisActivated)
}

func lonisActivated(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "lonis_sac_clues_steal"
	if gs == nil || src == nil {
		return
	}
	if src.Tapped {
		return
	}
	src.Tapped = true
	emitPartial(gs, slug, src.Card.DisplayName(),
		"sac_x_clues_reveal_top_x_steal_permanent_unimplemented")
}
