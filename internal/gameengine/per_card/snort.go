package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerSnort wires Snort:
//
//	Each player may discard their hand and draw five cards. Then Snort deals 5
//	damage to each opponent who discarded their hand this way.
//	Flashback {5}{R}
//
// Not shared: 7 cards offer everyone a new hand; the choice for each player
// is in the card (see also Ruin Grinder).
func registerSnort(r *Registry) {
	r.OnResolve("Snort", func(gs *gameengine.GameState, it *gameengine.StackItem) {
		src := spellAsSource(it)
		var hurt []int
		for _, i := range gs.LivingSeats() {
			s := gs.Seats[i]
			mine := i == it.Controller
			if len(s.Library) <= 5 || mine && len(s.Hand) > 3 || !mine && (len(s.Hand) > 2 || s.Life <= 10) {
				continue
			}
			discardHandSnapshot(gs, i)
			gameengine.DrawCards(gs, i, 5, src)
			if !mine {
				hurt = append(hurt, i)
			}
		}
		for _, i := range hurt {
			damagePlayer(gs, i, 5, it.Card.DisplayName())
		}
	})
	castUseful("Snort", func(gs *gameengine.GameState, seat int, _ *gameengine.Card) bool {
		return len(gs.Seats[seat].Hand) <= 4
	})
}
