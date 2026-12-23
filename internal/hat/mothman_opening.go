package hat

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// ChooseOpeningSpell identifies the early Library or ramp play before mana
// sources are tapped. The turn driver still validates and casts the card.
func (h *YggdrasilHat) ChooseOpeningSpell(gs *gameengine.GameState, seat int) *gameengine.Card {
	if !isMothmanPilot(gs, seat) {
		return nil
	}
	hand := gs.Seats[seat].Hand
	if gs.Turn <= 4*len(gs.Seats) && mothmanPermanent(gs, seat, "Sylvan Library") == nil {
		for _, card := range hand {
			if card != nil && card.DisplayName() == "Sylvan Library" {
				return card
			}
		}
	}
	return mothmanEarlyRamp(gs, seat, hand)
}

// ReserveOpeningMana keeps land choices open through the opening draw.
// With Library already online, wait to see its cards before making a play.
func (h *YggdrasilHat) ReserveOpeningMana(gs *gameengine.GameState, seat int) bool {
	if !isMothmanPilot(gs, seat) {
		return false
	}
	if gs.Turn <= 5*len(gs.Seats) && mothmanPermanent(gs, seat, "Sylvan Library") != nil {
		return true
	}
	return gs.Turn <= 3*len(gs.Seats) && h.ChooseOpeningSpell(gs, seat) != nil
}

func mothmanOpeningLand(gs *gameengine.GameState, seat int, lands []*gameengine.Card, spell *gameengine.Card) *gameengine.Card {
	if spell == nil {
		return nil
	}
	player := gs.Seats[seat]
	if !gameengine.CardHasTypeExact(spell, "enchantment") && spell.DisplayName() != "Farseek" {
		return nil
	}
	if spell.DisplayName() == "Farseek" {
		// Prefer an untapped blue land when the existing lands can already
		// fund ramp. This keeps the new source available for interaction.
		if _, ok := gameengine.PlanOpeningLandPayment(gs, player, spell, player.Battlefield, nil); ok {
			for _, land := range lands {
				if land.DisplayName() != "Lonely Sandbar" && gameengine.LandCanProduceColor(land, "U") &&
					openingLandEntersUntapped(player, land) {
					return land
				}
			}
		}
	}
	for _, land := range lands {
		if land.DisplayName() == "Lonely Sandbar" || !openingLandEntersUntapped(player, land) {
			continue
		}
		candidate := &gameengine.Permanent{Card: land, Controller: seat}
		sources := append(append([]*gameengine.Permanent(nil), player.Battlefield...), candidate)
		if _, ok := gameengine.PlanOpeningLandPayment(gs, player, spell, sources, nil); ok {
			return land
		}
	}
	return nil
}

func openingLandEntersUntapped(player *gameengine.Seat, land *gameengine.Card) bool {
	switch land.DisplayName() {
	case "Overgrown Tomb":
		return player.Life > 8
	case "Drowned Catacomb":
		for _, perm := range player.Battlefield {
			if perm != nil && perm.Card != nil && !perm.PhasedOut &&
				(printedLandSubtype(perm.Card, "island") || printedLandSubtype(perm.Card, "swamp")) {
				return true
			}
		}
		return false
	case "Scavenger Grounds", "Plains", "Island", "Swamp", "Mountain", "Forest", "Wastes":
		return true
	default:
		return false
	}
}

func printedLandSubtype(card *gameengine.Card, subtype string) bool {
	if gameengine.CardHasTypeExact(card, subtype) {
		return true
	}
	_, types, ok := strings.Cut(card.TypeLine, "—")
	if !ok {
		return false
	}
	for _, name := range strings.Fields(types) {
		if strings.EqualFold(name, subtype) {
			return true
		}
	}
	return false
}
