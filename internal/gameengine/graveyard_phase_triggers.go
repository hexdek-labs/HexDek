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

var (
	reGraveyardPhaseReturn = regexp.MustCompile(`^at the beginning of (your|the|each) (upkeep|end step), (?:if (.+?), )?you may (?:(.+?)\. if you do, )?return (this card|it|~|target creature card from your graveyard)(?: from your graveyard)? to (your hand|the battlefield)\.?$`)
	// "... you may put this card onto the battlefield" (Nether Shadow).
	reGraveyardPhasePut = regexp.MustCompile(`^at the beginning of (your|the|each) (upkeep|end step), (?:if (.+?), )?you may (?:(.+?)\. if you do, )?put (this card|it|~) onto the battlefield\.?$`)
	// "if this card is in your graveyard with a creature card directly
	// above it" (Death Spark, Krovikan Horror) / "with three or more
	// creature cards above it" (Nether Shadow).
	reGraveyardAboveCond = regexp.MustCompile(`^this card is in your graveyard with (a|one|two|three|four|five) (?:or more )?creature cards? (directly )?above it$`)
	// "exile a black creature card other than this card from your
	// graveyard" (Ichorid).
	reGraveyardExileCost = regexp.MustCompile(`^exile an? ((?:[a-z]+ )?)creature card other than this card from your graveyard$`)
)

// graveyardPhaseReturn is one parsed graveyard-only step trigger.
type graveyardPhaseReturn struct {
	whose, step, cond, cost, what, dest string
}

func parseGraveyardPhaseReturn(raw string) (graveyardPhaseReturn, bool) {
	r := strings.ToLower(strings.TrimSpace(raw))
	if m := reGraveyardPhaseReturn.FindStringSubmatch(r); m != nil {
		return graveyardPhaseReturn{m[1], m[2], m[3], m[4], m[5], m[6]}, true
	}
	if m := reGraveyardPhasePut.FindStringSubmatch(r); m != nil {
		return graveyardPhaseReturn{m[1], m[2], m[3], m[4], m[5], "the battlefield"}, true
	}
	return graveyardPhaseReturn{}, false
}

// fireGraveyardPhaseTriggers runs the graveyard-only upkeep / end step
// return triggers. "Your upkeep" ones look in the active player's
// graveyard; "the end step" / "each upkeep" ones (Krovikan Horror) in
// every player's graveyard, controlled by the card's owner.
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
	for i := range gs.Seats {
		seatIdx := (gs.Active + i) % len(gs.Seats) // APNAP
		seat := gs.Seats[seatIdx]
		if seat == nil || seat.Lost || seat.LeftGame {
			continue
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
				g, ok := parseGraveyardPhaseReturn(trig.Raw)
				if !ok || g.step != want || (g.whose == "your" && seatIdx != gs.Active) {
					continue
				}
				resolveGraveyardPhaseReturn(gs, card, seatIdx, g.cond, g.cost, g.what, g.dest)
				if gs.CheckEnd() {
					return
				}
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
	if m := reGraveyardAboveCond.FindStringSubmatch(cond); m != nil {
		// The graveyard is ordered bottom to top: a card put there later
		// sits above it.
		need, ok := wordToInt(m[1])
		if m[1] == "a" {
			need, ok = 1, true
		}
		if !ok {
			return false, false
		}
		gy := gs.Seats[seatIdx].Graveyard
		at := -1
		for i, c := range gy {
			if c == card {
				at = i
			}
		}
		if at < 0 {
			return false, true
		}
		if m[2] != "" { // directly above
			return at+1 < len(gy) && gy[at+1] != nil && cardHasType(gy[at+1], "creature"), true
		}
		n := 0
		for _, c := range gy[at+1:] {
			if c != nil && cardHasType(c, "creature") {
				n++
			}
		}
		return n >= need, true
	}
	return false, false
}

// payGraveyardReturnCost pays the "you may <cost>. if you do" cost of a
// graveyard return trigger.
func payGraveyardReturnCost(gs *GameState, src *Permanent, card *Card, seatIdx int, cost string) (handled, took bool) {
	if m := reGraveyardExileCost.FindStringSubmatch(cost); m != nil {
		color := strings.TrimSpace(m[1])
		for _, c := range gs.Seats[seatIdx].Graveyard {
			if c == nil || c == card || !cardHasType(c, "creature") {
				continue
			}
			if color != "" && !cardHasColorWord(c, color) {
				continue
			}
			MoveCard(gs, c, c.Owner, "graveyard", "exile", "graveyard_trigger_cost")
			logOptionalCostPaid(gs, src, cost, 1)
			return true, true
		}
		return true, false
	}
	return payOptionalCost(gs, src, cost)
}

// cardHasColorWord reports whether c is the named color ("black").
func cardHasColorWord(c *Card, word string) bool {
	letter := map[string]string{"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G"}[word]
	if letter == "" {
		return false
	}
	for _, col := range c.Colors {
		if strings.EqualFold(col, letter) || strings.EqualFold(col, word) {
			return true
		}
	}
	return false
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
		handled, took := payGraveyardReturnCost(gs, src, card, seatIdx, cost)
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
