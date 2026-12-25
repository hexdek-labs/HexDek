package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// residual_mill_pay_return.go — "Mill three cards. Then you may pay {1}
// and 3 life. If you do, put a card from among those cards into your
// hand." (Ripples of Undeath, tape r7 g604: every first-main-phase trigger
// resolved as parsed_effect_residual and milled nothing).
//
// The mana is paid from the floating pool (payOptionalManaCost, the
// engine's convention for an auxiliary payment) and the life only if the
// mana was paid, so a declined cost leaves nothing spent. Policy: pay when
// a nonland card was milled and paying leaves at least 10 life; take the
// milled nonland card with the highest mana value.

var reResMillPayReturn = regexp.MustCompile(`^mill (a|one|two|three|four|five|\d+) cards?\. then you may pay ((?:\{[^}]+\})+) and (\d+) life\. if you do, put a card from among (?:those|the milled) cards into your hand\.?$`)

const millPayReturnLifeFloor = 10

func resolveMillPayReturnResidual(gs *GameState, src *Permanent, raw string) bool {
	m := reResMillPayReturn.FindStringSubmatch(strings.ToLower(strings.TrimSpace(raw)))
	if m == nil {
		return false
	}
	seat := controllerSeat(src)
	if gs == nil || src == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	n, ok := residualCountWord(m[1])
	if !ok || n <= 0 {
		return false
	}
	life, err := strconv.Atoi(m[3])
	if err != nil || life <= 0 {
		return false
	}
	var milled []*Card
	for _, r := range MillBatch(gs, []int{seat}, n, src) {
		if r.Seat == seat {
			milled = append(milled, r.Graveyard...)
		}
	}
	var pick *Card
	for _, c := range milled {
		if c == nil || cardHasType(c, "land") {
			continue
		}
		if pick == nil || c.EffectiveCMC() > pick.EffectiveCMC() {
			pick = c
		}
	}
	s := gs.Seats[seat]
	if pick == nil || s.Life-life < millPayReturnLifeFloor {
		return true
	}
	if _, took := payOptionalManaCost(gs, src, s, m[2]); !took {
		return true
	}
	LoseLife(gs, seat, life, sourceName(src)+" (optional cost)")
	logOptionalCostPaid(gs, src, "pay "+strconv.Itoa(life)+" life", life)
	for _, c := range s.Graveyard {
		if c == pick {
			MoveCard(gs, pick, seat, "graveyard", "hand", sourceName(src))
			break
		}
	}
	return true
}
