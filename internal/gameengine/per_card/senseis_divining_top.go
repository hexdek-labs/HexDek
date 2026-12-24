package per_card

import (
	"math/rand"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerSenseisDiviningTop wires up Sensei's Divining Top.
//
// Oracle text (current):
//
//	{1}: Look at the top three cards of your library, then put them back
//	in any order.
//	{T}: Draw a card, then put this artifact on top of its owner's
//	library.
//
// #1292: the handler was written from an older three-ability reading
// ({T} look, {T} draw, {1} return to hand). The engine pays the printed
// cost from the AST before the handler runs, so the draw ability found
// Top already tapped and returned without drawing, and the {1} look
// ability wrongly tapped Top. Ability indexes follow the card's AST:
// 0 = look, 1 = draw and put on top. Costs are the engine's job.
func registerSenseisDiviningTop(r *Registry) {
	r.OnActivated("Sensei's Divining Top", senseisDiviningTopActivate)
}

func senseisDiviningTopActivate(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	if gs == nil || src == nil {
		return
	}
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	s := gs.Seats[seat]
	switch abilityIdx {
	case 0:
		// Look at the top three and put them back in any order. No
		// ordering policy is exposed to the AI yet; reorder with the
		// game's seeded RNG.
		const slug = "senseis_top_look_three"
		n := 3
		if n > len(s.Library) {
			n = len(s.Library)
		}
		if n > 1 {
			rng := gs.Rng
			if rng == nil {
				rng = rand.New(rand.NewSource(1))
			}
			top := append([]*gameengine.Card(nil), s.Library[:n]...)
			rng.Shuffle(len(top), func(i, j int) { top[i], top[j] = top[j], top[i] })
			copy(s.Library[:n], top)
		}
		emit(gs, slug, src.Card.DisplayName(), map[string]interface{}{
			"seat":        seat,
			"viewed":      n,
			"library_len": len(s.Library),
		})
	case 1:
		// Draw, then put Top on top of its owner's library via
		// BouncePermanent (replacement effects, LTB triggers, commander
		// redirect).
		const slug = "senseis_top_draw_and_self_top"
		drawOne(gs, seat, src.Card.DisplayName())
		if !gameengine.BouncePermanent(gs, src, src, "library_top") {
			emitFail(gs, slug, src.Card.DisplayName(), "not_on_battlefield", nil)
			return
		}
		emit(gs, slug, src.Card.DisplayName(), map[string]interface{}{
			"seat":  seat,
			"owner": src.Owner,
		})
	}
}
