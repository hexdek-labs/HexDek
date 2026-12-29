package per_card

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerTakeTheBait wires Take the Bait:
//
//	Cast this spell only during combat on an opponent's turn.
//	Prevent all combat damage that would be dealt to you and planeswalkers you
//	control this turn. Untap all attacking creatures and goad them. After this
//	phase, there is an additional combat phase.
//
// Not shared: the parser drops the goad and keeps the sentences apart; each
// step is an engine call.
func registerTakeTheBait(r *Registry) {
	r.OnResolve("Take the Bait", takeTheBait)
}

// takeTheBait: "Prevent all combat damage that would be dealt to you and
// planeswalkers you control this turn. Untap all attacking creatures and goad
// them. After this phase, there is an additional combat phase." The parser
// kept the untap but not the goad, so the whole spell resolves here.
func takeTheBait(gs *gameengine.GameState, item *gameengine.StackItem) {
	if gs == nil || item == nil || item.Card == nil {
		return
	}
	name := item.Card.DisplayName()
	gameengine.AddPreventionShield(gs, gameengine.PreventionShield{
		TargetSeat: item.Controller, Amount: -1, SourceCard: name,
		ExpiresEndOfTurn: true, CombatOnly: true,
	})
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p != nil && p.IsCreature() && p.IsAttacking() {
				gameengine.UntapPermanent(gs, p, name)
				gameengine.GoadCreature(gs, item.Controller, p)
			}
		}
	}
	src := &gameengine.Permanent{Card: item.Card, Controller: item.Controller, Owner: item.Controller, Flags: map[string]int{}}
	gameengine.ResolveEffect(gs, src, &gameast.ExtraCombat{AfterThis: true})
}
