package per_card

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Determined Iteration — {2}{R} Enchantment.
//
//	At the beginning of combat on your turn, populate. The token created
//	this way gains haste. Sacrifice it at the beginning of the next end
//	step.
//
// The AST is a bare <per-card:determined_iteration> placeholder with no
// handler, so it never populated (tape r7 g605, from T21: cast precombat
// with a Halfling token on the battlefield, no event at all).
func init() {
	registerDeterminedIteration(Global())
	AddResetHook(registerDeterminedIteration)
}

func registerDeterminedIteration(r *Registry) {
	r.OnTriggerIf("Determined Iteration", "combat_begin", determinedIterationCombat,
		func(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
			active, ok := ctx["active_seat"].(int)
			return ok && perm != nil && active == perm.Controller
		})
}

func determinedIterationCombat(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "determined_iteration_populate"
	if gs == nil || perm == nil {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	before := map[*gameengine.Permanent]bool{}
	for _, p := range gs.Seats[seat].Battlefield {
		before[p] = true
	}
	gameengine.ResolveEffect(gs, perm, &gameast.ModificationEffect{ModKind: "populate"})
	var made []*gameengine.Permanent
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && !before[p] && p.IsToken() {
			made = append(made, p)
		}
	}
	for _, tok := range made {
		gameengine.SetKeywordFlags(gs, tok, "haste")
		captured := tok
		gs.RegisterDelayedTrigger(&gameengine.DelayedTrigger{
			TriggerAt:      "next_end_step",
			ControllerSeat: seat,
			SourceCardName: "Determined Iteration",
			EffectFn: func(gs *gameengine.GameState) {
				for _, p := range gs.Seats[captured.Controller].Battlefield {
					if p == captured {
						gameengine.SacrificePermanent(gs, captured, slug)
						return
					}
				}
			},
		})
	}
	emit(gs, slug, "Determined Iteration", map[string]interface{}{
		"seat":   seat,
		"tokens": len(made),
	})
}
