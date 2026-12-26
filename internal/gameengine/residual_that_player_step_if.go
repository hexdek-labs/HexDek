package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// residual_that_player_step_if.go — "At the beginning of each player's
// upkeep, if that player has no cards in hand, they lose 2 life"
// (Hollowborn Barghest), Paupers' Cage, Misers' Cage, Lavaborn Muse,
// Ebony Owl Netsuke, Ghirapur Orrery, Rivalry, Razor Pendulum, Titan
// Hunter, Impatience and the other ~30 "each player's <step>, if ..."
// triggers.
//
// astload/trigger_tail_fragment.go left these inert: the intervening "if"
// names "that player", which is only bound once the trigger knows whose
// step it is. The phase dispatcher now records that player on the trigger
// (#1683/#1685), so the condition is evaluated for that player as the
// trigger resolves, and the effect after it runs through the residual
// resolver. A condition this cannot read leaves the trigger unmatched
// (visible on the census) instead of guessing. (CR 603.4 also checks the
// condition as the trigger would trigger; the board rarely changes in
// between, and the resolution check is the one that decides.)

var reThatPlayerStepIf = regexp.MustCompile(`^if (.+?), (.+)$`)

var (
	tpcHandCount   = regexp.MustCompile(`^that player has (no|\w+)(?: or (fewer|more))? cards? in hand$`)
	tpcLife        = regexp.MustCompile(`^that player has (\d+) or (less|more) life$`)
	tpcMoreThanYou = regexp.MustCompile(`^that player controls more (lands|creatures) than you$`)
	tpcMostLands   = regexp.MustCompile(`^that player controls more (lands|creatures) than each other player$`)
	tpcNoCast      = regexp.MustCompile(`^that player didn't cast (?:a|any) spells? this turn$`)
	tpcControlsA   = regexp.MustCompile(`^that player controls an? ([a-z]+)$`)
	tpcSelfUntap   = regexp.MustCompile(`^(?:this|~) (?:artifact|creature|enchantment|permanent )?is untapped$`)
)

func tpcCount(word string) (int, bool) {
	if word == "no" {
		return 0, true
	}
	if n, ok := englishNumberWords[word]; ok {
		return n, true
	}
	n, err := strconv.Atoi(word)
	return n, err == nil
}

func countSeatPerms(gs *GameState, seat int, kind string) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.PhasedOut {
			continue
		}
		if (kind == "lands" && p.IsLand()) || (kind == "creatures" && p.IsCreature()) {
			n++
		}
	}
	return n
}

// thatPlayerStepCondition evaluates cond for the trigger's event player.
// decided=false when the wording is not one it reads.
func thatPlayerStepCondition(gs *GameState, src *Permanent, seat int, cond string) (holds, decided bool) {
	s := gs.Seats[seat]
	switch {
	case tpcHandCount.MatchString(cond):
		m := tpcHandCount.FindStringSubmatch(cond)
		n, ok := tpcCount(m[1])
		if !ok {
			return false, false
		}
		h := len(s.Hand)
		switch m[2] {
		case "fewer":
			return h <= n, true
		case "more":
			return h >= n, true
		}
		return h == n, true
	case tpcLife.MatchString(cond):
		m := tpcLife.FindStringSubmatch(cond)
		n, _ := strconv.Atoi(m[1])
		if m[2] == "less" {
			return s.Life <= n, true
		}
		return s.Life >= n, true
	case tpcMoreThanYou.MatchString(cond):
		m := tpcMoreThanYou.FindStringSubmatch(cond)
		me := controllerSeat(src)
		if me < 0 || me >= len(gs.Seats) {
			return false, false
		}
		return countSeatPerms(gs, seat, m[1]) > countSeatPerms(gs, me, m[1]), true
	case tpcMostLands.MatchString(cond):
		m := tpcMostLands.FindStringSubmatch(cond)
		mine := countSeatPerms(gs, seat, m[1])
		for i, o := range gs.Seats {
			if i == seat || o == nil || o.Lost || o.LeftGame {
				continue
			}
			if countSeatPerms(gs, i, m[1]) >= mine {
				return false, true
			}
		}
		return true, true
	case tpcNoCast.MatchString(cond):
		return s.Turn.SpellsCast == 0, true
	case tpcControlsA.MatchString(cond):
		noun := tpcControlsA.FindStringSubmatch(cond)[1]
		for _, p := range s.Battlefield {
			if p != nil && !p.PhasedOut && matchesControlFilter(p, noun) {
				return true, true
			}
		}
		return false, true
	case tpcSelfUntap.MatchString(cond):
		if src == nil {
			return false, false
		}
		return !src.Tapped, true
	}
	// A condition that does not mention that player ("if no creatures
	// died this turn"): the generic raw-condition grammar.
	if !strings.Contains(cond, "that player") && !strings.Contains(cond, "they ") {
		if inner := reparseRawCondition(rawIfCondition(cond)); inner != nil {
			return evalCondition(gs, src, inner), true
		}
	}
	return false, false
}

func resolveThatPlayerStepIfResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || src == nil {
		return false
	}
	low := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	m := reThatPlayerStepIf.FindStringSubmatch(low)
	if m == nil {
		return false
	}
	seat, ok := thatPlayerEventSeat(gs)
	if !ok {
		return false
	}
	holds, decided := thatPlayerStepCondition(gs, src, seat, m[1])
	if !decided {
		return false
	}
	gs.LogEvent(Event{
		Kind:   "intervening_if",
		Seat:   seat,
		Source: sourceName(src),
		Details: map[string]interface{}{
			"condition": m[1],
			"holds":     holds,
			"rule":      "603.4",
		},
	})
	if !holds {
		return true
	}
	return resolveResidualByText(gs, src, m[2])
}

// rawIfCondition wraps a condition clause as the raw "if" gate
// reparseRawCondition reads.
func rawIfCondition(cond string) *gameast.Condition {
	return &gameast.Condition{Kind: "if", Args: []interface{}{cond}}
}
