package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// Presence opts this stack item into creature target selection. The bool is
// true once that choice is made, including a choice of zero targets.
const creatureCounterTargetKey = "creature_counter_targets_chosen"

func hasCreatureCounterTargets(item *StackItem) bool {
	_, ok := item.CostMeta[creatureCounterTargetKey].(bool)
	return ok
}

// PushCreatureCounterTrigger queues a trigger that puts one +1/+1 counter
// on each of up to limit target creatures. Targets are chosen when the
// pending trigger is placed on the stack.
func PushCreatureCounterTrigger(gs *GameState, src *Permanent, limit int) *StackItem {
	if limit <= 0 {
		return nil
	}
	effect := &gameast.CounterMod{
		Op:          "put",
		Count:       *gameast.NumInt(1),
		CounterKind: "+1/+1",
		Target:      gameast.Filter{Base: "creature", Targeted: true, Quantifier: "up_to_n", Count: gameast.NumInt(limit)},
	}
	return pushTriggeredAbility(gs, src, effect, nil, nil, map[string]interface{}{creatureCounterTargetKey: false})
}

func chooseCreatureCounterTargets(gs *GameState, item *StackItem) []Target {
	effect, ok := item.Effect.(*gameast.CounterMod)
	if !ok || effect.Target.Count == nil || item.Controller < 0 || item.Controller >= len(gs.Seats) {
		return nil
	}
	controller := gs.Seats[item.Controller]
	if controller == nil || controller.Lost || controller.LeftGame {
		return nil
	}
	limit, _ := effect.Target.Count.IntVal()
	var legal []Target
	for _, seat := range gs.Seats {
		if seat == nil || seat.Lost || seat.LeftGame {
			continue
		}
		for _, perm := range seat.Battlefield {
			if perm == nil || perm.PhasedOut || !gs.IsCreatureOf(perm) ||
				!CanBeTargetedByCombat(gs, perm, item.Controller, stackItemSourceCard(item)) {
				continue
			}
			legal = append(legal, Target{Kind: TargetKindPermanent, Permanent: perm, Seat: perm.Controller})
		}
	}

	var chosen []Target
	for len(legal) > 0 && len(chosen) < limit {
		var preferred Target
		if chooser, ok := controller.Hat.(interface {
			ChooseCounterPayoffTarget(*GameState, int, *Permanent, []Target) Target
		}); ok {
			preferred = chooser.ChooseCounterPayoffTarget(gs, item.Controller, item.Source, legal)
		}
		if preferred.Kind != TargetKindPermanent && controller.Hat != nil {
			preferred = controller.Hat.ChooseTarget(gs, item.Controller, effect.Target, legal)
		}
		pick := -1
		for i, target := range legal {
			if preferred.Kind == TargetKindPermanent && preferred.Permanent == target.Permanent {
				pick = i
				break
			}
			if pick == -1 && target.Permanent.Controller == item.Controller {
				pick = i
			}
		}
		if pick == -1 {
			break
		}
		chosen = append(chosen, legal[pick])
		legal = append(legal[:pick], legal[pick+1:]...)
	}
	return chosen
}
