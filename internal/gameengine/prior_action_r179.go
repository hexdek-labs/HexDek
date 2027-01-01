package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// r179 — the did_prior_action success channel.
//
// did_prior_action is the condition kind the parser emits for "if you
// do", "if you did", "if that creature died this way": a gate on
// whether the PRECEDING effect in the same Sequence actually happened.
// In the 2026-10-16 corpus all 191 did_prior_action nodes are direct
// Sequence children at index >= 1, so the gate always has exactly one
// textual predecessor — Sequence.Items[i-1].
//
// Before this file the gate had no channel at all: every one of the
// 34,609 live evaluations fell to evalCondition's fail-closed default.
//
// WHAT IS *NOT* USED AS THE SIGNAL, AND WHY
//
// gs.EventsLogged (state.go) is a monotonic counter bumped by LogEvent
// regardless of EventPolicy, which makes it look like the ideal
// retention-independent success signal. It is NOT one. A draw from an
// EMPTY library still bumps it: resolveDraw logs its "draw" event
// unconditionally, with Amount=0. Probed and confirmed in
// TestR179Probe_EmptyLibraryStillLogsEvent — "an event was logged"
// means "a resolver ran", not "an action succeeded". A gate built on
// the counter answers TRUE for actions that did nothing. The event
// PAYLOAD (Amount) does carry the truth; the COUNT does not.
//
// THE CHANNEL
//
// Each wired resolver reports an explicit outcome into gs.Flags, as
// its LAST statement ("report last" discipline, see below).
// resolveSequence clears the producer slot before each item and
// captures it afterwards into the slot the gate reads, so the gate at
// index i sees exactly what item i-1 reported.
//
// THREE states, not two. An unwired or unreportable predecessor
// reports NOTHING, the slot stays Unknown, and the gate falls through
// to the fail-closed default AND the condition_unrecognized census.
// Collapsing Unknown into either answer would turn a visible gap into
// a silent bug; the gap is deliberately kept visible.
//
// REPORT-LAST DISCIPLINE
//
// A resolver's mutation can fire triggers that resolve inline and
// themselves run wired resolvers, clobbering the producer slot. Every
// report is therefore placed as the final statement of the resolver,
// after all nested resolution has unwound, so the item's own verdict
// is the last write and wins. Nested Sequences are additionally
// isolated: resolveSequence restores the producer slot it was handed
// on exit, so a Sequence-valued predecessor reports Unknown upward
// rather than leaking its last child's verdict.

// PriorActionOutcome is the three-state verdict a wired effect reports
// about itself to the next effect in its Sequence.
type PriorActionOutcome int

const (
	// PriorActionUnknown — nothing reported. The predecessor is not
	// wired, or is a shape whose success the engine cannot determine.
	// The gate FAILS CLOSED and still hits the census.
	PriorActionUnknown PriorActionOutcome = 0
	// PriorActionSucceeded — the predecessor actually did its thing.
	PriorActionSucceeded PriorActionOutcome = 1
	// PriorActionFailed — the predecessor ran and accomplished nothing
	// (empty library, no legal target, indestructible, empty hand...).
	PriorActionFailed PriorActionOutcome = 2
)

const (
	// flagEffectOutcome is the PRODUCER slot. Wired resolvers write it;
	// resolveSequence clears it before each item.
	flagEffectOutcome = "_effect_outcome"
	// flagPriorActionOutcome is the CONSUMER slot. resolveSequence
	// copies the producer slot here after each item; evalCondition's
	// did_prior_action arm reads it.
	flagPriorActionOutcome = "_prior_action_outcome"
)

// reportEffectOutcome records a wired effect's self-verdict. Call it as
// the LAST statement of the resolver (see "report last" above).
func reportEffectOutcome(gs *GameState, succeeded bool) {
	if gs == nil {
		return
	}
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	if succeeded {
		gs.Flags[flagEffectOutcome] = int(PriorActionSucceeded)
	} else {
		gs.Flags[flagEffectOutcome] = int(PriorActionFailed)
	}
}

// priorActionOutcome reads the consumer slot — the verdict of the
// effect that immediately preceded the currently-resolving Sequence
// item. Returns PriorActionUnknown when nothing reported.
func priorActionOutcome(gs *GameState) PriorActionOutcome {
	if gs == nil || gs.Flags == nil {
		return PriorActionUnknown
	}
	switch PriorActionOutcome(gs.Flags[flagPriorActionOutcome]) {
	case PriorActionSucceeded:
		return PriorActionSucceeded
	case PriorActionFailed:
		return PriorActionFailed
	}
	return PriorActionUnknown
}

// priorActionReportingKind reports whether a Sequence item belongs to the
// NAMED SET of effect kinds whose self-verdict the did_prior_action gate
// is allowed to consume.
//
// This allowlist is the difference between a channel and a guess. Without
// it, a Modification:untyped_effect predecessor — 63 of the 191 corpus
// nodes, whose arm dispatches arbitrary raw text through
// resolveResidualByText — could incidentally run one of the wired
// resolvers below and have THAT resolver's verdict reported as the
// predecessor's own. The census (PRIOR_ACTION_CENSUS.md) shows those 63
// are overwhelmingly optional-cost clauses ("…you may pay {4}") whose
// gate has no referent at all, so such a report would be a confident
// wrong TRUE on the largest group in the corpus.
//
// Opt-in, therefore: a kind not named here reports PriorActionUnknown,
// the gate fails closed, and the node stays on the census where it can
// be counted and burned down.
//
// The set is exactly the predecessors the census proves are both
// engine-native and determinable (34 nodes), plus Draw and Destroy —
// which no corpus node currently uses as a predecessor, but which are
// the canonical empty-library / indestructible calibration cases and
// cost nothing to include honestly.
func priorActionReportingKind(item gameast.Effect) bool {
	switch e := item.(type) {
	case *gameast.Sacrifice, *gameast.Exile, *gameast.CounterMod,
		*gameast.Discard, *gameast.TapEffect, *gameast.Reanimate,
		*gameast.Bounce, *gameast.Draw, *gameast.Destroy:
		return true
	case *gameast.Conditional:
		// "If <gate>, <action>. If you do, ..." — a gated reporting
		// action with no else branch: a false gate reports Failed
		// (resolveConditional), a true one reports through the body.
		return e != nil && e.ElseBody == nil && e.Body != nil && priorActionReportingKind(e.Body)
	case *gameast.Optional_:
		// "You may <action>. If you do, ..." — the Optional_ reports what
		// its body reports (optional_outcome.go). A fixed "pay N life"
		// body is decided and reported by resolveOptional itself.
		if e == nil || e.Body == nil {
			return false
		}
		if ll, ok := e.Body.(*gameast.LoseLife); ok {
			_, fixed := optionalLifePayment(ll)
			return fixed
		}
		return priorActionReportingKind(e.Body)
	case *gameast.ModificationEffect:
		// "you may pay {N}" (pay_mana_typed) reports paid / not paid as
		// its last statement (reflexive_follow.go).
		if e.ModKind == "pay_mana_typed" {
			return true
		}
		// Two Modification kinds whose entire arm is a delegation to a
		// wired resolver, so they inherit the channel exactly:
		//   exile_effect  -> ResolveEffect(&gameast.Exile{})
		//   return_effect -> ResolveEffect(&gameast.Bounce{})
		// Both are 1 corpus node each. Every other Modification kind is
		// excluded — see the census for why each one is unreportable.
		if thatPlayerMayPayReports(e) {
			// "that player may pay {N}" (unless_pay_residual.go).
			return true
		}
		if untypedOptionalCostReports(e) {
			// "<trigger remnant>, you may pay <cost>" (untyped_optional_cost.go).
			return true
		}
		// Clash reports whether you won ("If you win, ...":
		// clash_if_you_win.go).
		return e.ModKind == "exile_effect" || e.ModKind == "return_effect" || e.ModKind == "clash"
	}
	return false
}

// isDidPriorActionGate reports whether a Sequence item is an "if you do"
// gate (a Conditional on did_prior_action).
func isDidPriorActionGate(item gameast.Effect) bool {
	c, ok := item.(*gameast.Conditional)
	return ok && c != nil && c.Condition != nil && c.Condition.Kind == "did_prior_action"
}
