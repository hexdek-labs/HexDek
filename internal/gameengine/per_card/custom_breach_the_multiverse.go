package per_card

import (
	"slices"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

const breachTheMultiverseName = "Breach the Multiverse"

func init() {
	registerBreachTheMultiverse(Global())
	AddResetHook(registerBreachTheMultiverse)
}

func registerBreachTheMultiverse(r *Registry) {
	r.OnResolve(breachTheMultiverseName, breachTheMultiverseResolve)
}

func breachTheMultiverseResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	if gs == nil || item == nil || item.Card == nil ||
		item.Controller < 0 || item.Controller >= len(gs.Seats) || gs.Seats[item.Controller] == nil {
		return
	}
	controller := item.Controller
	defer gameengine.EndTriggerBatch(gs, gameengine.BeginTriggerBatch(gs))

	seats := gameengine.APNAPOrder(gs)
	source := &gameengine.Permanent{Card: item.Card, Controller: controller}
	gameengine.MillBatch(gs, seats, 10, source)

	// Choices are made at resolution, from the entire graveyards. Preserve
	// every choice before any of the cards enter. This does not target.
	var chosen []*gameengine.Card
	for _, seat := range seats {
		var eligible []*gameengine.Card
		for _, card := range gs.Seats[seat].Graveyard {
			if card != nil && (cardHasType(card, "creature") || cardHasType(card, "planeswalker")) {
				eligible = append(eligible, card)
			}
		}
		if len(eligible) != 0 {
			chosen = append(chosen, chooseBreachCard(gs, controller, eligible))
		}
	}
	returned := gameengine.ReturnGraveyardCardsUnderControl(gs, controller, chosen, "breach_the_multiverse")
	for _, perm := range returned {
		gs.LogEvent(gameengine.Event{
			Kind:   "reanimate",
			Seat:   controller,
			Target: perm.Owner,
			Source: breachTheMultiverseName,
			Details: map[string]interface{}{
				"target_card":  perm.Card.DisplayName(),
				"from_zone":    "graveyard",
				"to_zone":      "battlefield",
				"card_owner":   perm.Owner,
				"card_control": controller,
			},
		})
	}

	// The type-changing effect affects the creatures controlled now. Its
	// scope follows each affected object until that object leaves.
	var creatures []*gameengine.Permanent
	for _, perm := range gs.Seats[controller].Battlefield {
		if perm != nil && !perm.PhasedOut && gs.HasTypeOf(perm, "creature") {
			creatures = append(creatures, perm)
		}
	}
	for _, creature := range creatures {
		gs.RegisterContinuousEffect(&gameengine.ContinuousEffect{
			Layer:          gameengine.LayerType,
			Duration:       gameengine.DurationPermanent,
			SourcePerm:     creature,
			SourceCardName: breachTheMultiverseName,
			ControllerSeat: controller,
			ApplyFn: func(_ *gameengine.GameState, permanent *gameengine.Permanent, chars *gameengine.Characteristics) {
				if permanent != creature {
					return
				}
				for _, subtype := range chars.Subtypes {
					if strings.EqualFold(subtype, "phyrexian") {
						return
					}
				}
				chars.Subtypes = append(chars.Subtypes, "phyrexian")
			},
		})
	}
	emit(gs, "breach_the_multiverse", breachTheMultiverseName, map[string]interface{}{
		"seat":           controller,
		"reanimated":     len(returned),
		"made_phyrexian": len(creatures),
	})
}

func chooseBreachCard(gs *gameengine.GameState, controller int, eligible []*gameengine.Card) *gameengine.Card {
	if len(eligible) > 1 {
		if chooser, ok := gs.Seats[controller].Hat.(gameengine.TutorTargetChooser); ok {
			filter := gameast.Filter{Base: "creature_or_planeswalker"}
			picked := chooser.ChooseTutorTargets(gs, controller, eligible, 1, filter, "battlefield")
			if len(picked) == 1 && slices.Contains(eligible, picked[0]) {
				return picked[0]
			}
		}
	}
	best := eligible[0]
	for _, card := range eligible[1:] {
		if gameengine.ManaCostOf(card) > gameengine.ManaCostOf(best) {
			best = card
		}
	}
	return best
}
