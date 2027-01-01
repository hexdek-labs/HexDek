package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// modal_text_legality.go — a modal text spell ("choose two — • ...") may
// only choose modes whose required targets exist (CR 700.2a, 601.2c), and
// can't be cast without enough of them. Tape r15 g1401 #181: Kolaghan's
// Command chose "Return target creature card from your graveyard to your
// hand" with an empty graveyard (target_count=0). chooseModalTextModes
// counted unknown wording as useful and then topped the choice up with
// any remaining mode.

var reModeGraveyardReturn = regexp.MustCompile(`^return (?:up to one )?target ([a-z ]+?) cards?(?: with mana value (\d+) or (less|greater))? from your graveyard\b`)

var reModeTargetPermanent = regexp.MustCompile(`^(?:destroy|exile|tap|untap) target ([a-z ]+?)(?:[.,;]| with | you | an | that |$)`)

// modalModeLegalAtCast: the mode's required target, when it names one this
// recognises, has a legal choice. Unrecognised modes are legal.
func modalModeLegalAtCast(gs *GameState, seatIdx int, mode string) bool {
	low := strings.ToLower(strings.TrimSpace(mode))
	if reModeCounter.MatchString(low) {
		return topCounterableSpell(gs, seatIdx) != nil
	}
	if m := reModeGraveyardReturn.FindStringSubmatch(low); m != nil {
		if seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
			return false
		}
		phrase := m[1]
		anyOf := strings.Contains(phrase, " or ")
		var words []string
		for _, w := range strings.Fields(strings.ReplaceAll(phrase, ",", " ")) {
			if w != "or" && w != "and" {
				words = append(words, strings.TrimSuffix(w, "s"))
			}
		}
		mvOK := func(c *Card) bool { return true }
		if m[2] != "" {
			// "with mana value 2 or less" (Silverquill Command).
			n, _ := strconv.Atoi(m[2])
			less := m[3] == "less"
			mvOK = func(c *Card) bool {
				if less {
					return ManaCostOf(c) <= n
				}
				return ManaCostOf(c) >= n
			}
		}
		for _, c := range gs.Seats[seatIdx].Graveyard {
			if c == nil || len(words) == 0 || !mvOK(c) {
				continue
			}
			hits := 0
			for _, w := range words {
				if cardHasType(c, w) {
					hits++
				}
			}
			if (anyOf && hits > 0) || (!anyOf && hits == len(words)) {
				return true
			}
		}
		return false
	}
	if m := reModeTargetPermanent.FindStringSubmatch(low); m != nil {
		typ := strings.TrimSpace(m[1])
		for _, s := range gs.Seats {
			if s == nil {
				continue
			}
			for _, p := range s.Battlefield {
				if p == nil || p.PhasedOut || p.Card == nil {
					continue
				}
				if typ == "permanent" || cardHasType(p.Card, typ) || gs.HasTypeOf(p, typ) {
					return true
				}
			}
		}
		return false
	}
	return true
}

// modalTextCastable: enough of the modal text spell's modes are legal to
// choose (all of pick, or at least one when fewer may be chosen).
func modalTextCastable(gs *GameState, seatIdx int, card *Card) bool {
	raw := modalTextSpellBody(card)
	if raw == "" {
		return true
	}
	modes, pick, fewerOK, ok := parseModalText(raw)
	if !ok {
		return true
	}
	legal := 0
	for _, m := range modes {
		if modalModeLegalAtCast(gs, seatIdx, m) {
			legal++
		}
	}
	if fewerOK {
		return legal > 0
	}
	return legal >= pick
}
