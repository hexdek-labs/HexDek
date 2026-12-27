package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// roll_result_gate.go — "If the result is ..., <effect>" after a die roll.
//
//	Sword of Hours  "Whenever equipped creature deals combat damage, roll a
//	                 d12. If the result is greater than the damage dealt or
//	                 the result is 12, double the number of +1/+1 counters
//	                 on that creature."
//	Arden Angel     "... roll a four-sided die. If the result is 1, return
//	                 ~ from your graveyard to the battlefield."
//	The Deck of Many Things  "... If the result is 0 or less, discard your
//	                 hand."
//
// The export puts the gated sentence in its own if_intervening_tail Static,
// which nothing connected to the roll: the sentence never resolved (tape
// r18 g1706 #593: Haliya rolled 9 after dealing 6 and her counters stayed
// at 3). The gate is now a continuation of the rolling ability and is read
// against the roll that ability just made (gs.lastDieRoll) and, for "the
// damage dealt", the trigger's own event amount.

var (
	rollResultCmpRE    = regexp.MustCompile(`^the result is (\d+)(?: or (less|lower|greater|higher|more))?$`)
	rollResultDamageRE = regexp.MustCompile(`^the result is greater than the damage dealt$`)
)

// isRollResultCondition reports whether cond is a "the result is ..." gate.
func isRollResultCondition(cond string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(cond)), "the result is ")
}

// rollResultConditionAllows evaluates a "the result is ..." gate. decided
// is false for a clause it cannot read (the body then does not resolve:
// a gate never passes on a guess).
func rollResultConditionAllows(gs *GameState, src *Permanent, cond string) (allow, decided bool) {
	if gs == nil {
		return false, false
	}
	roll := gs.lastDieRoll
	c := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(cond)), ".")
	parts := strings.Split(c, " or the result is ")
	for i, p := range parts {
		if i > 0 {
			p = "the result is " + p
		}
		p = strings.TrimSpace(p)
		switch {
		case rollResultDamageRE.MatchString(p):
			dealt, _ := evalChainScaling(gs, src, &gameast.ScalingAmount{ScalingKind: "that_much"})
			if roll > dealt {
				return true, true
			}
		default:
			m := rollResultCmpRE.FindStringSubmatch(p)
			if m == nil {
				return false, false
			}
			n, _ := strconv.Atoi(m[1])
			switch m[2] {
			case "":
				if roll == n {
					return true, true
				}
			case "less", "lower":
				if roll <= n {
					return true, true
				}
			default:
				if roll >= n {
					return true, true
				}
			}
		}
	}
	return false, true
}
