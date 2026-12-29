package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerAshlingTheLimitless wires Ashling, the Limitless:
//
//	Elemental permanent spells you cast from your hand gain evoke {4} as you
//	cast them.
//	Whenever you sacrifice a nontoken Elemental, create a token that's a copy
//	of it. The token gains haste until end of turn. At the beginning of your
//	next end step, sacrifice it unless you pay {W}{U}{B}{R}{G}.
//
// Not shared: the only card that copies sacrificed creatures.
func registerAshlingTheLimitless(r *Registry) {
	r.OnTriggerIf("Ashling, the Limitless", "permanent_sacrificed", ashlingCopy, func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) bool {
		s, _ := ctx["perm"].(*gameengine.Permanent)
		return s != nil && s != p && s.Controller == p.Controller && !s.IsToken() && hasCreatureType(gs, s, "elemental")
	})

}

func ashlingCopy(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) {
	s, _ := ctx["perm"].(*gameengine.Permanent)
	t := mintCardCopy(gs, s.Card, p.Controller)
	if t == nil {
		return
	}
	grantKeywordUntilEOT(gs, t, "haste")
	seat := p.Controller
	gs.RegisterDelayedTrigger(&gameengine.DelayedTrigger{
		TriggerAt: "your_next_end_step", ControllerSeat: seat, SourceCardName: "Ashling, the Limitless", OneShot: true,
		EffectFn: func(gs *gameengine.GameState) {
			if gameengine.IsEffectivelyOnBattlefield(gs, t) &&
				!gameengine.FundAndPayManaCost(gs, gs.Seats[seat], "{W}{U}{B}{R}{G}", "ashling", "Ashling, the Limitless") {
				gameengine.SacrificePermanent(gs, t, "ashling")
			}
		},
	})
}
