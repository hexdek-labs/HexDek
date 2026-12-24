package per_card

import "github.com/hexdek/hexdek/internal/gameengine"

// Both printed triggers contain an intervening-if condition.
// Evaluate eligibility at the event, then recheck on resolution. The
// simulator retains the existing policy of accepting both optional effects.
func registerBloodchiefAscension(r *Registry) {
	r.OnTriggerCollector("Bloodchief Ascension", "end_step", bloodchiefAscensionEndStep)
	r.OnTriggerCollector("Bloodchief Ascension", "zone_change", bloodchiefAscensionDrain)
}

func bloodchiefCanTrigger(gs *gameengine.GameState, perm *gameengine.Permanent) bool {
	return gs != nil && perm != nil && perm.Card != nil &&
		!perm.PhasedOut && !gameengine.IsFaceDown(perm) &&
		!gs.HasLostAllAbilities(perm) && !gameengine.SeatHasLeftGame(gs, perm.Controller)
}

func bloodchiefOpponentLostLife(gs *gameengine.GameState, controller int) bool {
	for _, oppSeat := range gs.Opponents(controller) {
		if oppSeat < 0 || oppSeat >= len(gs.Seats) {
			continue
		}
		os := gs.Seats[oppSeat]
		if os == nil || os.Lost || os.LeftGame {
			continue
		}
		if os.Turn.LifeLost >= 2 || os.Flags["life_lost_this_turn"] >= 2 {
			return true
		}
	}
	return false
}

func bloodchiefAscensionEndStep(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if !bloodchiefCanTrigger(gs, perm) || ctx == nil {
		return
	}
	controller := perm.Controller
	if !bloodchiefOpponentLostLife(gs, controller) {
		return
	}
	activeSeat := ctx["active_seat"]
	gameengine.QueuePerCardTrigger(gs, perm, func(gs *gameengine.GameState, source *gameengine.Permanent, _ map[string]interface{}) {
		if gameengine.SeatHasLeftGame(gs, controller) || !bloodchiefOpponentLostLife(gs, controller) {
			return
		}
		// A counter cannot be placed on a permanent that left or phased out.
		if source == nil || source.PhasedOut || !onAnySeatBattlefield(gs, source) {
			return
		}
		gameengine.PutCountersTriggered(gs, source, "quest", 1, source)
		emit(gs, "bloodchief_ascension_end_step_quest", "Bloodchief Ascension", map[string]interface{}{
			"seat": controller, "quest_counters": source.Counters["quest"], "active_seat": activeSeat,
		})
	}, nil)
}

func bloodchiefAscensionDrain(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if !bloodchiefCanTrigger(gs, perm) || ctx == nil || perm.Counters["quest"] < 3 {
		return
	}
	toZone, _ := ctx["to_zone"].(string)
	isToken, _ := ctx["is_token"].(bool)
	if toZone != "graveyard" || isToken {
		return
	}
	// The notification carries the card's owner, not its last controller.
	ownerSeat, ok := ctx["owner_seat"].(int)
	controller := perm.Controller
	if !ok || ownerSeat == controller || ownerSeat < 0 || ownerSeat >= len(gs.Seats) {
		return
	}
	if gameengine.SeatHasLeftGame(gs, ownerSeat) {
		return
	}
	cardName, _ := ctx["card"].(string)
	fromZone := ctx["from_zone"]
	gameengine.QueuePerCardTrigger(gs, perm, func(gs *gameengine.GameState, source *gameengine.Permanent, _ map[string]interface{}) {
		// Source is the triggering object, retained for last-known information
		// if it left the battlefield. Do not recheck whether it has abilities.
		if source == nil || source.Counters["quest"] < 3 || gameengine.SeatHasLeftGame(gs, controller) || gameengine.SeatHasLeftGame(gs, ownerSeat) {
			return
		}
		gameengine.LoseLife(gs, ownerSeat, 2, "Bloodchief Ascension")
		gameengine.GainLife(gs, controller, 2, "Bloodchief Ascension")
		emit(gs, "bloodchief_ascension_drain", "Bloodchief Ascension", map[string]interface{}{
			"seat": controller, "target_seat": ownerSeat, "card": cardName,
			"life_drained": 2, "from_zone": fromZone,
		})
	}, nil)
}
