package gameengine

import (
	"slices"

	"github.com/hexdek/hexdek/internal/gameast"
)

const creatureCounterTargetKey = "creature_counter_targets_chosen"

func hasCreatureCounterTargets(item *StackItem) bool {
	chosen, _ := item.CostMeta[creatureCounterTargetKey].(bool)
	return chosen
}

func markCreatureCounterTargets(item *StackItem) {
	if item.CostMeta == nil {
		item.CostMeta = make(map[string]interface{})
	}
	item.CostMeta[creatureCounterTargetKey] = true
}

// PushCreatureCounterTrigger queues a trigger that puts one +1/+1 counter
// on each of up to limit target creatures.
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
	return PushTriggeredAbility(gs, src, effect)
}

// creatureCounterTargetBounds covers direct +1/+1 additions to targeted
// creatures. Distribution, wrappers and computed target counts keep their
// current resolution paths.
func creatureCounterTargetBounds(effect gameast.Effect) (minTargets, maxTargets int, ok bool) {
	counter, ok := effect.(*gameast.CounterMod)
	if !ok || counter == nil || counter.CounterKind != "+1/+1" ||
		(counter.Op != "" && counter.Op != "put") ||
		!counter.Target.Targeted || normalizeBase(counter.Target.Base) != "creature" {
		return 0, 0, false
	}
	switch counter.Target.Quantifier {
	case "", "one":
		return 1, 1, true
	case "n", "up_to_n":
		if counter.Target.Count == nil {
			return 0, 0, false
		}
		n, ok := counter.Target.Count.IntVal()
		if !ok || n <= 0 {
			return 0, 0, false
		}
		if counter.Target.Quantifier == "up_to_n" {
			return 0, n, true
		}
		return n, n, true
	}
	return 0, 0, false
}

// planCreatureCounterTargets shares announcement-time selection across spells,
// activations and triggers. A nil selection requests a choice from the pilot;
// an explicit empty slice declines optional targets.
func planCreatureCounterTargets(gs *GameState, src *Permanent, controller int, effect gameast.Effect, selected []Target, exclude ...*Permanent) ([]Target, error) {
	minTargets, maxTargets, _ := creatureCounterTargetBounds(effect)
	filter := effect.(*gameast.CounterMod).Target
	// Use the shared legality checks for protection and printed filters,
	// then check creature status against the current continuous effects.
	creatures := filter
	creatures.Base = "permanent"
	legal := dropExcludedTargets(legalSinglePermanentTargets(gs, creatures, controller, src), exclude)
	legal = slices.DeleteFunc(legal, func(target Target) bool {
		return !gs.IsCreatureOf(target.Permanent) || SeatHasLeftGame(gs, target.Seat)
	})
	if len(legal) < minTargets {
		return nil, &CastError{Reason: "no_legal_counter_target"}
	}
	if selected != nil {
		if len(selected) < minTargets || len(selected) > maxTargets {
			return nil, &CastError{Reason: "invalid_counter_target_count"}
		}
		for _, target := range selected {
			index := counterTargetIndex(target, legal)
			if index < 0 {
				return nil, &CastError{Reason: "invalid_counter_target"}
			}
			legal = slices.Delete(legal, index, index+1)
		}
		return selected, nil
	}

	pilot := gs.Seats[controller].Hat
	for len(selected) < maxTargets && len(legal) > 0 {
		allowStop := len(selected) >= minTargets
		var preferred Target
		handled := false
		if chooser, ok := pilot.(interface {
			ChooseEffectTarget(*GameState, int, gameast.Effect, []Target, bool) (Target, bool)
		}); ok {
			preferred, handled = chooser.ChooseEffectTarget(gs, controller, effect, legal, allowStop)
		}
		if handled && preferred.Kind == TargetKindNone && allowStop {
			break
		}
		if !handled && pilot != nil {
			preferred = pilot.ChooseTarget(gs, controller, filter, legal)
		}
		index := counterTargetIndex(preferred, legal)
		if index < 0 {
			index = slices.IndexFunc(legal, func(target Target) bool {
				return target.Permanent.Controller == controller
			})
			if index < 0 {
				if allowStop {
					break
				}
				index = 0
			}
		}
		selected = append(selected, legal[index])
		legal = slices.Delete(legal, index, index+1)
	}
	return selected, nil
}

func counterTargetIndex(picked Target, legal []Target) int {
	if picked.Kind != TargetKindPermanent || picked.Permanent == nil {
		return -1
	}
	return slices.IndexFunc(legal, func(target Target) bool {
		return target.Permanent == picked.Permanent
	})
}
