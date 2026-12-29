package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerTomeOfLegends wires Tome of Legends:
//
//	This artifact enters with a page counter on it.
//	Whenever your commander enters or attacks, put a page counter on this
//	artifact.
//	{1}, {T}, Remove a page counter from this artifact: Draw a card.
//
// Not shared: 4 cards trigger on "your commander enters or attacks"; the
// parser reads it as the card's own arrival.
func registerTomeOfLegends(r *Registry) {
	// "Whenever your commander enters or attacks": the parser took it for the
	// Tome's own arrival.
	page := func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		putCounters(gs, p, "page", 1)
	}
	r.OnTriggerIf("Tome of Legends", "permanent_etb", page, func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) bool {
		e, _ := ctx["perm"].(*gameengine.Permanent)
		return e != nil && e.Controller == p.Controller && gameengine.IsCommanderCard(gs, p.Controller, e.Card)
	})
	r.OnTriggerIf("Tome of Legends", "creature_attacks", page, func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) bool {
		e, _ := ctx["attacker_perm"].(*gameengine.Permanent)
		return e != nil && e.Controller == p.Controller && gameengine.IsCommanderCard(gs, p.Controller, e.Card)
	})
}
