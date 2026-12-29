package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerZackFair wires Zack Fair:
//
//	Zack Fair enters with a +1/+1 counter on it.
//	{1}, Sacrifice Zack Fair: Target creature you control gains indestructible
//	until end of turn. Put Zack Fair's counters on that creature and attach an
//	Equipment that was attached to Zack Fair to that creature.
//
// Not shared: the only card that hands over its counters and Equipment.
func registerZackFair(r *Registry) {
	onActivation(r, "Zack Fair", 1, func(gs *gameengine.GameState, p *gameengine.Permanent) bool {
		// Only worth it to answer something: an opponent's spell is waiting.
		return len(gs.Stack) > 0 && gs.Stack[len(gs.Stack)-1].Controller != p.Controller
	}, func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		if !gameengine.PayGenericCost(gs, gs.Seats[p.Controller], 1, "", "activated_ability", p.Card.DisplayName()) {
			return
		}
		t := bestCreatureOf(gs, p.Controller, []int{p.Controller}, func(q *gameengine.Permanent) bool { return q != p })
		if t == nil {
			return
		}
		grantKeywordUntilEOT(gs, t, "indestructible")
		for k, n := range p.Counters {
			if n > 0 {
				t.AddCounter(k, n)
			}
		}
		gs.InvalidateCharacteristicsCache()
		for _, q := range gs.Seats[p.Controller].Battlefield {
			if q != nil && q.IsEquipment() && (q.AttachedTo == p || q.AttachedTo == nil) {
				attachEquipment(gs, q, t)
				break
			}
		}
	})
}
