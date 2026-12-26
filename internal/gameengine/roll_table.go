package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// roll_table.go — d20 result tables (#1428).
//
// "Roll a d20." followed by "1-9 | ...", "10-19 | ...", "20 | ..." rows
// (Cone of Cold, Contact Other Plane, Swarming Goblins and ~30 more). The
// export splits the table into one Static per row with no args; the loader
// (astload/roll_table.go) folds the rows back into one roll_table effect
// on the rolling ability:
//
//	roll_table [sides, rollSelf, modifier, roll_table_entry{lo, hi, text, rider...}...]
//
// Only the row whose range holds the result resolves: its text (by the
// residual-text resolver) and then its riders (typed effects, or raw
// sentences resolved by text). Text the resolver does not recognise is
// reported as a parser_gap, as the unhandled row was before.

// rollDieEffect rolls a die with the given number of sides for src's
// controller, logs the roll and fires the roll_dice trigger.
func rollDieEffect(gs *GameState, src *Permanent, sides int) int {
	if sides <= 0 {
		sides = 6
	}
	result := 1
	if gs.Rng != nil {
		result = gs.Rng.Intn(sides) + 1
	}
	gs.LogEvent(Event{
		Kind:   "roll_die",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Amount: result,
		Details: map[string]interface{}{
			"sides": sides,
		},
	})
	// Dispatch per-card trigger so dice-matters cards can react.
	FireCardTrigger(gs, "roll_dice", map[string]interface{}{
		"seat":   controllerSeat(src),
		"result": result,
		"sides":  sides,
	})
	return result
}

func resolveRollTable(gs *GameState, src *Permanent, e *gameast.ModificationEffect) {
	if gs == nil || e == nil || len(e.Args) < 3 {
		return
	}
	sides, _ := asInt(e.Args[0])
	rollSelf, _ := e.Args[1].(bool)
	modifier, _ := e.Args[2].(string)
	var targets []Target
	total := 0
	if graveyardReturnRoll(e) {
		var ok bool
		targets, total, ok = graveyardReturnRollContext(gs, src)
		if !ok {
			gs.LogEvent(Event{Kind: "parser_gap", Seat: controllerSeat(src), Source: sourceName(src), Details: map[string]interface{}{"reason": "missing_graveyard_roll_target_context"}})
			return
		}
	}

	result := gs.lastDieRoll
	gs.lastDieRoll = 0
	if rollSelf || result <= 0 {
		result = rollDieEffect(gs, src, sides)
	}
	if graveyardReturnRoll(e) {
		result += total
	} else {
		result += rollTableModifierValue(gs, src, modifier)
	}

	seat := controllerSeat(src)
	for _, a := range e.Args[3:] {
		row, ok := a.(*gameast.ModificationEffect)
		if !ok || row == nil || row.ModKind != "roll_table_entry" || len(row.Args) < 3 {
			continue
		}
		lo, _ := asInt(row.Args[0])
		hi, _ := asInt(row.Args[1])
		if result < lo || result > hi {
			continue
		}
		text, _ := row.Args[2].(string)
		gs.LogEvent(Event{
			Kind:   "roll_table",
			Seat:   seat,
			Source: sourceName(src),
			Amount: result,
			Details: map[string]interface{}{
				"lo":   lo,
				"hi":   hi,
				"text": text,
			},
		})
		if graveyardReturnRoll(e) {
			resolveGraveyardReturnRollRow(gs, src, targets, total, lo)
			return
		}
		if text != "" {
			rollTableResolveText(gs, src, text)
		}
		for _, rider := range row.Args[3:] {
			if gs.CheckEnd() {
				return
			}
			switch r := rider.(type) {
			case gameast.Effect:
				if r != nil {
					ResolveEffect(gs, src, r)
				}
			case string:
				rollTableResolveText(gs, src, r)
			}
		}
		return // rows do not overlap; the first match is the row
	}
}

// rollTableModifierValue evaluates the "and add / subtract ..." clause of
// the roll (loader names it; "" adds nothing).
func rollTableModifierValue(gs *GameState, src *Permanent, modifier string) int {
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	s := gs.Seats[seat]
	switch modifier {
	case "add_hand_size":
		return len(s.Hand)
	case "sub_hand_size":
		return -len(s.Hand)
	case "add_greatest_power":
		best := 0
		for _, p := range s.Battlefield {
			if p != nil && p.IsCreature() {
				if pw := gs.PowerOf(p); pw > best {
					best = pw
				}
			}
		}
		return best
	}
	return 0
}

// rollTableResolveText resolves one sentence of a row by text, reporting
// a parser_gap when the text resolver does not recognise it.
func rollTableResolveText(gs *GameState, src *Permanent, text string) {
	if rollTableResolveClauses(gs, src, text) || resolveResidualByText(gs, src, text) {
		return
	}
	if src != nil {
		if src.Flags == nil {
			src.Flags = map[string]int{}
		}
		src.Flags["parser_gap"]++
	}
	gs.LogEvent(Event{
		Kind:   "parser_gap",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Details: map[string]interface{}{
			"snippet": "roll_table_row: " + text,
			"reason":  "unresolved_roll_table_row",
		},
	})
}

var (
	rollTableClauseSplitRE = regexp.MustCompile(`,? then |,? and (?:you |each |that )`)
	rollTableScryRE        = regexp.MustCompile(`^scry (\w+)$`)
	rollTableOppLoseRE     = regexp.MustCompile(`^each opponent loses (\w+) life$`)
	rollTableEachDrawRE    = regexp.MustCompile(`^each player draws (\w+) cards?$`)
	rollTableSacRE         = regexp.MustCompile(`^each (opponent|player) sacrifices (\w+) (nonland permanent|permanent|creature|artifact|enchantment|land)s?$`)
)

// rollTableResolveClauses resolves a compound row ("scry 2, then draw two
// cards", "each opponent loses 2 life and you gain 2 life") clause by
// clause. It reports true only when every clause resolved; nothing is
// executed unless all of them can be.
func rollTableResolveClauses(gs *GameState, src *Permanent, text string) bool {
	text = strings.TrimSpace(strings.TrimSuffix(strings.ToLower(text), "."))
	idx := rollTableClauseSplitRE.FindAllStringIndex(text, -1)
	var clauses []string
	start := 0
	for _, m := range idx {
		clauses = append(clauses, text[start:m[0]])
		// keep the subject word of an "and you / and each / and that" split
		rest := text[m[0]:m[1]]
		start = m[1]
		for _, subj := range []string{"you ", "each ", "that "} {
			if strings.HasSuffix(rest, subj) {
				start = m[1] - len(subj)
			}
		}
	}
	clauses = append(clauses, text[start:])
	for i, c := range clauses {
		clauses[i] = strings.TrimSpace(strings.TrimSuffix(c, " of their choice"))
		if clauses[i] == "" {
			return false
		}
	}
	// Check every clause is one we can run before running any.
	for _, c := range clauses {
		if !rollTableClauseKnown(c) {
			return false
		}
	}
	for _, c := range clauses {
		if gs.CheckEnd() {
			return true
		}
		if !rollTableRunClause(gs, src, c) {
			resolveResidualByText(gs, src, c)
		}
	}
	return true
}

func rollTableCount(w string) (int, bool) {
	if n, err := strconv.Atoi(w); err == nil {
		return n, true
	}
	n, ok := blockNumberOnes[w]
	return n, ok
}

// rollTableClauseKnown: the clause is one rollTableRunClause runs, or a
// shape the residual resolver recognises (checked on a throwaway copy is
// not possible, so only the self-contained single-verb forms qualify).
func rollTableClauseKnown(c string) bool {
	if m := rollTableSacRE.FindStringSubmatch(c); m != nil {
		_, ok := rollTableCount(m[2])
		return ok
	}
	for _, re := range []*regexp.Regexp{rollTableScryRE, rollTableOppLoseRE, rollTableEachDrawRE} {
		if m := re.FindStringSubmatch(c); m != nil {
			_, ok := rollTableCount(m[1])
			return ok
		}
	}
	return rollTableResidualClauseRE.MatchString(c)
}

// rollTableResidualClauseRE: single clauses resolveResidualByText runs.
var rollTableResidualClauseRE = regexp.MustCompile(`^(?:you )?(?:draw (?:a|\w+) cards?|gain \w+ life|lose \w+ life|each opponent sacrifices an? (?:creature|permanent))$`)

func rollTableRunClause(gs *GameState, src *Permanent, c string) bool {
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) {
		return false
	}
	if m := rollTableScryRE.FindStringSubmatch(c); m != nil {
		n, _ := rollTableCount(m[1])
		Scry(gs, seat, n)
		return true
	}
	if m := rollTableOppLoseRE.FindStringSubmatch(c); m != nil {
		n, _ := rollTableCount(m[1])
		for _, opp := range gs.LivingOpponents(seat) {
			LoseLife(gs, opp, n, sourceName(src))
		}
		return true
	}
	if m := rollTableSacRE.FindStringSubmatch(c); m != nil {
		n, _ := rollTableCount(m[2])
		var seats []int
		if m[1] == "player" {
			for _, p := range apnapOrder(gs) {
				if gs.Seats[p] != nil && !gs.Seats[p].Lost {
					seats = append(seats, p)
				}
			}
		} else {
			seats = gs.LivingOpponents(seat)
		}
		for _, p := range seats {
			for i := 0; i < n; i++ {
				var cands []*Permanent
				for _, q := range gs.Seats[p].Battlefield {
					if q != nil && !q.PhasedOut && rollTableSacMatches(q, m[3]) {
						cands = append(cands, q)
					}
				}
				victim := ChooseForcedSacrifice(gs, p, cands, "roll_table")
				if victim == nil {
					break
				}
				SacrificePermanent(gs, victim, "roll_table")
			}
		}
		return true
	}
	if m := rollTableEachDrawRE.FindStringSubmatch(c); m != nil {
		n, _ := rollTableCount(m[1])
		for _, p := range apnapOrder(gs) {
			if gs.Seats[p] != nil && !gs.Seats[p].Lost {
				DrawCards(gs, p, n, src)
			}
		}
		return true
	}
	return false
}

func rollTableSacMatches(q *Permanent, kind string) bool {
	switch kind {
	case "permanent":
		return true
	case "nonland permanent":
		return !q.IsLand()
	case "creature":
		return q.IsCreature()
	case "artifact":
		return q.IsArtifact()
	case "enchantment":
		return q.IsEnchantment()
	case "land":
		return q.IsLand()
	}
	return false
}
