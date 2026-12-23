package hat

import "github.com/hexdek/hexdek/internal/gameengine"

func mothmanEarlyRamp(gs *gameengine.GameState, seat int, cards []*gameengine.Card) *gameengine.Card {
	if !isMothmanPilot(gs, seat) || gs.Turn > 5*len(gs.Seats) {
		return nil
	}
	for _, card := range cards {
		if card == nil {
			continue
		}
		switch card.DisplayName() {
		case "Farseek", "Nature's Lore", "Rampant Growth":
			return card
		}
	}
	return nil
}

// ChooseEntryLifePayment spends life for an early Library or ramp play.
func (h *YggdrasilHat) ChooseEntryLifePayment(gs *gameengine.GameState, seat int, land *gameengine.Permanent, _ int) bool {
	player := gs.Seats[seat]
	if !isMothmanPilot(gs, seat) {
		return player.Life > 5
	}
	if player.Life <= 8 {
		return false
	}
	spell := h.ChooseOpeningSpell(gs, seat)
	if spell == nil {
		return false
	}
	if _, canPayWithout := gameengine.PlanOpeningLandPayment(gs, player, spell, player.Battlefield, land); canPayWithout {
		return false
	}
	plan, canPay := gameengine.PlanOpeningLandPayment(gs, player, spell, player.Battlefield, nil)
	if !canPay {
		return false
	}
	for _, tap := range plan {
		if tap.Land == land {
			return true
		}
	}
	return false
}

// ChooseFarseekLand prefers a typed land that fixes both blue and green.
// The resolver supplies only legal Farseek targets.
func (h *YggdrasilHat) ChooseFarseekLand(gs *gameengine.GameState, seat int, legal []*gameengine.Card) *gameengine.Card {
	if !isMothmanPilot(gs, seat) {
		return nil
	}
	for _, land := range legal {
		if land != nil && printedLandSubtype(land, "island") && printedLandSubtype(land, "forest") {
			return land
		}
	}
	for _, land := range legal {
		if land != nil && printedLandSubtype(land, "island") && gameengine.LandCanProduceColor(land, "G") {
			return land
		}
	}
	return nil
}
