package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// This modifier represents the complete up-to-two own-graveyard permanent
// return roll table recovered by astload. Its targets are chosen once, before
// paying the spell's costs (CR 601.2c), and rechecked by the ordinary stack
// target gate (CR 608.2b). No card-name dispatch or resolution-time retarget.
func graveyardReturnRoll(e gameast.Effect) bool {
	m, ok := e.(*gameast.ModificationEffect)
	if !ok || m == nil || m.ModKind != "roll_table" || len(m.Args) != 5 {
		return false
	}
	modifier, _ := m.Args[2].(string)
	return modifier == "add_own_graveyard_permanent_target_mv"
}

func legalOwnPermanentGraveyardTargets(gs *GameState, seat int) []Target {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil || gs.Seats[seat].Lost || SeatHasLeftGame(gs, seat) {
		return nil
	}
	var targets []Target
	for _, c := range gs.Seats[seat].Graveyard {
		if c == nil || !cardIsPermanentType(c) || cardHasType(c, "token") {
			continue
		}
		targets = append(targets, Target{Kind: TargetKindCard, Seat: seat, Card: c, Zone: "graveyard", graveyardTargetBound: true, graveyardTargetVersion: c.graveyardTargetVersion})
	}
	return targets
}

// nil requests the Hat's choice; an explicit empty slice is zero targets.
// Reject invalid/duplicate explicit choices before any costs are paid. The
// same enumeration is used for the resolution legality check. The nil-Hat
// policy prefers the highest mana value, which is policy, not a game rule.
func planGraveyardReturnRollTargets(gs *GameState, seat int, requested []Target) ([]Target, error) {
	legal := legalOwnPermanentGraveyardTargets(gs, seat)
	picked := make([]Target, 0, 2)
	if len(requested) > 2 {
		return nil, &CastError{Reason: "too_many_graveyard_roll_targets"}
	}
	if requested != nil {
		for _, t := range requested {
			found := -1
			for i, l := range legal {
				if targetInLegalSet(t, []Target{l}) {
					found = i
					break
				}
			}
			if found < 0 {
				return nil, &CastError{Reason: "illegal_graveyard_roll_target"}
			}
			picked = append(picked, legal[found])
			legal = append(legal[:found], legal[found+1:]...)
		}
		return picked, nil
	}
	filter := gameast.Filter{Base: "permanent", Targeted: true, Quantifier: "up_to_n", YouControl: true, Extra: []string{"from_graveyard"}}
	for len(picked) < 2 && len(legal) > 0 {
		index := 0
		if h := gs.Seats[seat].Hat; h != nil {
			t := h.ChooseTarget(gs, seat, filter, append([]Target(nil), legal...))
			index = -1
			for i, l := range legal {
				if targetInLegalSet(t, []Target{l}) {
					index = i
					break
				}
			}
			if index < 0 {
				break
			} // legal choice of zero/fewer targets
		} else {
			for i, l := range legal {
				if l.Card.CMC > legal[index].Card.CMC {
					index = i
				}
			}
		}
		picked = append(picked, legal[index])
		legal = append(legal[:index], legal[index+1:]...)
	}
	return picked, nil
}

func graveyardRollTargetStillLegal(gs *GameState, item *StackItem, t Target) bool {
	if !t.graveyardTargetBound || t.Card == nil || t.graveyardTargetVersion != t.Card.graveyardTargetVersion {
		return false
	}
	return targetInLegalSet(t, legalOwnPermanentGraveyardTargets(gs, item.Controller))
}

// Prepared spell paths that reach PushStackItem without the normal hand-cast
// announcement can bind the same untargeted-or-up-to-two selection here.
// Copies keep their original targets and versions. Never re-stamp a target
// already selected before costs; it may have left/reentered in the meantime.
// An invalid prepared announcement is made explicit and cannot resolve.
func bindPreparedGraveyardReturnRoll(gs *GameState, item *StackItem) {
	if item == nil || item.Card == nil || item.Source != nil || item.IsCopy || !graveyardReturnRoll(item.Effect) {
		return
	}
	if item.Targets != nil {
		bound := true
		for _, t := range item.Targets {
			if !t.graveyardTargetBound {
				bound = false
				break
			}
		}
		if bound && len(item.Targets) <= 2 {
			return
		}
	}
	targets, err := planGraveyardReturnRollTargets(gs, item.Controller, item.Targets)
	if err != nil {
		gs.LogEvent(Event{Kind: "parser_gap", Seat: item.Controller, Source: item.Card.DisplayName(), Details: map[string]interface{}{"reason": "invalid_prepared_graveyard_roll_announcement"}})
		if item.CostMeta == nil {
			item.CostMeta = map[string]interface{}{}
		}
		item.CostMeta["removed_not_countered"] = true
		item.Countered = true
		return
	}
	item.Targets = targets
}

// The resolving item's target slice was narrowed by CheckTargetLegality.
// Capture the mana value before moving anything; an illegal target makes
// no contribution (CR 608.2b, 608.2h). A legal zero-target spell still rolls.
func graveyardReturnRollContext(gs *GameState, src *Permanent) ([]Target, int, bool) {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return nil, 0, false
	}
	item := gs.resolvingItems[len(gs.resolvingItems)-1]
	if item == nil || item.Controller != controllerSeat(src) || !graveyardReturnRoll(item.Effect) || len(item.Targets) > 2 {
		return nil, 0, false
	}
	var targets []Target
	total := 0
	for _, t := range item.Targets {
		if !graveyardRollTargetStillLegal(gs, item, t) {
			continue
		}
		targets = append(targets, t)
		total += t.Card.CMC
	}
	return targets, total, true
}

func resolveGraveyardReturnRollRow(gs *GameState, src *Permanent, targets []Target, total, lo int) {
	for _, t := range targets {
		MoveCard(gs, t.Card, t.Seat, "graveyard", "hand", "roll_table_return")
	}
	if lo >= 15 && total > 0 {
		GainLife(gs, controllerSeat(src), total, sourceName(src))
	}
}
