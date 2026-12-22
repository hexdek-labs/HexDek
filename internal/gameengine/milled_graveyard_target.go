package gameengine

import "github.com/hexdek/hexdek/internal/gameengine/per_card/specs"

type milledActivationTarget struct {
	rule      specs.MilledReturn
	timestamp int
}

func milledGraveyardTargets(gs *GameState, cardType string) []Target {
	var legal []Target
	for i, seat := range gs.Seats {
		if SeatHasLeftGame(gs, i) {
			continue
		}
		for _, card := range seat.Graveyard {
			if card != nil && card.milledIntoGraveyardTurn == gs.Turn+1 && cardHasType(card, cardType) {
				legal = append(legal, Target{Kind: TargetKindCard, Card: card, Seat: i, Zone: "graveyard"})
			}
		}
	}
	return legal
}
