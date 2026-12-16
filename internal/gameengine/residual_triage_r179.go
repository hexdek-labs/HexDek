package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// r179 — residual triage, (a)-class arms.
//
// This file handles the subset of the raw-text residual corpus that is real
// oracle wording for an effect family the engine ALREADY has canonical
// primitives for, and that needs no target resolution: the controller-side
// library-manipulation cluster (scry / surveil / investigate / connive).
// That cluster is F06 in TAXONOMY.md — the largest (a) cluster in the 5,287
// node residue that is not a duplicate of a sibling lane's family.
//
// Contract, deliberately strict:
//
//   - Every arm delegates to the canonical primitive (Scry, Surveil,
//     ApplyInvestigateEffect, Connive). Nothing here re-implements a zone
//     move, a counter placement or a token mint.
//   - true is returned ONLY when observable game state actually changed.
//     A recognized-but-unexecutable body (empty library, unparseable count,
//     a conditional or trigger-shaped head) returns false so the node stays
//     visible on the untyped_effect / parsed_tail telemetry census. This
//     file must never grow a "log an event and return true" arm.
var (
	reTriageScry        = regexp.MustCompile(`^scry (\d+)$`)
	reTriageSurveil     = regexp.MustCompile(`^surveil (\d+)$`)
	reTriageInvestigate = regexp.MustCompile(`^(?:you )?investigates?$`)
	reTriageConnive     = regexp.MustCompile(`^(?:he|she|it|~|this creature) connives$`)

	// A head clause carrying any of these is a condition, a cost, a
	// replacement or an unstripped flavor-word ability prefix. Resolving the
	// tail effect unconditionally would fire it in states where the printed
	// card would not, so those bodies are refused outright.
	reTriageUnsafeHead = regexp.MustCompile(`(^|[ (])(if|unless|whenever|when|may|instead|rather|only|as|while|for|each)([ ,)]|$)|\s-\s`)
)

// resolveTriageResidual executes the r179 (a)-class residual arms.
// Returns true only if game state was mutated.
func resolveTriageResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || src == nil || src.Card == nil {
		return false
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}

	clause, ok := triageEffectClause(raw)
	if !ok {
		return false
	}

	switch {
	case reTriageScry.MatchString(clause):
		n, err := strconv.Atoi(reTriageScry.FindStringSubmatch(clause)[1])
		if err != nil || n <= 0 || len(gs.Seats[seat].Library) == 0 {
			return false
		}
		before := triageFingerprint(gs, seat, src)
		Scry(gs, seat, n)
		return triageFingerprint(gs, seat, src) != before

	case reTriageSurveil.MatchString(clause):
		n, err := strconv.Atoi(reTriageSurveil.FindStringSubmatch(clause)[1])
		if err != nil || n <= 0 || len(gs.Seats[seat].Library) == 0 {
			return false
		}
		before := triageFingerprint(gs, seat, src)
		Surveil(gs, seat, n)
		return triageFingerprint(gs, seat, src) != before

	case reTriageInvestigate.MatchString(clause):
		// ApplyInvestigateEffect reports the number of Clues actually minted.
		return ApplyInvestigateEffect(gs, seat, 1) > 0

	case reTriageConnive.MatchString(clause):
		// Connive is only safe for a self-referential subject: the +1/+1
		// counter lands on the conniving permanent, and src is the only
		// permanent this handler can identify without a target resolver.
		if len(gs.Seats[seat].Library) == 0 && len(gs.Seats[seat].Hand) == 0 {
			return false
		}
		before := triageFingerprint(gs, seat, src)
		Connive(gs, src, 1)
		return triageFingerprint(gs, seat, src) != before
	}

	return false
}

// triageEffectClause normalizes a residual body and, when the body is a
// trailing effect clause hung off a severed head, returns that clause.
//
// The whole body is preferred. Only if the whole body is not itself an
// effect is the final comma-separated segment considered, and only when the
// head carries no conditional / trigger-gate / flavor-prefix marker.
func triageEffectClause(raw string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.TrimRight(s, ". ")
	if s == "" {
		return "", false
	}
	if triageIsEffectClause(s) {
		return s, true
	}
	i := strings.LastIndex(s, ",")
	if i < 0 {
		return "", false
	}
	head, tail := strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+1:])
	if head == "" || !triageIsEffectClause(tail) {
		return "", false
	}
	if reTriageUnsafeHead.MatchString(head) {
		return "", false
	}
	return tail, true
}

func triageIsEffectClause(s string) bool {
	return reTriageScry.MatchString(s) ||
		reTriageSurveil.MatchString(s) ||
		reTriageInvestigate.MatchString(s) ||
		reTriageConnive.MatchString(s)
}

// triageStateFP is a cheap observable-state digest for one seat plus the
// source permanent: enough to tell whether a library-manipulation primitive
// actually did something.
type triageStateFP struct {
	lib, hand, gy, bf int
	libOrder          uint64
	counters          int
}

func triageFingerprint(gs *GameState, seat int, src *Permanent) triageStateFP {
	fp := triageStateFP{}
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return fp
	}
	s := gs.Seats[seat]
	fp.lib = len(s.Library)
	fp.hand = len(s.Hand)
	fp.gy = len(s.Graveyard)
	fp.bf = len(s.Battlefield)
	// Order-sensitive digest: a scry that only reorders the library must
	// still register as a mutation, and a keep-everything-on-top decision
	// must still register as no mutation.
	fp.libOrder = 14695981039346656037
	for _, c := range s.Library {
		n := ""
		if c != nil {
			n = c.Name
		}
		for i := 0; i < len(n); i++ {
			fp.libOrder ^= uint64(n[i])
			fp.libOrder *= 1099511628211
		}
		fp.libOrder ^= 0xff
		fp.libOrder *= 1099511628211
	}
	if src != nil {
		for _, n := range src.Counters {
			fp.counters += n
		}
	}
	return fp
}
