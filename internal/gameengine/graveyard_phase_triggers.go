package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// graveyard_phase_triggers.go — "At the beginning of your upkeep, if this
// card is in your graveyard, you may pay {2}{G}. If you do, return target
// creature card from your graveyard to your hand" (Genesis), "... if this
// card is the only creature card in your graveyard, you may return this
// card to the battlefield" (Nether Spirit), Squee, Goblin Nabob, Master of
// Death, Ghastly Remains, Pyre Zombie.
//
// These abilities function only from the graveyard. FirePhaseTriggers
// scans battlefields, so they were never fired (and #1465 r5 stopped them
// firing from the battlefield). This scan fires them from the active
// player's graveyard for the wording below and resolves them as the step
// begins; any other wording is left alone.

var reGraveyardPhaseReturn = regexp.MustCompile(`^at the beginning of your (upkeep|end step), (?:if (.+?), )?you may (?:pay (.+?)\. if you do, )?return (this card|it|~|target creature card from your graveyard)(?: from your graveyard)? to (your hand|the battlefield)\.?$`)

// fireGraveyardPhaseTriggers runs the graveyard-only "your upkeep" / "your
// end step" return triggers of the active player's graveyard cards.
func fireGraveyardPhaseTriggers(gs *GameState, step string) {
	if gs == nil || gs.Active < 0 || gs.Active >= len(gs.Seats) {
		return
	}
	want := ""
	switch step {
	case "upkeep":
		want = "upkeep"
	case "end", "end_step", "end_of_turn":
		want = "end step"
	default:
		return
	}
	seat := gs.Seats[gs.Active]
	if seat == nil || seat.Lost {
		return
	}
	for _, card := range append([]*Card(nil), seat.Graveyard...) {
		if card == nil || card.AST == nil {
			continue
		}
		for _, ab := range card.AST.Abilities {
			trig, ok := ab.(*gameast.Triggered)
			if !ok || !triggerFunctionsFromGraveyard(trig.Raw) {
				continue
			}
			m := reGraveyardPhaseReturn.FindStringSubmatch(strings.ToLower(strings.TrimSpace(trig.Raw)))
			if m == nil || m[1] != want {
				continue
			}
			resolveGraveyardPhaseReturn(gs, card, gs.Active, m[2], m[3], m[4], m[5])
			if gs.CheckEnd() {
				return
			}
		}
	}
}

func graveyardReturnConditionHolds(gs *GameState, card *Card, seatIdx int, cond string) (holds, known bool) {
	switch cond {
	case "", "this card is in your graveyard", "this creature is in your graveyard", "~ is in your graveyard":
		return true, true
	case "this card is the only creature card in your graveyard":
		for _, c := range gs.Seats[seatIdx].Graveyard {
			if c != nil && c != card && cardHasType(c, "creature") {
				return false, true
			}
		}
		return true, true
	}
	return false, false
}

func resolveGraveyardPhaseReturn(gs *GameState, card *Card, seatIdx int, cond, cost, what, dest string) {
	seat := gs.Seats[seatIdx]
	if !cardInGraveyard(seat, card) {
		return
	}
	if holds, known := graveyardReturnConditionHolds(gs, card, seatIdx, cond); !known || !holds {
		return
	}
	// The card itself stands in as the ability's source while it is in
	// the graveyard; it is not on the battlefield.
	src := &Permanent{Card: card, Controller: seatIdx, Owner: card.Owner}
	var pick *Card
	if what == "target creature card from your graveyard" {
		// Prefer another creature card; the source itself is legal too.
		for _, c := range seat.Graveyard {
			if c == nil || !cardHasType(c, "creature") {
				continue
			}
			if pick == nil || (pick == card && c != card) || (c != card && c.CMC > pick.CMC) {
				pick = c
			}
		}
		if pick == nil {
			return
		}
	} else {
		pick = card
	}
	gs.LogEvent(Event{
		Kind: "triggered_ability", Seat: seatIdx, Source: card.DisplayName(),
		Details: map[string]interface{}{"rule": "603.2", "zone": "graveyard"},
	})
	if cost != "" {
		handled, took := payOptionalCost(gs, src, "pay "+cost)
		if !handled || !took {
			return
		}
	}
	to := "hand"
	if dest == "the battlefield" {
		to = "battlefield"
	}
	MoveCard(gs, pick, pick.Owner, "graveyard", to, "graveyard_trigger")
	gs.LogEvent(Event{
		Kind: "graveyard_return", Seat: seatIdx, Source: card.DisplayName(),
		Details: map[string]interface{}{"card": pick.DisplayName(), "to_zone": to},
	})
}
