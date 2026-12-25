package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// hasDerivedCountClause reports whether an etb_with_counters arg list carries a
// derived-count clause (where_x: / for_each: / equal_to:) — meaning the "x"
// count is computed from board state (Voracious Wurm, Prime Speaker Zegana,
// Bioessence Hydra), NOT the spell's cast X.
func hasDerivedCountClause(args []interface{}) bool {
	for _, a := range args {
		s, ok := a.(string)
		if !ok {
			continue
		}
		s = strings.ToLower(s)
		if strings.HasPrefix(s, "where_x:") || strings.HasPrefix(s, "for_each:") ||
			strings.HasPrefix(s, "equal_to:") {
			return true
		}
	}
	return false
}

// ApplyStaticETBCounters walks the entering permanent's AST for Static
// abilities whose Modification.ModKind == "etb_with_counters" and applies
// the counter delta. Covers the generic templated phrase
// "this creature enters with N <kind> counter(s) on it" (CR §122.1g —
// self-replacement effect that modifies the act of entering, per §614.1d).
//
// Without this, cards with `Static{Modification: etb_with_counters}` but
// no per-card OnETB handler entered the battlefield with no counters at
// all — fine for "enters with one ability counter" cards that are
// nonsense at 0/0, but catastrophic for 0/0 creatures like District
// Mascot whose printed P/T is literally 0/0 and rely on the ETB counter
// to be playable. They survived as 0/0 creatures, and the SBA 704.5f
// kill window depended on whether the next state-based pass swept
// before the loki invariant check observed them.
//
// The generic effect-side handler at `resolveModificationEffect` (case
// "etb_with_counters") already existed for cases where the modification
// shows up as a resolving effect — but Static abilities don't resolve
// through the stack, so that handler was unreachable for District
// Mascot's shape. This primitive wires the Static→counter path.
//
// Args[0] is the count (int, default 1); Args[1] is the counter kind
// (string, default "+1/+1"). Matches `resolveModificationEffect`'s
// `etb_with_counters` arg shape so the same AST node works either way.
func ApplyStaticETBCounters(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil || perm.Card == nil || perm.Card.AST == nil {
		return
	}
	// Face-down permanents have no abilities (CR §708.2).
	if perm.Flags != nil && perm.Flags["face_down"] != 0 {
		return
	}
	for _, ab := range perm.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil {
			continue
		}
		if st.Modification.ModKind != "etb_with_counters" {
			continue
		}
		// CR §702.33 — "if ~ was kicked, it enters with N counters." The
		// parser stamps a Condition (e.g. {kicked}) on the Static; honor
		// it so Grunn enters with 0 counters unkicked and N when kicked.
		// Unconditional statics (Condition == nil) always apply.
		if st.Condition != nil && !evalCondition(gs, perm, st.Condition) {
			continue
		}
		count := resolveETBCounterCount(gs, perm, st.Modification.Args)
		if hasDerivedCountClause(st.Modification.Args) {
			// The count depends on the board as it entered; remember it
			// for the legality re-check (the board may have moved on).
			if perm.Flags == nil {
				perm.Flags = map[string]int{}
			}
			perm.Flags[etbDerivedCountersFlag] = count
		}
		if count <= 0 {
			continue
		}
		counterKind := "+1/+1"
		if len(st.Modification.Args) > 1 {
			if k, ok := st.Modification.Args[1].(string); ok && k != "" {
				counterKind = k
			}
		}
		placed := PutCountersTriggered(gs, perm, counterKind, count, perm)
		// Record what the self-replacement actually placed (post-§616) so the
		// §614.1c legality check can tell "the counter was applied then removed"
		// (e.g. §704.5q +1/+1 / -1/-1 annihilation) from "the counter was never
		// applied" (the District Mascot wiring bug it targets). Keyed per kind;
		// accumulates across re-applications (enters-as-a-copy re-runs this).
		if placed > 0 {
			if perm.Flags == nil {
				perm.Flags = map[string]int{}
			}
			perm.Flags["_etb_placed:"+counterKind] += placed
		}
		gs.LogEvent(Event{
			Kind:   "etb_with_counters",
			Seat:   perm.Controller,
			Source: perm.Card.DisplayName(),
			Amount: count,
			Details: map[string]interface{}{
				"counter_kind": counterKind,
				"path":         "static_self_replacement",
			},
		})
	}
	gs.InvalidateCharacteristicsCache()
}

// resolveETBCounterCount resolves the count argument of an
// `etb_with_counters` modification against the entering permanent.
//
// Args[0] is normally a literal int ("enters with 3 +1/+1 counters").
// Some cards encode a VARIABLE count where the AST stamps the string
// "var" (e.g. Everflowing Chalice / Astral Cornucopia:
// Args = ["var", "charge", "for_each:time it was kicked"]). For those
// the count comes from how many times the spell was kicked, mirrored
// onto perm.Flags["multikick_count"] at ETB (0 when unkicked → 0
// counters, which is rules-correct). Shared by both the Static-ability
// path (ApplyStaticETBCounters) and the resolving-effect path
// (resolveModificationEffect case "etb_with_counters").
func resolveETBCounterCount(gs *GameState, perm *Permanent, args []interface{}) int {
	if len(args) == 0 {
		return 1
	}
	// "enters with X counters, where X is the number of other creatures on
	// the battlefield" / "a counter for each creature card in your
	// graveyard" / "equal to …": count the phrase (#1399: Custodi
	// Soulbinders entered with 0 and died). A phrase the counter doesn't
	// understand ("for each time it was kicked") keeps the legacy reads
	// below.
	if n, ok := derivedETBCounterCount(gs, perm, args); ok {
		return n
	}
	// Variable count.
	if s, ok := args[0].(string); ok {
		switch s {
		case "x", "X":
			// "enters with X <counter> counters" where X is the spell's CHOSEN
			// X ({X}/{X}{X} cost): Chalice of the Void (charge), Walking
			// Ballista / Hangarback / every X-Hydra (+1/+1), Astral Cornucopia
			// (charge). These have NO kicker, so the old "x"→multikick_count
			// read returned 0 — they all entered with ZERO counters (the
			// reported Chalice bug, 81 cards corpus-wide). Read the chosen X,
			// mirrored onto perm.Flags["chosen_x"] at ETB.
			//
			// EXCEPTION: a derived-X clause (where_x: / for_each: / equal_to:)
			// means "x" is computed from board state, not the cast X — leave
			// those on the legacy path (handled elsewhere / stubbed) so this
			// fix doesn't mis-read them.
			if hasDerivedCountClause(args) {
				if perm != nil && perm.Flags != nil {
					return perm.Flags["multikick_count"]
				}
				return 0
			}
			if perm != nil && perm.Flags != nil {
				return perm.Flags["chosen_x"]
			}
			return 0
		case "var", "variable":
			// "for each time it was kicked" (Everflowing Chalice, Skitter of
			// Lizards, …) → multikicker count.
			if perm != nil && perm.Flags != nil {
				return perm.Flags["multikick_count"]
			}
			return 0
		}
	}
	if n, ok := asInt(args[0]); ok && n > 0 {
		return n
	}
	return 1
}

// etbDerivedCountersFlag records the count an "enters with X counters,
// where X is …" static applied, for the legality re-check.
const etbDerivedCountersFlag = "etb_derived_counters"

// derivedETBCounterCount evaluates a where_x: / for_each: / equal_to:
// clause of an etb_with_counters arg list against the board as perm
// enters. ok=false when there is no clause or the phrase isn't one
// evalCountPhrase understands.
func derivedETBCounterCount(gs *GameState, perm *Permanent, args []interface{}) (int, bool) {
	if gs == nil || perm == nil || perm.Card == nil {
		return 0, false
	}
	// A per_card OnETB handler that places these counters itself
	// (Prime Speaker Zegana) keeps doing so; counting here too would
	// double them.
	if HasETBHandlerHook != nil && HasETBHandlerHook(perm.Card.DisplayName()) {
		return 0, false
	}
	// A counter kind the parser ran into the count phrase ("+1/+1
	// counter on it plus an additional +1/+1") isn't a kind.
	if len(args) > 1 {
		if k, ok := args[1].(string); ok && strings.Contains(strings.TrimSpace(k), " ") {
			return 0, false
		}
	}
	for _, a := range args {
		s, ok := a.(string)
		if !ok {
			continue
		}
		low := strings.ToLower(strings.TrimSpace(s))
		for _, prefix := range []string{"where_x:", "for_each:", "equal_to:"} {
			if phrase, found := strings.CutPrefix(low, prefix); found {
				n, ok := evalCountPhrase(gs, perm, phrase)
				if ok && prefix == "for_each:" {
					n *= etbForEachMultiplier(perm, phrase)
				}
				return n, ok
			}
		}
	}
	return 0, false
}

var etbForEachMultiplierRE = regexp.MustCompile(
	`enters with (a|an|one|two|three|four|five|\d+) [^.]*?counters? on it for each ([^.]+)`)

// etbForEachMultiplier reads the per-each count of "enters with N <kind>
// counters on it for each <phrase>" off the card's printed static. The
// exporter stamps the count as "var" and keeps only the for_each phrase,
// so Hamlet Vanguard ("two +1/+1 counters ... for each other nontoken
// Human you control") got one counter per Human (tape r7 g606). 1 when no
// matching sentence is found.
func etbForEachMultiplier(perm *Permanent, phrase string) int {
	if perm == nil || perm.Card == nil || perm.Card.AST == nil {
		return 1
	}
	for _, ab := range perm.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "etb_with_counters" {
			continue
		}
		m := etbForEachMultiplierRE.FindStringSubmatch(strings.ToLower(st.Raw))
		if m == nil || strings.TrimSpace(m[2]) != phrase {
			continue
		}
		switch m[1] {
		case "a", "an", "one":
			return 1
		case "two":
			return 2
		case "three":
			return 3
		case "four":
			return 4
		case "five":
			return 5
		}
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
			return n
		}
	}
	return 1
}
