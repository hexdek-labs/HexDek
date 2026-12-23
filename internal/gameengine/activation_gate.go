package gameengine

import (
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// "Activate only once each turn" (#1188).
//
// CR 602.5b: "If an activated ability has a restriction on its use (for
// example, “Activate only once each turn”), the restriction continues to
// apply to that object even if its controller changes." So the limit is
// stamped on the Permanent (the object), not the seat: a control change
// keeps the stamp, and a permanent that leaves and returns is a new
// Permanent with a fresh limit (CR 400.7). The stamp holds gs.Turn+1, so it
// expires lazily at the next game turn with no reset site.

const onceEachTurnStampPrefix = "_activated_once_turn_"

func onceEachTurnStampKey(abilityIdx int) string {
	return onceEachTurnStampPrefix + strconv.Itoa(abilityIdx)
}

// rawSaysOnceEachTurn matches the restriction sentence, alone ("activate
// only once each turn") or combined ("activate only if an opponent lost
// life this turn and only once each turn", "activate only as a sorcery and
// only once each turn").
func rawSaysOnceEachTurn(raw string) bool {
	low := strings.ToLower(raw)
	return strings.Contains(low, "activate") && strings.Contains(low, "only once each turn")
}

// ActivatedOnceEachTurn reports whether activated ability abilityIdx on perm
// carries "Activate only once each turn". The parser emits three shapes:
// TimingRestriction "once_per_turn"; the sentence kept in the ability's
// Raw; or the sentence split off into a following Static node (it then
// belongs to the nearest preceding Activated ability).
func ActivatedOnceEachTurn(perm *Permanent, abilityIdx int) bool {
	if perm == nil || perm.Card == nil || perm.Card.AST == nil {
		return false
	}
	abs := perm.Card.AST.Abilities
	if abilityIdx < 0 || abilityIdx >= len(abs) {
		return false
	}
	ab, ok := abs[abilityIdx].(*gameast.Activated)
	if !ok || ab == nil {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(ab.TimingRestriction), "once_per_turn") || rawSaysOnceEachTurn(ab.Raw) {
		return true
	}
	for j := abilityIdx + 1; j < len(abs); j++ {
		switch n := abs[j].(type) {
		case *gameast.Activated:
			return false
		case *gameast.Static:
			if n != nil && rawSaysOnceEachTurn(n.Raw) {
				return true
			}
		}
	}
	return false
}

// ActivationLimitAllows reports whether perm's ability abilityIdx may be
// activated now under its use limits. Shared by ActivateAbility and the AI's
// activation enumerator so the AI is never offered an ability that would be
// refused.
func ActivationLimitAllows(gs *GameState, perm *Permanent, abilityIdx int) bool {
	if gs == nil || perm == nil || !ActivatedOnceEachTurn(perm, abilityIdx) {
		return true
	}
	return perm.Flags == nil || perm.Flags[onceEachTurnStampKey(abilityIdx)] != gs.Turn+1
}

// markActivationLimitUsed stamps the use once the activation's costs are
// paid.
func markActivationLimitUsed(gs *GameState, perm *Permanent, abilityIdx int) {
	if gs == nil || perm == nil || !ActivatedOnceEachTurn(perm, abilityIdx) {
		return
	}
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	perm.Flags[onceEachTurnStampKey(abilityIdx)] = gs.Turn + 1
}
