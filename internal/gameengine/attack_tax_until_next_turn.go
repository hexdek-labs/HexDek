package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// attack_tax_until_next_turn.go — "When this creature enters, until your
// next turn, creatures can't attack you or planeswalkers you control unless
// their controller pays {2} for each of those creatures." (Forbidding
// Spirit; tape r6 g506 #1365). The duration effect resolved as an unread
// residual, so opponents attacked without paying.
//
// The tax is a seat-level amount (gs.Flags["attack_tax_utnt_<seat>"]) that
// DeclareAttackers adds to the Propaganda tax for attacks on that seat; it
// ends when that seat's next turn starts (clearUntilNextTurnRestrictions).

var reAttackTaxUntilNextTurn = regexp.MustCompile(`^until your next turn, creatures can't attack you(?: or planeswalkers you control)? unless their controller pays \{(\d+)\} for each (?:of those creatures|creature they control that's attacking you)\.?$`)

func attackTaxUTNTKey(seat int) string { return "attack_tax_utnt_" + strconv.Itoa(seat) }

// resolveAttackTaxUntilNextTurn applies the wording above for the source's
// controller. Returns false when the text is something else.
func resolveAttackTaxUntilNextTurn(gs *GameState, src *Permanent, raw string) bool {
	m := reAttackTaxUntilNextTurn.FindStringSubmatch(strings.ToLower(strings.TrimSpace(raw)))
	if m == nil || gs == nil {
		return false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n <= 0 {
		return false
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) {
		return false
	}
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags[attackTaxUTNTKey(seat)] += n
	gs.LogEvent(Event{
		Kind:   "attack_tax_until_next_turn",
		Seat:   seat,
		Source: sourceName(src),
		Amount: n,
	})
	return true
}

// attackTaxUntilNextTurn is the timed per-attacker tax for attacking seat.
func attackTaxUntilNextTurn(gs *GameState, defendingSeat int) int {
	if gs == nil || gs.Flags == nil || defendingSeat < 0 {
		return 0
	}
	return gs.Flags[attackTaxUTNTKey(defendingSeat)]
}
