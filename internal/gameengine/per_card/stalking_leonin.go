package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerStalkingLeonin wires Stalking Leonin:
//
//	When this creature enters, secretly choose an opponent.
//	Reveal the player you chose: Exile target creature that's attacking you if
//	it's controlled by the chosen player. Activate only once.
//
// Not shared: the only card with a secretly chosen player and a once-only
// reveal ability.
func registerStalkingLeonin(r *Registry) {
	ownETB(r, "Stalking Leonin", func(gs *gameengine.GameState, p *gameengine.Permanent) {
		if o := biggestOpponent(gs, p.Controller); o >= 0 {
			p.Flags["leonin_chosen"] = o + 1
		}
	})
	leoninTarget := func(gs *gameengine.GameState, p *gameengine.Permanent) *gameengine.Permanent {
		if p.Flags["leonin_used"] > 0 || p.Flags["leonin_chosen"] == 0 {
			return nil
		}
		return bestCreatureOf(gs, p.Controller, []int{p.Flags["leonin_chosen"] - 1}, func(q *gameengine.Permanent) bool {
			d, ok := gameengine.AttackerDefender(q)
			return q.IsAttacking() && ok && d == p.Controller
		})
	}
	onActivation(r, "Stalking Leonin", 1, func(gs *gameengine.GameState, p *gameengine.Permanent) bool { return leoninTarget(gs, p) != nil }, func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		if t := leoninTarget(gs, p); t != nil {
			p.Flags["leonin_used"] = 1
			gameengine.ExilePermanent(gs, t, p)
		}
	})
}
