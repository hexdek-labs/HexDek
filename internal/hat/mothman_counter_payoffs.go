package hat

import "github.com/hexdek/hexdek/internal/gameengine"

// ChooseCounterPayoffTarget only overrides the Mothman pilot's mill trigger.
func (h *YggdrasilHat) ChooseCounterPayoffTarget(gs *gameengine.GameState, seat int, source *gameengine.Permanent, legal []gameengine.Target) gameengine.Target {
	if !isMothmanPilot(gs, seat) || source == nil || source.Card == nil ||
		source.Card.DisplayName() != "The Wise Mothman" || len(gs.Seats[seat].Library) == 0 {
		return gameengine.Target{}
	}

	danny := mothmanPermanent(gs, seat, "Danny Pink")
	var firstCounter gameengine.Target
	for _, target := range legal {
		p := target.Permanent
		if p == nil || p.Card == nil || p.Controller != seat || gs.HasLostAllAbilities(p) {
			continue
		}
		if p.Card.DisplayName() == "Fathom Mage" && !gameengine.IsFaceDown(p) {
			return target
		}
		if danny != nil && firstCounter.Kind != gameengine.TargetKindPermanent &&
			p.Flags["last_counter_placement_turn"] != gs.Turn+1 {
			firstCounter = target
		}
	}
	return firstCounter
}
