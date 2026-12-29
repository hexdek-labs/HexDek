package per_card

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerCorsairsOfUmbar wires Corsairs of Umbar:
//
//	{2}{U}: Target Goblin, Orc, or Pirate can't be blocked this turn.
//	Whenever this creature deals combat damage to a player, amass Orcs 3.
//
// Not shared: the parser keeps this list of three creature types as text; no
// other card has it.
func registerCorsairsOfUmbar(r *Registry) {
	corsairTarget := func(gs *gameengine.GameState, p *gameengine.Permanent) *gameengine.Permanent {
		if gs.Active != p.Controller || strings.Contains(gs.Phase, "postcombat") {
			return nil
		}
		return bestCreatureOf(gs, p.Controller, []int{p.Controller}, func(q *gameengine.Permanent) bool {
			return !q.Tapped && !q.SummoningSick && gs.PowerOf(q) >= 2 && !gs.HasKeywordOf(q, "unblockable") &&
				(hasCreatureType(gs, q, "goblin") || hasCreatureType(gs, q, "orc") || hasCreatureType(gs, q, "pirate"))
		})
	}
	onActivation(r, "Corsairs of Umbar", 0, func(gs *gameengine.GameState, p *gameengine.Permanent) bool { return corsairTarget(gs, p) != nil }, func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		if t := corsairTarget(gs, p); t != nil {
			grantKeywordUntilEOT(gs, t, "unblockable")
		}
	})
}
