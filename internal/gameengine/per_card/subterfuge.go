package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerSubterfuge wires Subterfuge:
//
//	When this creature enters, target creature gains flying and "Whenever this
//	creature deals combat damage to a player, draw that many cards" until end
//	of turn.
//	Encore {7}{U}{U}
//
// Not shared: 9 cards grant a quoted damage trigger; the engine has no
// general way to grant a quoted ability until end of turn.
func registerSubterfuge(r *Registry) {
	ownETB(r, "Subterfuge", func(gs *gameengine.GameState, p *gameengine.Permanent) {
		t := bestCreatureOf(gs, p.Controller, []int{p.Controller}, func(q *gameengine.Permanent) bool {
			return !q.Tapped && (!q.SummoningSick || gs.HasKeywordOf(q, "haste"))
		})
		if t == nil {
			t = p
		}
		grantKeywordUntilEOT(gs, t, "flying")
		t.Flags["subterfuge_draw_turn"] = gs.Turn
	})
	// The granted ability belongs to the other creature, so this listens for
	// its damage instead of Subterfuge's own.
	r.OnStateHook("Subterfuge", "combat_damage_player", func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) {
		s, _ := ctx["source_perm"].(*gameengine.Permanent)
		n, _ := ctx["amount"].(int)
		if s != nil && s.Controller == p.Controller && gs.Turn > 0 && s.Flags["subterfuge_draw_turn"] == gs.Turn {
			gameengine.DrawCards(gs, p.Controller, n, p)
		}
	})
}
