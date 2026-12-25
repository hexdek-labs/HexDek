package gameengine

import (
	"regexp"
	"strings"
)

// residual_random_graveyard.go — "Return a Zombie creature card at random
// from your graveyard to the battlefield." (Tomb Tyrant; tape r7 g604
// #760-768: the cost was paid, Tomb Tyrant sacrificed, and the effect
// resolved as parsed_effect_residual with nothing returned). The zone-move
// lane refuses "at random" on purpose; this arm owns the plain shape:
//
//	return <N> [<type words>] card(s) at random from your graveyard to
//	(your hand | the battlefield)
//
// Each type word must be a card type or subtype of the card ("zombie
// creature" = a Zombie that is a creature card). The pick uses the game's
// RNG.

var reResRandomFromGraveyard = regexp.MustCompile(`^return (a|an|one|two|three) ((?:[a-z]+ )*?)cards? at random from your graveyard to (your hand|the battlefield)\.?$`)

func resolveRandomFromGraveyardResidual(gs *GameState, src *Permanent, raw string) bool {
	m := reResRandomFromGraveyard.FindStringSubmatch(strings.ToLower(strings.TrimSpace(raw)))
	if m == nil || gs == nil || src == nil {
		return false
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	n, ok := residualCountWord(m[1])
	if !ok || n <= 0 {
		return false
	}
	words := strings.Fields(m[2])
	matches := func(c *Card) bool {
		for _, w := range words {
			if !cardHasType(c, w) && !cardHasSubtype(c, w) {
				return false
			}
		}
		return true
	}
	toBattlefield := m[3] == "the battlefield"
	moved := 0
	for moved < n {
		var pool []*Card
		for _, c := range gs.Seats[seat].Graveyard {
			if c != nil && matches(c) && (!toBattlefield || CardCanEnterBattlefield(c)) {
				pool = append(pool, c)
			}
		}
		if len(pool) == 0 {
			break
		}
		pick := pool[0]
		if gs.Rng != nil && len(pool) > 1 {
			pick = pool[gs.Rng.Intn(len(pool))]
		}
		if toBattlefield {
			if !ReanimateCardUnderControl(gs, pick, seat, seat, false, sourceName(src)) {
				break
			}
		} else {
			MoveCard(gs, pick, seat, "graveyard", "hand", sourceName(src))
		}
		moved++
	}
	return true
}
