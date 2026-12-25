package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Activation windows and use counts (#1188 part 2). The exporter writes the
// restriction sentence into Activated.TimingRestriction ("activate only
// during your upkeep") or into a following Static node ("activate only if
// there are seven or more cards in your graveyard"). Before this, only
// "sorcery", exhaust, power-up and (since #1219) "once each turn" were
// enforced.

// activationRestrictionTexts returns the restriction sentences that apply
// to activated ability abilityIdx: its TimingRestriction plus any "activate
// only ..." / "activate no more than ..." Static that follows it before the
// next Activated node.
func activationRestrictionTexts(perm *Permanent, abilityIdx int) []string {
	if perm == nil || perm.Card == nil || perm.Card.AST == nil {
		return nil
	}
	abs := perm.Card.AST.Abilities
	if abilityIdx < 0 || abilityIdx >= len(abs) {
		return nil
	}
	ab, ok := abs[abilityIdx].(*gameast.Activated)
	if !ok || ab == nil {
		return nil
	}
	var out []string
	if tr := strings.ToLower(strings.TrimSpace(ab.TimingRestriction)); tr != "" {
		out = append(out, tr)
	}
	for j := abilityIdx + 1; j < len(abs); j++ {
		switch n := abs[j].(type) {
		case *gameast.Activated:
			return out
		case *gameast.Static:
			raw := strings.ToLower(strings.TrimSpace(n.Raw))
			if n != nil && (strings.HasPrefix(raw, "activate only") || strings.HasPrefix(raw, "activate no more than")) {
				out = append(out, raw)
			}
		}
	}
	return out
}

var (
	totalPowerRE = regexp.MustCompile(`creatures you control have total power (\d+) or greater`)
	useCountRE   = regexp.MustCompile(`activate no more than (twice|three times) each turn`)
)

// activationWindowAllows checks phase/step windows and "only if <fact>"
// conditions for the ability's restriction sentences. Unknown sentences
// allow (no guess).
func activationWindowAllows(gs *GameState, perm *Permanent, abilityIdx int) bool {
	if !sagaGainedAbilityReady(perm, abilityIdx) {
		return false
	}
	if graveyardOnlyActivated(perm, abilityIdx) {
		return false
	}
	ctrl := perm.Controller
	for _, r := range activationRestrictionTexts(perm, abilityIdx) {
		if !restrictionHolds(gs, perm, ctrl, abilityIdx, r) {
			return false
		}
	}
	return true
}

func restrictionHolds(gs *GameState, perm *Permanent, ctrl, abilityIdx int, r string) bool {
	yourTurn := gs.Active == ctrl
	// Phase / step windows.
	if strings.Contains(r, "during your turn") && !yourTurn {
		return false
	}
	if strings.Contains(r, "during your upkeep") && !(yourTurn && gs.Step == "upkeep") {
		return false
	}
	if strings.Contains(r, "during any upkeep") && gs.Step != "upkeep" {
		return false
	}
	if strings.Contains(r, "before attackers are declared") && !beforeAttackersDeclared(gs, ctrl) {
		return false
	}
	if strings.Contains(r, "during combat") && gs.Phase != "combat" {
		return false
	}
	if strings.Contains(r, "during the declare blockers step") && gs.Step != "declare_blockers" {
		return false
	}
	if strings.Contains(r, "during the end of combat step") && gs.Step != "end_of_combat" {
		return false
	}
	// "Only if <fact>" conditions.
	if seat := gs.Seats[ctrl]; seat != nil {
		switch {
		case strings.Contains(r, "only if an opponent lost life this turn"):
			if !opponentLostLifeThisTurn(gs, ctrl) {
				return false
			}
		case strings.Contains(r, "only if there are seven or more cards in your graveyard"):
			if !ThresholdActive(gs, ctrl) {
				return false
			}
		case strings.Contains(r, "only if there are four or more card types among cards in your graveyard"):
			if !DeliriumActive(gs, ctrl) {
				return false
			}
		case strings.Contains(r, "only if you control three or more artifacts"):
			if !MetalcraftActive(gs, ctrl) {
				return false
			}
		case strings.Contains(r, "only if you have no cards in hand"):
			if !HellbentActive(gs, ctrl) {
				return false
			}
		case strings.Contains(r, "only if a creature died this turn"):
			if gs.TurnDeaths <= 0 {
				return false
			}
		case strings.Contains(r, "only if you control three or more creatures with different powers"):
			if !CovenActive(gs, ctrl) {
				return false
			}
		case strings.Contains(r, "only if an opponent has three or more poison counters"):
			if !opponentHasPoison(gs, ctrl, 3) {
				return false
			}
		case strings.Contains(r, "only if you created a token this turn"):
			// Idol of Oblivion (tape r5 g403: ten illegal draws).
			if seat.Turn.TokensCreated <= 0 {
				return false
			}
		case strings.Contains(r, "only if you have the city's blessing"):
			if !HasCitysBlessing(gs, ctrl) {
				return false
			}
		case strings.Contains(r, "only if you attacked this turn"):
			if !seat.Turn.Attacked {
				return false
			}
		case strings.Contains(r, "only if you've cast a noncreature spell this turn"):
			if !castThisTurnMatching(seat, func(types []string) bool { return !typesInclude(types, "creature") }) {
				return false
			}
		case strings.Contains(r, "only if you've cast an instant or sorcery spell this turn"):
			if !castThisTurnMatching(seat, func(types []string) bool {
				return typesInclude(types, "instant") || typesInclude(types, "sorcery")
			}) {
				return false
			}
		}
		if m := totalPowerRE.FindStringSubmatch(r); m != nil {
			n, _ := strconv.Atoi(m[1])
			if totalPowerControlled(gs, ctrl) < n {
				return false
			}
		}
	}
	// "Activate only once" (no "each turn"): once per object, ever.
	if r == "activate only once" {
		return perm.Flags == nil || perm.Flags[activatedOnceEverKey(abilityIdx)] == 0
	}
	// "Activate no more than twice / three times each turn".
	if m := useCountRE.FindStringSubmatch(r); m != nil {
		limit := 2
		if m[1] == "three times" {
			limit = 3
		}
		return usesThisTurn(gs, perm, abilityIdx) < limit
	}
	return true
}

func beforeAttackersDeclared(gs *GameState, ctrl int) bool {
	if gs.Active != ctrl || gs.Seats[ctrl] == nil || gs.Seats[ctrl].Turn.Attacked {
		return false
	}
	if gs.Phase == "combat" {
		return gs.Step == "beginning_of_combat" || gs.Step == ""
	}
	return gs.Phase != "ending" && !strings.Contains(gs.Phase+gs.Step, "postcombat")
}

func opponentLostLifeThisTurn(gs *GameState, ctrl int) bool {
	for i, s := range gs.Seats {
		if i != ctrl && s != nil && !s.Lost && s.Turn.LifeLost > 0 {
			return true
		}
	}
	return false
}

func opponentHasPoison(gs *GameState, ctrl, n int) bool {
	for i, s := range gs.Seats {
		if i != ctrl && s != nil && !s.Lost && s.PoisonCounters >= n {
			return true
		}
	}
	return false
}

func totalPowerControlled(gs *GameState, ctrl int) int {
	total := 0
	for _, p := range gs.Seats[ctrl].Battlefield {
		if p != nil && !p.PhasedOut && gs.IsCreatureOf(p) {
			total += gs.PowerOf(p)
		}
	}
	return total
}

func activatedOnceEverKey(abilityIdx int) string {
	return "_activated_once_ever_" + strconv.Itoa(abilityIdx)
}

func usesTurnKey(abilityIdx int) string  { return "_activated_uses_turn_" + strconv.Itoa(abilityIdx) }
func usesCountKey(abilityIdx int) string { return "_activated_uses_n_" + strconv.Itoa(abilityIdx) }

func usesThisTurn(gs *GameState, perm *Permanent, abilityIdx int) int {
	if perm.Flags == nil || perm.Flags[usesTurnKey(abilityIdx)] != gs.Turn+1 {
		return 0
	}
	return perm.Flags[usesCountKey(abilityIdx)]
}

// markActivationWindowUse records "activate only once" and "no more than N
// each turn" uses once costs are paid.
func markActivationWindowUse(gs *GameState, perm *Permanent, abilityIdx int) {
	for _, r := range activationRestrictionTexts(perm, abilityIdx) {
		if perm.Flags == nil {
			perm.Flags = map[string]int{}
		}
		if r == "activate only once" {
			perm.Flags[activatedOnceEverKey(abilityIdx)] = 1
		}
		if useCountRE.MatchString(r) {
			n := usesThisTurn(gs, perm, abilityIdx)
			perm.Flags[usesTurnKey(abilityIdx)] = gs.Turn + 1
			perm.Flags[usesCountKey(abilityIdx)] = n + 1
		}
	}
}

// castThisTurnMatching reports whether seat cast a spell this turn whose
// types satisfy pred.
func castThisTurnMatching(seat *Seat, pred func([]string) bool) bool {
	for _, c := range seat.Turn.Casts {
		if pred(c.Types) {
			return true
		}
	}
	return false
}

func typesInclude(types []string, want string) bool {
	for _, t := range types {
		if strings.EqualFold(t, want) {
			return true
		}
	}
	return false
}

var sagaGainsChapterRE = regexp.MustCompile(`^(i|ii|iii|iv|v|vi) - this saga gains `)

// sagaGainedAbilityReady gates an ability a Saga chapter grants ("II —
// This Saga gains '{2}, {T}: ...'", Urza's Saga). The exporter keeps it as
// an ordinary Activated node, so it was usable before its chapter. It is
// ready once the Saga has at least that chapter's lore counters (CR
// 714.2b).
func sagaGainedAbilityReady(perm *Permanent, abilityIdx int) bool {
	if perm == nil || perm.Card == nil || perm.Card.AST == nil ||
		abilityIdx < 0 || abilityIdx >= len(perm.Card.AST.Abilities) {
		return true
	}
	a, ok := perm.Card.AST.Abilities[abilityIdx].(*gameast.Activated)
	if !ok || a == nil {
		return true
	}
	m := sagaGainsChapterRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(a.Raw)))
	if m == nil {
		return true
	}
	need := map[string]int{"i": 1, "ii": 2, "iii": 3, "iv": 4, "v": 5, "vi": 6}[m[1]]
	return perm.Counters != nil && perm.Counters["lore"] >= need
}

// graveyardOnlyActivated reports an ability whose cost exiles "this card
// from your graveyard" (Renew, Kheru Goldkeeper; Scavenge-style text): it
// can be activated only while the card is in the graveyard, never from
// the battlefield (tape r8 g704: Renew was activated from the battlefield
// and exiled the permanent).
func graveyardOnlyActivated(perm *Permanent, abilityIdx int) bool {
	if perm == nil || perm.Card == nil || perm.Card.AST == nil ||
		abilityIdx < 0 || abilityIdx >= len(perm.Card.AST.Abilities) {
		return false
	}
	a, ok := perm.Card.AST.Abilities[abilityIdx].(*gameast.Activated)
	if !ok || a == nil {
		return false
	}
	raw := strings.ToLower(a.Raw)
	if i := strings.Index(raw, ":"); i >= 0 {
		raw = raw[:i]
	}
	return strings.Contains(raw, "exile this card from your graveyard") ||
		strings.Contains(raw, "exile ~ from your graveyard")
}
