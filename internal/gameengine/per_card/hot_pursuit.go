package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerHotPursuit wires Hot Pursuit:
//
//	When this enchantment enters, suspect target creature an opponent
//	controls. As long as this enchantment remains on the battlefield, that
//	creature is also goaded.
//	At the beginning of combat on your turn, if two or more players have lost
//	the game, gain control of all goaded and/or suspected creatures until end
//	of turn. Untap them. They gain haste until end of turn.
//
// Not shared: the only card tying a goad to its own stay and stealing goaded
// creatures.
func registerHotPursuit(r *Registry) {
	ownETB(r, "Hot Pursuit", func(gs *gameengine.GameState, p *gameengine.Permanent) {
		if t := bestCreatureOf(gs, p.Controller, gs.LivingOpponents(p.Controller), nil); t != nil {
			gameengine.SuspectCreature(gs, t)
			gameengine.GoadIndefinitely(gs, p.Controller, t)
			t.Flags["hot_pursuit_source"] = p.Timestamp
		}
	})
	r.OnTriggerIf("Hot Pursuit", "permanent_ltb", func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		for _, s := range gs.Seats {
			for _, q := range s.Battlefield {
				if q != nil && q.Flags["hot_pursuit_source"] == p.Timestamp && p.Timestamp != 0 {
					gameengine.EndIndefiniteGoad(gs, q)
				}
			}
		}
	}, eventIsOwn)
	r.OnTriggerIf("Hot Pursuit", "combat_begin", func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		var take []*gameengine.Permanent
		for _, s := range gs.Seats {
			for _, q := range s.Battlefield {
				if q != nil && q.Controller != p.Controller && q.IsCreature() && (gameengine.IsGoaded(q, gs.Turn) || gameengine.IsSuspected(q)) {
					take = append(take, q)
				}
			}
		}
		for _, q := range take {
			takeControl(gs, q, p.Controller, nil)
		}
	}, func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) bool {
		lost := 0
		for _, s := range gs.Seats {
			if s == nil || s.Lost || s.LeftGame {
				lost++
			}
		}
		return gs.Active == p.Controller && lost >= 2
	})
}
