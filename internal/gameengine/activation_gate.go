package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/astload"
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
	if isBoast(ab) {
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
	if gs != nil && perm != nil && !activationConditionHolds(gs, perm, abilityIdx) {
		return false
	}
	if gs != nil && perm != nil && !activationWindowAllows(gs, perm, abilityIdx) {
		return false
	}
	if gs == nil || perm == nil || !ActivatedOnceEachTurn(perm, abilityIdx) {
		return true
	}
	if IsBoastAbility(perm, abilityIdx) && !AttackedThisTurn(gs, perm) {
		return false
	}
	return perm.Flags == nil || perm.Flags[onceEachTurnStampKey(abilityIdx)] != gs.Turn+1
}

// markActivationLimitUsed stamps the use once the activation's costs are
// paid.
func markActivationLimitUsed(gs *GameState, perm *Permanent, abilityIdx int) {
	if gs != nil && perm != nil {
		markActivationWindowUse(gs, perm, abilityIdx)
	}
	if gs == nil || perm == nil || !ActivatedOnceEachTurn(perm, abilityIdx) {
		return
	}
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	perm.Flags[onceEachTurnStampKey(abilityIdx)] = gs.Turn + 1
}

// Boast (#1187). CR 702.142a: "“Boast — [Cost]: [Effect]” means “[Cost]:
// [Effect]. Activate only if this creature attacked this turn and only once
// each turn.”" The exporter keeps the label in Cost.Extra ("boast - {4}{r}");
// the loader lifts the mana (#1206) and leaves the label for this check.

// activatedCostLabel returns the ability-word/keyword label of an activated
// ability's cost ("boast", "exhaust", "domain"), or "".
func activatedCostLabel(ab *gameast.Activated) string {
	if ab == nil {
		return ""
	}
	for _, e := range ab.Cost.Extra {
		if label, _, ok := astload.LabelledCost(e); ok {
			return label
		}
		// Non-mana labelled costs ("exhaust - waterbend {20}", "exhaust -
		// pay six {e}") still carry the label.
		if m := costLabelRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(e))); m != nil {
			return m[1]
		}
	}
	return ""
}

var costLabelRE = regexp.MustCompile(`^([a-z' ]+?) - `)

func isBoast(ab *gameast.Activated) bool {
	return ab != nil && (strings.EqualFold(strings.TrimSpace(ab.TimingRestriction), "boast") || activatedCostLabel(ab) == "boast")
}

// IsBoastAbility reports whether activated ability abilityIdx on perm is a
// boast ability.
func IsBoastAbility(perm *Permanent, abilityIdx int) bool {
	if perm == nil || perm.Card == nil || perm.Card.AST == nil || abilityIdx < 0 || abilityIdx >= len(perm.Card.AST.Abilities) {
		return false
	}
	ab, _ := perm.Card.AST.Abilities[abilityIdx].(*gameast.Activated)
	return isBoast(ab)
}

const attackedTurnFlag = "_attacked_turn"

// markAttackedThisTurn records that perm was declared as an attacker this
// game turn (gs.Turn+1 stamp, so it expires on its own). A new object after
// a zone change starts without it.
func markAttackedThisTurn(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil {
		return
	}
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	if perm.Flags[attackedTurnFlag] != gs.Turn+1 {
		perm.Flags[attacksThisTurnFlag] = 0
	}
	perm.Flags[attackedTurnFlag] = gs.Turn + 1
	perm.Flags[attacksThisTurnFlag]++
}

const attacksThisTurnFlag = "_attacks_this_turn"

// AttacksThisTurn counts the combats this turn in which perm was declared
// as an attacker, the current one included.
func AttacksThisTurn(gs *GameState, perm *Permanent) int {
	if !AttackedThisTurn(gs, perm) {
		return 0
	}
	return perm.Flags[attacksThisTurnFlag]
}

// AttackedThisTurn reports whether perm was declared as an attacker during
// the current game turn.
func AttackedThisTurn(gs *GameState, perm *Permanent) bool {
	return gs != nil && perm != nil && perm.Flags != nil && perm.Flags[attackedTurnFlag] == gs.Turn+1
}

// Ability-word conditions on activated abilities (#1227). "Threshold —
// {1}{U}: ..." means the ability works only while you have threshold. The
// exporter keeps the label in Cost.Extra ("threshold - {1}{u}") and no
// condition, so the ability worked unconditionally.
var activationConditionLabels = map[string]func(gs *GameState, seat int) bool{
	"threshold":     ThresholdActive,
	"delirium":      DeliriumActive,
	"metalcraft":    MetalcraftActive,
	"ferocious":     FerociousActive,
	"hellbent":      HellbentActive,
	"coven":         CovenActive,
	"max speed":     MaxSpeedActive,
	"raid":          RaidActive,
	"spell mastery": SpellMasteryActive,
	"revolt":        RevoltActive,
	"formidable":    formidableActive,
	"corrupted":     corruptedActive,
	"morbid":        func(gs *GameState, _ int) bool { return gs.TurnDeaths > 0 },
	// Fateful hour: you have 5 or less life. Landfall (as a condition): a
	// land entered under your control this turn. Also read by the
	// ability-word instead riders (instead_rider.go).
	"fateful hour": func(gs *GameState, seat int) bool {
		return gs != nil && seat >= 0 && seat < len(gs.Seats) && gs.Seats[seat] != nil && gs.Seats[seat].Life <= 5
	},
	"landfall": func(gs *GameState, seat int) bool {
		return gs != nil && seat >= 0 && seat < len(gs.Seats) && gs.Seats[seat] != nil && gs.Seats[seat].Turn.LandsEntered > 0
	},
}

// formidableActive: creatures you control have total power 8 or greater.
func formidableActive(gs *GameState, seat int) bool {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	total := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && !p.PhasedOut && gs.IsCreatureOf(p) {
			total += gs.PowerOf(p)
		}
	}
	return total >= 8
}

// corruptedActive: an opponent has three or more poison counters.
func corruptedActive(gs *GameState, seat int) bool {
	if gs == nil {
		return false
	}
	for i, s := range gs.Seats {
		if i != seat && s != nil && !s.Lost && s.PoisonCounters >= 3 {
			return true
		}
	}
	return false
}

// costIsQuotedGrantHead spots a cost piece that is really the head of a
// quoted grant (#1256): 'equipped creature has "{t}', 'all slivers have
// "{2}', 'create a 1/1 ... token with "sacrifice this token'. The exporter
// cut such a line at the ':' inside the quote, so the granted ability became
// an activated ability of the granting card itself (an unattached Blazing
// Torch could sacrifice itself to deal 2 damage). No real cost contains a
// double quote: in the 2026-12 export all 373 activated abilities with one
// are this misparse, and the parser fix leaves none.
func costIsQuotedGrantHead(e string) bool {
	return strings.Contains(e, `"`)
}

// activationConditionHolds reports whether an activated ability's
// ability-word condition (if any) is met. An "ability" whose cost text says
// "as long as" is a mis-parsed static (Possessed Aven's threshold grant), not
// an activated ability, and is never activatable; nor is the head of a
// quoted grant (costIsQuotedGrantHead).
func activationConditionHolds(gs *GameState, perm *Permanent, abilityIdx int) bool {
	if perm.Card == nil || perm.Card.AST == nil || abilityIdx < 0 || abilityIdx >= len(perm.Card.AST.Abilities) {
		return true
	}
	ab, ok := perm.Card.AST.Abilities[abilityIdx].(*gameast.Activated)
	if !ok || ab == nil {
		return true
	}
	for _, e := range ab.Cost.Extra {
		if strings.Contains(strings.ToLower(e), "as long as") || costIsQuotedGrantHead(e) {
			return false
		}
	}
	if check, ok := activationConditionLabels[activatedCostLabel(ab)]; ok {
		return check(gs, perm.Controller)
	}
	return true
}
