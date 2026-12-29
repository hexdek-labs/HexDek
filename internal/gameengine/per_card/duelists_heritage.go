package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerDuelistsHeritage wires Duelist's Heritage:
//
//	Whenever one or more creatures attack, you may have target attacking
//	creature gain double strike until end of turn.
//
// Not shared: the only card that gives an attacker of any player double
// strike.
func registerDuelistsHeritage(r *Registry) {
	r.OnTrigger("Duelist's Heritage", "creature_attacks", duelistsHeritage)
}

// duelistsHeritage runs once per attack declaration: the best attacker that is
// not coming at its controller gains double strike.
func duelistsHeritage(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) {
	stamp := gs.Turn*100 + gs.Flags["combat_phases_this_turn"] + 1
	if p.Flags["heritage_used"] == stamp {
		return
	}
	who, _ := ctx["attacker_seat"].(int)
	t := bestCreatureOf(gs, p.Controller, []int{who}, func(q *gameengine.Permanent) bool {
		d, ok := gameengine.AttackerDefender(q)
		return q.IsAttacking() && ok && d != p.Controller && !gs.HasKeywordOf(q, "double strike")
	})
	if t == nil {
		return
	}
	p.Flags["heritage_used"] = stamp
	grantKeywordUntilEOT(gs, t, "double strike")
}
