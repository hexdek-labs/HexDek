package hat

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// ChooseEffectTarget supplements the existing target picker with explicit
// context for beneficial counter effects. The engine decides whether an
// empty choice is legal and handles fallback for mandatory targets.
func (h *YggdrasilHat) ChooseEffectTarget(gs *gameengine.GameState, seat int, effect gameast.Effect, legal []gameengine.Target, allowStop bool) (gameengine.Target, bool) {
	if _, ok := effect.(*gameast.CounterMod); !ok || classifyTargetIntent(effect) != intentBeneficial {
		return gameengine.Target{}, false
	}
	best := h.bestCounterTarget(gs, seat, legal)
	if best.Kind == gameengine.TargetKindNone && !allowStop {
		// A mandatory effect still needs a legal target. Give the counter
		// to the least threatening legal creature when none are friendly.
		bestScore := 0
		for _, target := range legal {
			p := target.Permanent
			if p == nil {
				continue
			}
			score := gs.PowerOf(p) + counterCombatScore(p, true)
			if best.Kind == gameengine.TargetKindNone || score < bestScore {
				best, bestScore = target, score
			}
		}
	}
	return best, true
}

func (h *YggdrasilHat) bestCounterTarget(gs *gameengine.GameState, seat int, legal []gameengine.Target) gameengine.Target {
	player := gs.Seats[seat]
	drawValue := counterDrawValue(player)
	drawGrant, powerMillOutlet := false, false
	for _, perm := range player.Battlefield {
		text := counterTargetAbilityText(gs, perm)
		if perm == nil || perm.Controller != seat || text == "" {
			continue
		}
		drawGrant = drawGrant || (drawValue > 0 && grantsCounterDraw(text))
		powerMillOutlet = powerMillOutlet || (strings.Contains(text, "sacrifice a creature:") &&
			strings.Contains(text, "mill") && strings.Contains(text, "power"))
	}
	redManaAvailable, flyingLane := false, false
	for _, opponentIdx := range gs.Opponents(seat) {
		opponent := gs.Seats[opponentIdx]
		flyingLane = flyingLane || !seatHasReachOrFlyingBlocker(opponent)
		for _, perm := range opponent.Battlefield {
			if perm != nil && !perm.Tapped && !perm.PhasedOut && perm.IsLand() &&
				gameengine.LandCanProduceColor(perm.Card, "R") {
				redManaAvailable = true
				break
			}
		}
	}

	var best gameengine.Target
	bestScore := 0
	for _, target := range legal {
		p := target.Permanent
		if p == nil || p.Card == nil || p.Controller != seat {
			continue
		}
		text := counterTargetAbilityText(gs, p)
		score := counterCombatScore(p, flyingLane)
		firstCounter := p.Flags["last_counter_placement_turn"] != gs.Turn+1
		if drawValue > 0 && drawsFromOwnCounters(text, p.Card.DisplayName(), !firstCounter) {
			score += drawValue
		}
		if drawGrant && firstCounter && !gs.HasLostAllAbilities(p) {
			score += drawValue
		}
		if counterTargetHasEngine(text) {
			score += 3
			// At exactly three remaining toughness, a counter takes this
			// creature out of three-damage range in a single placement.
			if gs.ToughnessOf(p)-p.MarkedDamage == 3 && !p.HasKeyword("indestructible") {
				score += 3
				if redManaAvailable {
					score += 8
				}
			}
		}
		if powerMillOutlet && p.IsToken() {
			score += 2
		}
		if score > bestScore {
			best, bestScore = target, score
		}
	}
	return best
}

// counterDrawValue measures what an additional card is worth for the
// current hand. It competes with the board benefit of the same counter.
func counterDrawValue(player *gameengine.Seat) int {
	switch {
	case len(player.Library) == 0:
		return 0
	case len(player.Hand) <= 2:
		return 11
	case len(player.Hand) <= 4:
		return 6
	case len(player.Hand) <= 6:
		return 3
	default:
		return 1
	}
}

func counterTargetAbilityText(gs *gameengine.GameState, p *gameengine.Permanent) string {
	if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut ||
		gameengine.IsFaceDown(p) || gs.HasLostAllAbilities(p) {
		return ""
	}
	var text strings.Builder
	for _, ability := range p.Card.AST.Abilities {
		switch a := ability.(type) {
		case *gameast.Triggered:
			text.WriteString(a.Raw)
		case *gameast.Static:
			text.WriteString(a.Raw)
		case *gameast.Activated:
			text.WriteString(a.Raw)
		}
		text.WriteByte('\n')
	}
	return strings.ToLower(text.String())
}

func grantsCounterDraw(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		if (strings.Contains(line, "creatures you control have") || strings.Contains(line, "each creature you control has")) &&
			strings.Contains(line, "counters are put on this") && strings.Contains(line, "draw a card") {
			return true
		}
	}
	return false
}

func drawsFromOwnCounters(text, name string, alreadyReceivedCounter bool) bool {
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "whenever ") ||
			!strings.Contains(line, "counter") || !strings.Contains(line, "put on ") ||
			!strings.Contains(line, "draw a card") || strings.Contains(line, "-1/-1") {
			continue
		}
		if alreadyReceivedCounter && strings.Contains(line, "first time each turn") {
			continue
		}
		if strings.Contains(line, "put on this creature") || strings.Contains(line, "put on this card") ||
			strings.Contains(line, "put on "+strings.ToLower(name)) {
			return true
		}
	}
	return false
}

func counterTargetHasEngine(text string) bool {
	return (strings.Contains(text, "whenever ") || strings.Contains(text, "sacrifice a creature:")) &&
		(strings.Contains(text, "draw ") || strings.Contains(text, "create ") ||
			strings.Contains(text, "mill") || strings.Contains(text, "rad counter"))
}

func counterCombatScore(p *gameengine.Permanent, flyingLane bool) int {
	score := 1
	if !p.HasKeyword("defender") {
		switch {
		case p.HasKeyword("unblockable"), p.HasKeyword("shadow"), p.HasKeyword("horsemanship"):
			score += 8
		case p.HasKeyword("flying") && flyingLane:
			score += 7
		case p.HasKeyword("flying"), p.HasKeyword("menace"):
			score += 4
		}
		if p.HasKeyword("double strike") || p.HasKeyword("double_strike") {
			score += 3
		}
		if p.HasKeyword("trample") {
			score += 2
		}
	}
	if !p.Tapped && (p.HasKeyword("reach") || p.HasKeyword("lifelink") || p.HasKeyword("deathtouch")) {
		score += 2
	}
	return score
}
