package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// pitch_cost.go — the pitch alternative cost read from the card's text
// (CR 118.9): "You may pay 1 life and exile a blue card from your hand
// rather than pay this spell's mana cost" (Force of Will), "If it's not
// your turn, you may exile a blue card from your hand rather than pay this
// spell's mana cost" (Force of Negation). costs.go had the payment
// (AltCostKindPitch) but nothing offered it.

var pitchTextRE = regexp.MustCompile(`^(if it's not your turn, )?you may (?:pay (\d+) life and )?exile an? (white|blue|black|red|green) card from your hand rather than pay this spell's mana cost$`)

// PitchAlternative returns card's pitch alternative cost for seat, or nil
// when it has none or its condition ("if it's not your turn") fails.
func PitchAlternative(gs *GameState, seat int, card *Card) *AlternativeCost {
	if card == nil || card.AST == nil {
		return nil
	}
	for _, ab := range card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok {
			continue
		}
		m := pitchTextRE.FindStringSubmatch(strings.TrimRight(strings.ToLower(strings.TrimSpace(st.Raw)), "."))
		if m == nil {
			continue
		}
		if m[1] != "" && gs != nil && gs.Active == seat {
			return nil
		}
		life := 0
		if m[2] != "" {
			life, _ = strconv.Atoi(m[2])
		}
		return &AlternativeCost{Kind: AltCostKindPitch, Label: card.DisplayName() + " pitch", ExileColor: evokeColorLetter[m[3]], LifeCost: life}
	}
	return nil
}

// CounterResponseAffordable reports whether seat can pay for counterspell
// card as a response: its mana cost (or a free commander cast), or, when
// the mana is short, its pitch alternative (Force of Will). pitch reports
// that only the pitch cost is affordable. The response cast itself takes
// the pitch cost in the same case (stack.go), so a player's choice and
// the engine agree.
func CounterResponseAffordable(gs *GameState, seatIdx int, card *Card) (ok, pitch bool) {
	if gs == nil || card == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return false, false
	}
	s := gs.Seats[seatIdx]
	cost, commanderFree := ResponseCounterCost(gs, card, seatIdx)
	if CanPayCounterResponse(AvailableResponseManaEstimate(gs, s), card, cost, commanderFree) {
		return true, false
	}
	if alt := PitchAlternative(gs, seatIdx, card); alt != nil && canPayPitchCost(gs, s, card, alt) {
		return true, true
	}
	return false, false
}
