package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// cast_mana_value_rider.go — "whenever you cast a spell with mana value N
// or greater" (tape r20 g1903, r22 g2103/g2105: Ascendant Packleader never
// got a counter for Ulrich, Triumph of the Hordes or Ohran Frostfang).
//
// The raw cast-trigger reader (castSpecFromRaw) refused any trigger with a
// mana value rider, so the ~19 "a spell with mana value N or greater" cards
// (Ascendant Packleader, Up the Beanstalk, Lurking Lizards, Etherium
// Spinner, Tanufel Rimespeaker, Enraged Flamecaster, ...) never triggered.
// Cards whose parsed actor carries the spell type ("a creature spell with
// mana value 5 or greater") did trigger, but on every spell of that type,
// whatever its mana value. The rider is now read and checked against the
// spell's mana value on the stack (X included, CR 202.3e) for both.

// parseCastManaValueRider reads " with mana value 4 or greater" /
// " with mana value 3 or less" / " with mana value 4". op is ">=", "<=" or
// "==".
func parseCastManaValueRider(s string) (op string, n int, ok bool) {
	s, found := strings.CutPrefix(strings.TrimSpace(s), "with mana value ")
	if !found {
		return "", 0, false
	}
	num, tail, _ := strings.Cut(s, " ")
	n, err := strconv.Atoi(num)
	if err != nil {
		return "", 0, false
	}
	switch strings.TrimSpace(tail) {
	case "or greater", "or more":
		return ">=", n, true
	case "or less", "or fewer":
		return "<=", n, true
	case "":
		return "==", n, true
	}
	return "", 0, false
}

// castManaValueRiderSpan returns the rider starting at r[i:] up to the
// clause's comma. A list of values ("with mana value 4, 5, or 6,") is not
// a single rider: ok is false.
func castManaValueRiderSpan(r string, i int) (string, bool) {
	end := strings.Index(r[i:], ",")
	if end < 0 {
		return "", false
	}
	after := strings.TrimSpace(r[i+end+1:])
	if after != "" && (after[0] >= '0' && after[0] <= '9' || strings.HasPrefix(after, "or ")) {
		return "", false
	}
	return r[i : i+end], true
}

// castManaValueRiderOK reports whether a cast trigger's mana value rider
// (if any) holds for card. A trigger with no rider, or one the reader
// can't parse, is not gated here.
func castManaValueRiderOK(gs *GameState, raw string, card *Card) bool {
	return castManaValueRiderOKFor(gs, raw, card, nil)
}

// castManaValueEqualCountersRE reads "with mana value equal to the number
// of charge counters on this artifact" (Chalice of the Void, Imminent
// Doom): the mana value to match is the observer's counter count.
var castManaValueEqualCountersRE = regexp.MustCompile(`with mana value equal to the number of ([a-z+/0-9-]+) counters on (?:this|~)\b`)

// castManaValueRiderOKFor is castManaValueRiderOK with the trigger's
// source in scope for riders that count its counters.
func castManaValueRiderOKFor(gs *GameState, raw string, card *Card, observer *Permanent) bool {
	r := strings.ToLower(raw)
	if m := castManaValueEqualCountersRE.FindStringSubmatch(r); m != nil && strings.Contains(r, " cast") {
		if observer == nil {
			return true
		}
		return castSpellManaValue(gs, card) == observer.Counters[m[1]]
	}
	if !strings.Contains(r, " cast") {
		return true
	}
	i := strings.Index(r, " with mana value ")
	if i < 0 {
		return true
	}
	rider, ok := castManaValueRiderSpan(r, i)
	if !ok {
		return true
	}
	op, n, ok := parseCastManaValueRider(rider)
	if !ok {
		return true
	}
	mv := castSpellManaValue(gs, card)
	switch op {
	case ">=":
		return mv >= n
	case "<=":
		return mv <= n
	}
	return mv == n
}

// castSpellManaValue is a spell's mana value on the stack: its printed (or
// prototype) mana value plus X for each {X} (CR 202.3e).
func castSpellManaValue(gs *GameState, card *Card) int {
	if card == nil {
		return 0
	}
	mv := card.ProtoManaValue()
	if gs != nil {
		for i := len(gs.Stack) - 1; i >= 0; i-- {
			if it := gs.Stack[i]; it != nil && it.Card == card {
				if xs := strings.Count(strings.ToUpper(card.ManaCostString), "{X}"); xs > 0 {
					mv += xs * it.ChosenX
				}
				break
			}
		}
	}
	return mv
}
