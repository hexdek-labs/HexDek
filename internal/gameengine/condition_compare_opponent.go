package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// condition_compare_opponent.go — conditions that compare you with an
// opponent: "if you have less life than an opponent" and "if you control
// fewer creatures than an opponent" (Timely Reinforcements), "if an
// opponent controls more lands than you" (Gift of Estates), "if an opponent
// has more life than you" (Sunset Revelry), "if target opponent has more
// cards in hand than you". True when at least one opponent still in the
// game satisfies the comparison.

const compareOpponentCondKind = "compare_opponent"

var (
	reCmpYouLife  = regexp.MustCompile(`^you have (less|more) life than (?:an|any|target) opponent$`)
	reCmpOppLife  = regexp.MustCompile(`^(?:an|target) opponent has (less|more) life than you$`)
	reCmpYouCtrl  = regexp.MustCompile(`^you control (fewer|more) ([a-z]+) than (?:an|any|target) opponent$`)
	reCmpOppCtrl  = regexp.MustCompile(`^(?:an|target) opponent controls (fewer|more) ([a-z]+) than you$`)
	reCmpOppHand  = regexp.MustCompile(`^(?:an|target) opponent has (fewer|more) cards in (?:their )?hand than you$`)
	reCmpYouHand  = regexp.MustCompile(`^you have (fewer|more) cards in (?:your )?hand than (?:an|any|target) opponent$`)
	compareNouns  = map[string]string{"creatures": "creature", "lands": "land", "artifacts": "artifact", "enchantments": "enchantment", "permanents": "permanent", "planeswalkers": "planeswalker"}
)

// parseCompareOpponent returns Condition{compare_opponent, [you_more,
// resource]} where you_more says whether YOU must have more of resource
// than some opponent, or nil.
func parseCompareOpponent(cond string) *gameast.Condition {
	mk := func(youMore bool, res string) *gameast.Condition {
		return &gameast.Condition{Kind: compareOpponentCondKind, Args: []interface{}{youMore, res}}
	}
	more := func(w string) bool { return w == "more" }
	switch {
	case reCmpYouLife.MatchString(cond):
		return mk(more(reCmpYouLife.FindStringSubmatch(cond)[1]), "life")
	case reCmpOppLife.MatchString(cond):
		return mk(!more(reCmpOppLife.FindStringSubmatch(cond)[1]), "life")
	case reCmpYouHand.MatchString(cond):
		return mk(more(reCmpYouHand.FindStringSubmatch(cond)[1]), "hand")
	case reCmpOppHand.MatchString(cond):
		return mk(!more(reCmpOppHand.FindStringSubmatch(cond)[1]), "hand")
	}
	if m := reCmpYouCtrl.FindStringSubmatch(cond); m != nil && compareNouns[m[2]] != "" {
		return mk(more(m[1]), "type:"+compareNouns[m[2]])
	}
	if m := reCmpOppCtrl.FindStringSubmatch(cond); m != nil && compareNouns[m[2]] != "" {
		return mk(!more(m[1]), "type:"+compareNouns[m[2]])
	}
	return nil
}

func compareResource(gs *GameState, seat int, res string) int {
	s := gs.Seats[seat]
	switch {
	case res == "life":
		return s.Life
	case res == "hand":
		return len(s.Hand)
	case strings.HasPrefix(res, "type:"):
		t := strings.TrimPrefix(res, "type:")
		if t == "permanent" {
			return len(s.Battlefield)
		}
		return countPermanentsByTypeLayered(gs, seat, t)
	}
	return 0
}

func evalCompareOpponent(gs *GameState, src *Permanent, c *gameast.Condition) bool {
	if len(c.Args) < 2 {
		return false
	}
	youMore, _ := c.Args[0].(bool)
	res, _ := c.Args[1].(string)
	seat := controllerSeat(src)
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	mine := compareResource(gs, seat, res)
	for _, o := range gs.Opponents(seat) {
		if o < 0 || o >= len(gs.Seats) || gs.Seats[o] == nil || gs.Seats[o].Lost {
			continue
		}
		theirs := compareResource(gs, o, res)
		if (youMore && mine > theirs) || (!youMore && mine < theirs) {
			return true
		}
	}
	return false
}
