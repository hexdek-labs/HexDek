package hat

import (
	"slices"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func isMothmanPilot(gs *gameengine.GameState, seat int) bool {
	return gs != nil && seat >= 0 && seat < len(gs.Seats) && gs.Seats[seat] != nil &&
		slices.Contains(gs.Seats[seat].CommanderNames, "The Wise Mothman")
}

func mothmanPermanent(gs *gameengine.GameState, seat int, name string) *gameengine.Permanent {
	for _, permanent := range gs.Seats[seat].Battlefield {
		if permanent != nil && permanent.Card != nil && permanent.Controller == seat &&
			!permanent.PhasedOut && permanent.Card.DisplayName() == name &&
			!gameengine.IsFaceDown(permanent) && !gs.HasLostAllAbilities(permanent) {
			return permanent
		}
	}
	return nil
}

func mothmanComboReady(gs *gameengine.GameState, seat int) bool {
	if !isMothmanPilot(gs, seat) {
		return false
	}
	ascension := mothmanPermanent(gs, seat, "Bloodchief Ascension")
	if ascension == nil || ascension.Counters["quest"] < 3 || mothmanPermanent(gs, seat, "Mindcrank") == nil {
		return false
	}
	for _, opponent := range gs.Opponents(seat) {
		if len(gs.Seats[opponent].Library) > 0 {
			return true
		}
	}
	return false
}

func mothmanComboCast(gs *gameengine.GameState, seat int, castable []*gameengine.Card) *gameengine.Card {
	if !isMothmanPilot(gs, seat) {
		return nil
	}
	ascension := mothmanPermanent(gs, seat, "Bloodchief Ascension")
	crank := mothmanPermanent(gs, seat, "Mindcrank")
	wantAscension := false
	if ascension == nil && crank != nil {
		for _, opponent := range gs.Opponents(seat) {
			if gs.Seats[opponent].Flags["life_lost_this_turn"] >= 2 {
				wantAscension = true
				break
			}
		}
	}
	ready := mothmanComboReady(gs, seat)
	for _, card := range castable {
		if card == nil {
			continue
		}
		switch card.DisplayName() {
		case "Mindcrank":
			if crank == nil && ascension != nil && ascension.Counters["quest"] >= 3 {
				return card
			}
		case "Bloodchief Ascension":
			if wantAscension {
				return card
			}
		case "Fractured Sanity", "Maddening Cacophony", "Breach the Multiverse":
			if ready {
				return card
			}
		}
	}
	return nil
}

func mothmanComboActivation(gs *gameengine.GameState, seat int, available []gameengine.Activation) *gameengine.Activation {
	if !mothmanComboReady(gs, seat) {
		return nil
	}
	for i := range available {
		option := &available[i]
		if option.Permanent == nil || option.Permanent.Card == nil {
			continue
		}
		switch option.Permanent.Card.DisplayName() {
		case "Nephalia Drownyard", "Syr Konrad, the Grim":
			return option
		}
	}
	return nil
}
