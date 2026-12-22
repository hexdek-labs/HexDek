package gameengine

import "slices"

type battlefieldEntryBatch struct {
	controller    int
	permanents    []*Permanent
	notifications []func()
}

// ReturnGraveyardCardsUnderControl moves all chosen cards in one instruction.
// Battlefield observers see the returned permanents together, under the
// intended controller. Private-zone destinations retain their owners.
func ReturnGraveyardCardsUnderControl(gs *GameState, controller int, cards []*Card, reason string) []*Permanent {
	return returnGraveyardCardsUnderControl(gs, controller, cards, "battlefield", reason)
}

func returnGraveyardCardsUnderControl(gs *GameState, controller int, cards []*Card, destination, reason string) []*Permanent {
	if gs == nil || controller < 0 || controller >= len(gs.Seats) || gs.Seats[controller] == nil ||
		gs.Seats[controller].Lost || gs.Seats[controller].LeftGame {
		return nil
	}
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))

	batch := &battlefieldEntryBatch{controller: controller}
	for _, card := range cards {
		if card == nil || card.Owner < 0 || card.Owner >= len(gs.Seats) ||
			!CardCanEnterBattlefield(card) {
			continue
		}
		owner := gs.Seats[card.Owner]
		if owner == nil || owner.Lost || owner.LeftGame {
			continue
		}
		index := slices.Index(owner.Graveyard, card)
		if index < 0 {
			continue
		}
		result := moveCardWithEntries(gs, card, card.Owner, "graveyard", destination, reason, false, nil, batch)
		if result.FinalZone == "" && !slices.Contains(owner.Graveyard, card) {
			owner.Graveyard = slices.Insert(owner.Graveyard, min(index, len(owner.Graveyard)), card)
			gs.InvalidateCharacteristicsCache()
		}
	}
	for _, perm := range batch.permanents {
		if cardHasType(perm.Card, "planeswalker") {
			loyalty := perm.Card.BaseToughness
			if loyalty <= 0 {
				loyalty = 3
			}
			perm.Counters["loyalty"] = EnterCounterCountWithDoublers(gs, perm, "loyalty", loyalty)
		}
	}
	for _, perm := range batch.permanents {
		RegisterReplacementsForPermanent(gs, perm)
	}
	for _, perm := range batch.permanents {
		FirePermanentETBTriggers(gs, perm)
	}
	for _, notify := range batch.notifications {
		notify()
	}
	return batch.permanents
}
