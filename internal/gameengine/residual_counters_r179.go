package gameengine

// residual_counters_r179.go — the COUNTERS family of resolveResidualByText.
//
// Four raw-text Modification kinds (parsed_effect_residual, parsed_tail,
// untyped_effect, if_intervening_tail) route their body text into
// resolveResidualByText. Of the ~10.4k nodes that arrive there, ~9.9k match
// nothing at all: the card parses, reaches the engine, and does nothing. This
// file closes the counters slice of that gap — put / remove / move / double
// +1/+1, -1/-1, loyalty, charge, keyword and named counters, plus proliferate
// and the player-counter (poison / rad / experience) "you get N" shapes.
//
// TWO INVARIANTS GOVERN EVERY ARM HERE.
//
//  1. Return true ONLY when game state actually changed. A log-and-return-true
//     is the precise bug this work exists to remove: it takes the wording off
//     the telemetry census while leaving the card inert. Every arm below
//     returns the result of a mutation check, never a bare true.
//
//  2. Every PLACEMENT routes through PutCountersTriggered (counter_place.go) —
//     the §616 would_put_counter doubler chain (Doubling Season, Hardened
//     Scales, Branching Evolution, Vorinclex) plus AddCounter plus the
//     counter_placed trigger. A raw perm.AddCounter for a put is a defect; the
//     2026-06-15 audit found twelve of them. REMOVAL and MOVEMENT are not
//     placements: a doubler must not amplify a removal, and the graft transfer
//     precedent in this repo deliberately leaves a move raw. Removal therefore
//     uses AddCounter with a negative delta (matching resolve.go's CounterMod
//     "remove" arm), and a move is modelled as removal-from-source followed by
//     a PLACEMENT on the destination — the put half of a move IS a put, so it
//     goes through the canonical chain.
//
// WHAT THIS FILE REFUSES, AND WHY (each refusal keeps the wording visible on
// the residual census rather than faking success):
//
//   - Anything containing "instead". That word marks a §614 replacement
//     effect. This path resolves a body as a ONE-SHOT at ability-resolution
//     time, with the original event already applied unreplaced — so executing
//     "put two +1/+1 counters on it instead" would ADD two on top of the one
//     already placed. A double-count is a worse defect than inertness.
//
//   - Antecedent pronouns: "it", "that creature", "that permanent", "those
//     creatures", "that player", "they", "its controller". Their referent was
//     fixed by the clause the parser discarded, and the engine carries no
//     trigger-antecedent state reachable from here (there is no resolve-time
//     trigger context in this package). Guessing the source would place a
//     counter on a permanent chosen by engine convenience rather than by the
//     card — and for a stun or -1/-1 counter that guess is actively harmful.
//
//   - Amounts that reference the discarded clause: "that many", "twice that
//     many", "that many plus one", "a number of ... equal to ...".
//
//   - Compound bodies (". then ...", "and you gain 4 life", "and it deals that
//     much damage ..."). These are refused structurally rather than by a
//     blocklist: every pattern here is anchored ^...$ and the subject must
//     match a closed whitelist, so a trailing clause makes the whole body fail
//     to match.
//
// "X" amounts resolve through the engine's existing two-step: the "where X is"
// clause on the source's own ability Raw (evalWhereXClause), then gs.Flags["x"]
// for a cast-{X} spell. When neither yields a positive value the arm refuses
// rather than silently flooring to 1.

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine/counters"
)

// ---------------------------------------------------------------------------
// Entry point
// ---------------------------------------------------------------------------

// resolveCountersResidual matches the counter-manipulation family of residual
// body texts and executes them. Returns true if and only if game state was
// mutated.
func resolveCountersResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil {
		return false
	}
	body := normalizeCounterResidual(raw)
	if body == "" {
		return false
	}
	// Cheap gate: nothing here can match without one of these two words.
	if !strings.Contains(body, "counter") && !strings.Contains(body, "proliferate") {
		return false
	}
	// §614 replacement wording — see the file header. Refused before any arm
	// so an "instead" body can never reach a mutation.
	if strings.Contains(body, "instead") {
		return false
	}
	// Amounts that reference the discarded antecedent clause.
	if reCtrResidualBackref.MatchString(body) {
		return false
	}

	if resolveCtrProliferateResidual(gs, src, body) {
		return true
	}
	if resolveCtrPutResidual(gs, src, body) {
		return true
	}
	if resolveCtrDoubleResidual(gs, src, body) {
		return true
	}
	if resolveCtrRemoveResidual(gs, src, body) {
		return true
	}
	if resolveCtrMoveResidual(gs, src, body) {
		return true
	}
	if resolveCtrPlayerGetResidual(gs, src, body) {
		return true
	}
	return false
}

// normalizeCounterResidual lowercases, collapses internal whitespace and
// strips a single trailing sentence terminator plus stray quoting. It does NOT
// strip interior punctuation — a ". then" compound must stay visible so the
// anchored patterns reject it.
func normalizeCounterResidual(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.Trim(s, `"`)
	s = strings.TrimSpace(s)
	s = strings.TrimRight(s, ".")
	s = strings.Join(strings.Fields(s), " ")
	return s
}

var (
	// reCtrResidualBackref — amounts whose value lived in the clause the
	// parser discarded.
	reCtrResidualBackref = regexp.MustCompile(`that many|twice |plus one|equal to|that much`)

	// Put: "put <spec> on <subject>".
	reCtrPut = regexp.MustCompile(`^(?:you may )?put (.+?) on (.+)$`)

	// Put-your-choice: "put your choice of <a counter, b counter, or c
	// counter> on <subject>".
	reCtrPutChoice = regexp.MustCompile(`^(?:you may )?put your choice of (.+?) on (.+)$`)

	// Double: "double the number of <kind> counters on <subject>".
	reCtrDouble = regexp.MustCompile(`^double the number of (.+?) counters on (.+)$`)

	// Remove: "remove <spec> from <subject>".
	reCtrRemove = regexp.MustCompile(`^(?:you may )?remove (.+?) from (.+)$`)

	// Move: "move <spec> from <subject a> onto <subject b>".
	reCtrMove = regexp.MustCompile(`^(?:you may )?move (.+?) from (.+?) onto (.+)$`)

	// Player counters: "<who> get(s) <n> <kind> counter(s)".
	reCtrPlayerGet = regexp.MustCompile(`^(you|each player|each opponent|target player|target opponent) gets? (.+?) (poison|rad|experience) counters?$`)

	// Proliferate variants.
	reCtrProliferateTimes = regexp.MustCompile(`^proliferate (\w+) times$`)

	// One counter-list item: "<count> <kind> counter(s)".
	reCtrSpecItem = regexp.MustCompile(`^(?:up to )?([a-z0-9+/'-]+(?: [a-z0-9+/'-]+)*) counters?$`)
)

// ---------------------------------------------------------------------------
// Proliferate (CR keyword action; delegates to the canonical Proliferate +
// BuildGreedyProliferateTargets pair in proliferate.go)
// ---------------------------------------------------------------------------

func resolveCtrProliferateResidual(gs *GameState, src *Permanent, body string) bool {
	times := 0
	switch {
	case body == "proliferate":
		times = 1
	case body == "proliferate twice", body == "proliferate, then proliferate again":
		times = 2
	default:
		if m := reCtrProliferateTimes.FindStringSubmatch(body); m != nil {
			if n, ok := parseSmallCountWord(m[1]); ok {
				times = n
			}
		}
	}
	if times <= 0 {
		return false
	}
	seat := controllerSeat(src)
	placed := 0
	for i := 0; i < times; i++ {
		// Targets are rebuilt per iteration: a second proliferate sees the
		// counters the first one added (and any permanent that newly acquired
		// a counter kind).
		n, err := Proliferate(gs, seat, BuildGreedyProliferateTargets(gs, seat))
		if err != nil {
			break
		}
		placed += n
	}
	// Zero choices on an empty board is a legal no-op — and a no-op is not a
	// mutation, so it must stay false.
	return placed > 0
}

// ---------------------------------------------------------------------------
// Put
// ---------------------------------------------------------------------------

func resolveCtrPutResidual(gs *GameState, src *Permanent, body string) bool {
	if m := reCtrPutChoice.FindStringSubmatch(body); m != nil {
		return resolveCtrPutChoiceArm(gs, src, m[1], m[2])
	}
	m := reCtrPut.FindStringSubmatch(body)
	if m == nil {
		return false
	}
	spec, subject := m[1], m[2]
	items, ok := parseCounterSpecList(gs, src, spec)
	if !ok || len(items) == 0 {
		return false
	}
	perms := counterSubjectPerms(gs, src, subject, counterSpecIntent(items))
	if len(perms) == 0 {
		return false
	}
	placed := 0
	for _, p := range perms {
		for _, it := range items {
			placed += PutCountersTriggered(gs, p, it.kind, it.count, src)
		}
	}
	return placed > 0
}

// resolveCtrPutChoiceArm handles "put your choice of a reach counter, a
// vigilance counter, or a trample counter on <subject>" and the compressed
// "put your choice of a +1/+1, first strike, vigilance, or menace counter on
// <subject>" form. The choice is the controller's (§601.2); greedy takes the
// first printed option, matching the engine-wide greedy-choice convention.
func resolveCtrPutChoiceArm(gs *GameState, src *Permanent, opts, subject string) bool {
	kind := firstCounterChoice(opts)
	if kind == "" {
		return false
	}
	perms := counterSubjectPerms(gs, src, subject, counterKindIntent(kind))
	if len(perms) == 0 {
		return false
	}
	placed := 0
	for _, p := range perms {
		placed += PutCountersTriggered(gs, p, kind, 1, src)
	}
	return placed > 0
}

// firstCounterChoice splits an "a X counter, a Y counter, or a Z counter" (or
// "X, Y, or Z counter") option list and returns the canonical name of the
// first option.
func firstCounterChoice(opts string) string {
	opts = strings.ReplaceAll(opts, ", or ", ", ")
	opts = strings.ReplaceAll(opts, " or ", ", ")
	for _, part := range strings.Split(opts, ",") {
		p := strings.TrimSpace(part)
		p = strings.TrimSuffix(p, " counters")
		p = strings.TrimSuffix(p, " counter")
		p = strings.TrimSpace(p)
		p = strings.TrimPrefix(p, "an ")
		p = strings.TrimPrefix(p, "a ")
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if !isPlausibleCounterKind(p) {
			continue
		}
		return counters.CanonicalName(p)
	}
	return ""
}

// ---------------------------------------------------------------------------
// Double
// ---------------------------------------------------------------------------

// resolveCtrDoubleResidual handles "double the number of <kind> counters on
// <subject>". Doubling is a PLACEMENT of as many counters as are already
// there, so it routes through PutCountersTriggered — a Doubling Season sees
// the new counters, which the raw-AddCounter "double" arm in resolve.go's
// CounterMod does not. (That arm is pre-existing and out of scope here; see
// NOTES.md.)
func resolveCtrDoubleResidual(gs *GameState, src *Permanent, body string) bool {
	m := reCtrDouble.FindStringSubmatch(body)
	if m == nil {
		return false
	}
	kindRaw := strings.TrimSpace(m[1])
	if !isPlausibleCounterKind(kindRaw) {
		return false
	}
	kind := counters.CanonicalName(kindRaw)
	perms := counterSubjectPerms(gs, src, m[2], counterIntentBeneficial)
	if len(perms) == 0 {
		return false
	}
	placed := 0
	for _, p := range perms {
		if p == nil || p.Counters == nil {
			continue
		}
		if have := p.Counters[kind]; have > 0 {
			placed += PutCountersTriggered(gs, p, kind, have, src)
		}
	}
	return placed > 0
}

// ---------------------------------------------------------------------------
// Remove
// ---------------------------------------------------------------------------

// resolveCtrRemoveResidual handles the removal family:
//
//	remove all counters from <subject>
//	remove all <kind> counters from <subject>
//	remove <n|a|up to n|any number of> counters from <subject>
//	remove <n|a|up to n|any number of> <kind> counters from <subject>
//
// Removal is NOT a placement: no doubler chain, no counter_placed trigger.
// This mirrors resolve.go's CounterMod "remove" arm (AddCounter with a
// negative delta, then a characteristics-cache invalidation).
//
// "up to N" and "any number of" are resolved greedily to the maximum — the
// engine-wide greedy convention (BuildGreedyProliferateTargets takes every
// eligible choice). Removing zero is also legal but is not a mutation, so a
// greedy-zero would have to return false anyway.
func resolveCtrRemoveResidual(gs *GameState, src *Permanent, body string) bool {
	m := reCtrRemove.FindStringSubmatch(body)
	if m == nil {
		return false
	}
	spec, subject := strings.TrimSpace(m[1]), m[2]

	kind, count, all, ok := parseCounterRemovalSpec(gs, src, spec)
	if !ok {
		return false
	}
	// Removal from an opponent's permanent is the harmful reading only when
	// the removal is unrestricted; "you control" subjects pin the side
	// themselves. Target picking for an unqualified "target permanent" uses
	// the harmful intent so we strip an opponent's counters rather than our
	// own.
	perms := counterSubjectPerms(gs, src, subject, counterIntentHarmful)
	perms = preferCounterBearing(gs, src, subject, kind, perms)
	if len(perms) == 0 {
		return false
	}
	removed := 0
	for _, p := range perms {
		if p == nil || len(p.Counters) == 0 {
			continue
		}
		removed += removeCountersFrom(gs, src, p, kind, count, all)
	}
	if removed > 0 {
		gs.InvalidateCharacteristicsCache()
	}
	return removed > 0
}

// removeCountersFrom strips counters from one permanent. kind=="" means "any
// kind" — the greedy policy drains the kinds in a deterministic order (the
// registry's canonical ordering is not stable across runs because Counters is
// a Go map, so the kinds are sorted) until the budget is spent. all=true
// ignores count and clears everything (of the named kind, or every kind).
func removeCountersFrom(gs *GameState, src *Permanent, p *Permanent, kind string, count int, all bool) int {
	removed := 0
	logRemoval := func(k string, n int) {
		gs.LogEvent(Event{
			Kind:   "counter_mod",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Amount: n,
			Details: map[string]interface{}{
				"target_card":  p.Card.DisplayName(),
				"op":           "remove",
				"counter_kind": k,
				"basis":        "residual_counters_r179",
			},
		})
	}
	if kind != "" {
		have := p.Counters[kind]
		if have <= 0 {
			return 0
		}
		n := have
		if !all && count < n {
			n = count
		}
		if n <= 0 {
			return 0
		}
		p.AddCounter(kind, -n)
		logRemoval(kind, n)
		return n
	}
	// Unqualified "counters" — any kind. Deterministic order: +1/+1 first
	// (the kind a removal effect is nearly always aimed at), then the rest
	// sorted by name so repeated runs agree.
	for _, k := range orderedCounterKinds(p) {
		if !all && removed >= count {
			break
		}
		have := p.Counters[k]
		if have <= 0 {
			continue
		}
		n := have
		if !all {
			if budget := count - removed; budget < n {
				n = budget
			}
		}
		if n <= 0 {
			continue
		}
		p.AddCounter(k, -n)
		logRemoval(k, n)
		removed += n
	}
	return removed
}

// orderedCounterKinds returns the kinds present on p in a deterministic order:
// "+1/+1" first when present, then the remainder sorted lexically. Go map
// iteration is randomized per run, so an unordered drain would make a partial
// removal nondeterministic.
func orderedCounterKinds(p *Permanent) []string {
	if p == nil || len(p.Counters) == 0 {
		return nil
	}
	var rest []string
	for k, v := range p.Counters {
		if v <= 0 || k == "+1/+1" {
			continue
		}
		rest = append(rest, k)
	}
	// Insertion sort — these slices are tiny (a permanent carries a handful
	// of kinds at most) and this avoids a sort import for one call site.
	for i := 1; i < len(rest); i++ {
		for j := i; j > 0 && rest[j] < rest[j-1]; j-- {
			rest[j], rest[j-1] = rest[j-1], rest[j]
		}
	}
	out := make([]string, 0, len(rest)+1)
	if p.Counters["+1/+1"] > 0 {
		out = append(out, "+1/+1")
	}
	return append(out, rest...)
}

// parseCounterRemovalSpec destructures the amount+kind half of a removal.
// Returns (kind, count, all, ok). kind=="" means "counters of any kind".
func parseCounterRemovalSpec(gs *GameState, src *Permanent, spec string) (string, int, bool, bool) {
	spec = strings.TrimSpace(spec)
	if !strings.HasSuffix(spec, "counter") && !strings.HasSuffix(spec, "counters") {
		return "", 0, false, false
	}
	trimmed := strings.TrimSuffix(spec, "counters")
	trimmed = strings.TrimSuffix(trimmed, "counter")
	trimmed = strings.TrimSpace(trimmed)

	// "all", "any number of" and "one or more" are all the greedy-maximum
	// quantifier. "one or more" MUST be stripped as a unit: left to the
	// amount+kind split below it parses as count=1 with kind "or more",
	// which would mint a nonexistent counter kind.
	all := false
	for _, q := range []string{"any number of", "one or more of the", "one or more", "all"} {
		if trimmed == q || strings.HasPrefix(trimmed, q+" ") {
			all = true
			trimmed = strings.TrimSpace(strings.TrimPrefix(trimmed, q))
			break
		}
	}
	trimmed = strings.TrimSpace(strings.TrimPrefix(trimmed, "up to"))

	count := 0
	if !all {
		fields := strings.Fields(trimmed)
		if len(fields) == 0 {
			return "", 0, false, false
		}
		n, ok := resolveCounterCountWord(gs, src, fields[0])
		if !ok {
			return "", 0, false, false
		}
		count = n
		trimmed = strings.TrimSpace(strings.Join(fields[1:], " "))
	}
	if trimmed == "" {
		// "remove all counters" / "remove three counters" — any kind.
		return "", count, all, true
	}
	if !isPlausibleCounterKind(trimmed) {
		return "", 0, false, false
	}
	return counters.CanonicalName(trimmed), count, all, true
}


// preferCounterBearing fixes a policy gap specific to removal and movement:
// the engine's single-target pick scores by power / toughness and knows
// nothing about counters, so "remove any number of counters from target
// creature you control" happily picks a creature with no counters on it and
// the effect does nothing. A removal that has a legal counter-bearing choice
// must take one — picking an empty permanent is a legal but strictly dominated
// choice, and here it is indistinguishable from the inertness this file
// exists to remove.
//
// Only applied when the pick it was handed carries nothing to remove, so a
// pick that already works (including every fan-out subject) is left alone.
func preferCounterBearing(gs *GameState, src *Permanent, subject, kind string, picked []*Permanent) []*Permanent {
	for _, p := range picked {
		if countersRemovableFrom(p, kind) > 0 {
			return picked
		}
	}
	f, exclSrc, ok := counterSubjectFilter(strings.TrimSpace(strings.Trim(strings.TrimSpace(subject), ".")))
	if !ok {
		// A self-subject: there is no alternative candidate to prefer.
		return picked
	}
	var best *Permanent
	bestScore := 0
	for _, t := range legalSinglePermanentTargets(gs, f, controllerSeat(src), src) {
		p := t.Permanent
		if p == nil || (exclSrc && p == src) {
			continue
		}
		have := countersRemovableFrom(p, kind)
		if have <= 0 {
			continue
		}
		// Deterministic: most counters wins, oldest timestamp breaks the tie
		// (Go map / slice order must not decide which permanent is stripped).
		if have > bestScore || (have == bestScore && best != nil && p.Timestamp < best.Timestamp) {
			best, bestScore = p, have
		}
	}
	if best == nil {
		return picked
	}
	return []*Permanent{best}
}

// countersRemovableFrom counts what a removal of `kind` ("" = any kind) could
// actually take off p.
func countersRemovableFrom(p *Permanent, kind string) int {
	if p == nil || len(p.Counters) == 0 {
		return 0
	}
	if kind != "" {
		return p.Counters[kind]
	}
	total := 0
	for _, v := range p.Counters {
		if v > 0 {
			total += v
		}
	}
	return total
}

// ---------------------------------------------------------------------------
// Move
// ---------------------------------------------------------------------------

// resolveCtrMoveResidual handles "move <spec> from <subject a> onto <subject
// b>". A move is modelled as a removal from the source permanent plus a
// PLACEMENT on the destination. Only the put half goes through the doubler
// chain: the counters are genuinely being put onto the destination, so a
// Doubling Season controlled by that permanent's controller applies, while the
// removal side must not be amplified.
//
// Both endpoints must resolve, and they must be distinct permanents, or the
// arm refuses.
func resolveCtrMoveResidual(gs *GameState, src *Permanent, body string) bool {
	m := reCtrMove.FindStringSubmatch(body)
	if m == nil {
		return false
	}
	spec, fromSubj, toSubj := strings.TrimSpace(m[1]), m[2], m[3]
	kind, count, all, ok := parseCounterRemovalSpec(gs, src, spec)
	if !ok {
		return false
	}
	// "one or more counters" — greedy takes everything, same policy as "any
	// number of".
	if strings.HasPrefix(spec, "one or more") {
		all = true
	}
	fromPerms := counterSubjectPerms(gs, src, fromSubj, counterIntentHarmful)
	fromPerms = preferCounterBearing(gs, src, fromSubj, kind, fromPerms)
	toPerms := counterSubjectPerms(gs, src, toSubj, counterIntentBeneficial)
	if len(fromPerms) == 0 || len(toPerms) != 1 || toPerms[0] == nil {
		return false
	}
	dst := toPerms[0]
	moved := 0
	for _, srcPerm := range fromPerms {
		if srcPerm == nil || srcPerm == dst || len(srcPerm.Counters) == 0 {
			continue
		}
		budget := count
		for _, k := range movableKinds(srcPerm, kind) {
			if !all && budget <= 0 {
				break
			}
			have := srcPerm.Counters[k]
			if have <= 0 {
				continue
			}
			n := have
			if !all && budget < n {
				n = budget
			}
			if n <= 0 {
				continue
			}
			srcPerm.AddCounter(k, -n)
			placed := PutCountersTriggered(gs, dst, k, n, src)
			if placed <= 0 {
				// The destination's replacement chain cancelled the put. The
				// counters still left the origin: a counter move is one
				// event, so a cancelled put means they cease to exist
				// rather than returning. Count it as a mutation — the
				// origin lost them.
				//
				// r179 — this comment carried a CR number that turned out
				// to be the card-draw-replacement rule, nothing to do with
				// counters: real, and unrelated. Removed rather than
				// swapped, because the counter-move rule was never
				// verified against the rules text. The gates in
				// internal/crcite cannot tell a number being DISCUSSED
				// from one being CITED, so the digits are left out
				// deliberately — naming it here would re-create the
				// citation this is removing.
				moved += n
				if !all {
					budget -= n
				}
				continue
			}
			moved += placed
			if !all {
				budget -= n
			}
		}
	}
	if moved > 0 {
		gs.InvalidateCharacteristicsCache()
		gs.LogEvent(Event{
			Kind:   "counter_mod",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Amount: moved,
			Details: map[string]interface{}{
				"op":           "move",
				"counter_kind": kind,
				"target_card":  dst.Card.DisplayName(),
				"basis":        "residual_counters_r179",
			},
		})
	}
	return moved > 0
}

// movableKinds lists the kinds eligible to move off p. A named kind returns
// just that kind; "" (any kind) returns every present kind in the same
// deterministic order the removal arm uses.
func movableKinds(p *Permanent, kind string) []string {
	if kind != "" {
		return []string{kind}
	}
	return orderedCounterKinds(p)
}

// ---------------------------------------------------------------------------
// Player counters (poison / rad / experience)
// ---------------------------------------------------------------------------

// resolveCtrPlayerGetResidual handles "<who> get(s) <n> <poison|rad|experience>
// counter(s)".
//
// Experience routes through the canonical GainXP (xp.go), which keeps the
// typed Seat.XPCounters mirror in sync. Poison and rad have NO canonical
// helper: resolve.go's CounterMod and proliferate.go's mirror both write
// Seat.PoisonCounters / Seat.Flags["rad_counters"] inline, so this arm writes
// the same fields and emits the same counter_mod event shape, which is what
// every existing reader looks at. (A GivePlayerCounters chokepoint should
// exist — see NOTES.md.)
//
// "that player" / "they" / "its controller" / "defending player" are
// deliberately NOT accepted — see the antecedent-pronoun refusal in the file
// header.
func resolveCtrPlayerGetResidual(gs *GameState, src *Permanent, body string) bool {
	m := reCtrPlayerGet.FindStringSubmatch(body)
	if m == nil {
		return false
	}
	who, amount, kind := m[1], strings.TrimSpace(m[2]), m[3]
	amount = strings.TrimSpace(strings.TrimPrefix(amount, "an additional"))
	amount = strings.TrimSpace(strings.TrimPrefix(amount, "additional"))
	fields := strings.Fields(amount)
	if len(fields) != 1 {
		return false
	}
	n, ok := resolveCounterCountWord(gs, src, fields[0])
	if !ok || n <= 0 {
		return false
	}
	seats := counterPlayerSeats(gs, src, who)
	if len(seats) == 0 {
		return false
	}
	changed := false
	for _, seat := range seats {
		if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
			continue
		}
		s := gs.Seats[seat]
		switch kind {
		case "poison":
			s.PoisonCounters += n
		case "rad":
			if s.Flags == nil {
				s.Flags = map[string]int{}
			}
			s.Flags["rad_counters"] += n
		case "experience":
			// Experience is a Seat RESOURCE in this engine, not a §122
			// counter (no proliferate, no §122.1g doubling) — xp.go owns it
			// and keeps the typed Seat.XPCounters mirror in sync with
			// Flags["experience_counters"]. Writing the flag directly would
			// leave that mirror stale for every reader of it.
			GainXP(gs, seat, n)
		default:
			continue
		}
		changed = true
		gs.LogEvent(Event{
			Kind:   "counter_mod",
			Seat:   controllerSeat(src),
			Target: seat,
			Source: sourceName(src),
			Amount: n,
			Details: map[string]interface{}{
				"op":           "put",
				"counter_kind": kind,
				"on_player":    true,
				"basis":        "residual_counters_r179",
			},
		})
	}
	return changed
}

// counterPlayerSeats resolves the player subject of a "<who> gets N counters"
// body. "target player" / "target opponent" route through the canonical
// PickTarget so announcement-time targets (§601.2c) are honoured.
func counterPlayerSeats(gs *GameState, src *Permanent, who string) []int {
	seat := controllerSeat(src)
	switch who {
	case "you":
		if seat >= 0 {
			return []int{seat}
		}
		return nil
	case "each player":
		var out []int
		for i, s := range gs.Seats {
			if s == nil || s.Lost {
				continue
			}
			out = append(out, i)
		}
		return out
	case "each opponent":
		var out []int
		for _, i := range gs.Opponents(seat) {
			if i >= 0 && i < len(gs.Seats) && gs.Seats[i] != nil && !gs.Seats[i].Lost {
				out = append(out, i)
			}
		}
		return out
	case "target player":
		return counterSeatTargets(gs, src, gameast.Filter{Base: "player", Targeted: true})
	case "target opponent":
		return counterSeatTargets(gs, src, gameast.Filter{Base: "opponent", Targeted: true})
	}
	return nil
}

func counterSeatTargets(gs *GameState, src *Permanent, f gameast.Filter) []int {
	var out []int
	for _, t := range PickTargetHarmful(gs, src, f) {
		if t.Kind == TargetKindSeat {
			out = append(out, t.Seat)
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// Counter spec parsing ("two +1/+1 counters and a flying counter")
// ---------------------------------------------------------------------------

type counterSpecItem struct {
	kind  string
	count int
}

// parseCounterSpecList destructures the amount+kind half of a put. It accepts
// a single item or a conjunction of items ("two +1/+1 counters and a flying
// counter", "a flying counter, a deathtouch counter, and a lifelink counter").
// Every item must parse or the whole spec is refused — a partial parse would
// silently drop half the card's effect.
func parseCounterSpecList(gs *GameState, src *Permanent, spec string) ([]counterSpecItem, bool) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, false
	}
	// "a +1/+1 counter and a counter from among flying, first strike, ..." —
	// a modal sub-choice this arm does not model. Refuse the whole spec.
	if strings.Contains(spec, "from among") || strings.Contains(spec, "your choice") {
		return nil, false
	}
	// "<a> counter or <b> counter" is a controller's choice between kinds
	// (CR §601.2 choice made on resolution), not a conjunction. Greedy takes
	// the first printed alternative, matching the put-your-choice arm.
	if i := strings.Index(spec, " or "); i >= 0 {
		spec = strings.TrimSpace(spec[:i])
	}
	// Normalize the conjunction to a single separator before splitting.
	norm := strings.ReplaceAll(spec, ", and ", "|")
	norm = strings.ReplaceAll(norm, " and ", "|")
	norm = strings.ReplaceAll(norm, ", ", "|")
	var out []counterSpecItem
	for _, part := range strings.Split(norm, "|") {
		p := strings.TrimSpace(part)
		if p == "" {
			return nil, false
		}
		it, ok := parseCounterSpecItem(gs, src, p)
		if !ok {
			return nil, false
		}
		out = append(out, it)
	}
	return out, true
}

func parseCounterSpecItem(gs *GameState, src *Permanent, item string) (counterSpecItem, bool) {
	m := reCtrSpecItem.FindStringSubmatch(item)
	if m == nil {
		return counterSpecItem{}, false
	}
	fields := strings.Fields(m[1])
	if len(fields) < 2 {
		// A bare "counters" with no amount or kind, or an amount with no
		// kind ("three counters") — a put needs a kind.
		return counterSpecItem{}, false
	}
	n, ok := resolveCounterCountWord(gs, src, fields[0])
	if !ok || n <= 0 {
		return counterSpecItem{}, false
	}
	kind := strings.Join(fields[1:], " ")
	if !isPlausibleCounterKind(kind) {
		return counterSpecItem{}, false
	}
	return counterSpecItem{kind: counters.CanonicalName(kind), count: n}, true
}

// resolveCounterCountWord turns an amount word into a positive integer.
// "x" resolves through the engine's existing two-step (a "where X is" clause
// on the source's own ability Raw, then gs.Flags["x"]); when neither yields a
// positive value the caller refuses rather than flooring to 1.
func resolveCounterCountWord(gs *GameState, src *Permanent, w string) (int, bool) {
	w = strings.TrimSpace(w)
	if w == "x" {
		if n, ok := evalWhereXClause(gs, src); ok && n > 0 {
			return n, true
		}
		if gs.Flags != nil {
			if n, ok := gs.Flags["x"]; ok && n > 0 {
				return n, true
			}
		}
		return 0, false
	}
	if n, err := strconv.Atoi(w); err == nil && n > 0 {
		return n, true
	}
	return parseSmallCountWord(w)
}

// isPlausibleCounterKind gates the free-text kind slot. §122 counters are an
// open vocabulary (the registry itself carries 250+ named kinds and
// deliberately degrades gracefully on unregistered ones), so the gate is
// structural rather than a whitelist: a P/T shape (+1/+1, -1/-1, +1/+0, …) or
// a short alphabetic name. Anything carrying digits, slashes in a non-P/T
// position, or clause punctuation is refused so a mis-split body can never
// mint a garbage counter kind.
func isPlausibleCounterKind(kind string) bool {
	kind = strings.TrimSpace(kind)
	if kind == "" || len(kind) > 32 {
		return false
	}
	if reCtrPTKind.MatchString(kind) {
		return true
	}
	if !reCtrNameKind.MatchString(kind) {
		return false
	}
	// Reject grammar fragments that only reach this slot when a pattern
	// mis-split ("or more", "of the", "additional charge"). The gate is on
	// the FIRST word, because a legitimate multi-word kind always begins with
	// a real adjective ("first strike", "double strike", "time", "task").
	switch strings.Fields(kind)[0] {
	case "the", "a", "an", "another", "additional", "that", "this", "those",
		"it", "each", "all", "any", "or", "of", "and", "up", "more", "other":
		return false
	}
	return true
}

var (
	reCtrPTKind   = regexp.MustCompile(`^[+-]\d+/[+-]\d+$`)
	reCtrNameKind = regexp.MustCompile(`^[a-z][a-z' -]*[a-z]$|^[a-z]$`)
)

// counterSpecIntent classifies a put as a gift or a punishment, so an
// unqualified "target creature" is aimed at the right side of the table.
// -1/-1, the other negative P/T shapes and stun are the punishing kinds in
// the corpus slice this file covers; a mixed spec counts as punishing.
func counterSpecIntent(items []counterSpecItem) counterIntent {
	for _, it := range items {
		if counterKindIsHarmful(it.kind) {
			return counterIntentHarmful
		}
	}
	return counterIntentBeneficial
}

func counterKindIntent(kind string) counterIntent {
	if counterKindIsHarmful(kind) {
		return counterIntentHarmful
	}
	return counterIntentBeneficial
}

func counterKindIsHarmful(kind string) bool {
	switch kind {
	case "stun", "paralyzation", "isolation":
		return true
	}
	// Any P/T counter with a negative component.
	return strings.HasPrefix(kind, "-") && reCtrPTKind.MatchString(kind)
}

// ---------------------------------------------------------------------------
// Subject resolution
// ---------------------------------------------------------------------------

// counterIntent steers the policy pick for an UNQUALIFIED subject ("target
// creature" with no "you control" / "an opponent controls" clause).
//
// This matters because the engine's neutral single-target policy
// (singlePermanentScoreIntent) scores an opponent's permanent by POWER and
// the controller's own by NEGATIVE TOUGHNESS — i.e. neutral intent aims at
// the opponent's biggest creature. That is right for a -1/-1 or a stun
// counter and exactly wrong for a +1/+1: "put two +1/+1 counters on target
// creature" would pump the opponent's best threat. So a beneficial put first
// asks for an own-side pick (always a legal choice for an unqualified "target
// creature") and only falls back to the open set when the controller has no
// legal candidate.
type counterIntent int

const (
	counterIntentBeneficial counterIntent = iota
	counterIntentHarmful
	counterIntentNeutral
)

// counterSubjectPerms resolves the "on <subject>" / "from <subject>" half of a
// counter body to concrete permanents. Returns nil when the subject is an
// antecedent pronoun or anything outside the closed whitelist — the caller
// then refuses, keeping the wording on the residual census.
//
// The filter whitelist is consulted BEFORE the self-reference check so a
// subject like "target creature" can never fall through to the
// name-substring heuristic.
func counterSubjectPerms(gs *GameState, src *Permanent, subject string, intent counterIntent) []*Permanent {
	subject = strings.TrimSpace(strings.Trim(strings.TrimSpace(subject), "."))
	if subject == "" {
		return nil
	}
	if f, exclSrc, ok := counterSubjectFilter(subject); ok {
		unqualified := !f.YouControl && !f.OpponentControls
		if intent == counterIntentBeneficial && unqualified {
			own := f
			own.YouControl = true
			if out := counterPickPerms(gs, src, own, exclSrc, false); len(out) > 0 {
				return out
			}
		}
		return counterPickPerms(gs, src, f, exclSrc, intent == counterIntentHarmful)
	}
	// "double the number of +1/+1 counters on that creature" in an
	// Equipment's or Aura's "whenever equipped/enchanted creature ..."
	// ability (Sword of Hours): the creature it is attached to.
	switch subject {
	case "that creature", "equipped creature", "enchanted creature":
		if src != nil && src.AttachedTo != nil && permanentOnBattlefield(gs, src.AttachedTo) {
			return []*Permanent{src.AttachedTo}
		}
	}
	if isSelfCounterSubject(src, subject) {
		if src != nil && permanentOnBattlefield(gs, src) {
			return []*Permanent{src}
		}
		return nil
	}
	return nil
}

func counterPickPerms(gs *GameState, src *Permanent, f gameast.Filter, exclSrc, harmful bool) []*Permanent {
	var ts []Target
	if harmful {
		ts = PickTargetHarmful(gs, src, f)
	} else {
		ts = PickTarget(gs, src, f)
	}
	var out []*Permanent
	for _, t := range ts {
		if t.Kind != TargetKindPermanent || t.Permanent == nil {
			continue
		}
		if exclSrc && t.Permanent == src {
			continue
		}
		out = append(out, t.Permanent)
	}
	return out
}

// counterSubjectFilter maps the recognized non-self subject phrasings to a
// canonical gameast.Filter, so target selection reuses the engine's own
// targeting machinery (including announcement-time targets per §601.2c).
// The second return is "exclude the source" for the "another" / "each other"
// phrasings.
func counterSubjectFilter(subject string) (gameast.Filter, bool, bool) {
	one := func(f gameast.Filter) (gameast.Filter, bool, bool) { return f, false, true }
	other := func(f gameast.Filter) (gameast.Filter, bool, bool) { return f, true, true }

	creature := gameast.Filter{Base: "creature"}
	permanent := gameast.Filter{Base: "permanent"}

	switch subject {
	// -- fan-out, untargeted --------------------------------------------
	case "each creature you control":
		return one(gameast.Filter{Base: "creature", Quantifier: "each", YouControl: true})
	case "each other creature you control":
		return other(gameast.Filter{Base: "creature", Quantifier: "each", YouControl: true})
	case "each creature":
		return one(gameast.Filter{Base: "creature", Quantifier: "each"})
	case "each artifact you control":
		return one(gameast.Filter{Base: "artifact", Quantifier: "each", YouControl: true})
	case "each creature you don't control":
		return one(gameast.Filter{Base: "creature", Quantifier: "each", OpponentControls: true})
	case "all permanents":
		return one(gameast.Filter{Base: "permanent", Quantifier: "all"})
	case "all creatures":
		return one(gameast.Filter{Base: "creature", Quantifier: "all"})
	case "all creatures you control":
		return one(gameast.Filter{Base: "creature", Quantifier: "all", YouControl: true})

	// -- single, untargeted ---------------------------------------------
	case "a creature you control":
		return one(gameast.Filter{Base: "creature", YouControl: true})
	case "another creature you control":
		return other(gameast.Filter{Base: "creature", YouControl: true})
	case "an artifact you control":
		return one(gameast.Filter{Base: "artifact", YouControl: true})
	case "a land you control":
		return one(gameast.Filter{Base: "land", YouControl: true})

	// -- targeted --------------------------------------------------------
	case "target creature":
		return one(gameast.Filter{Base: "creature", Targeted: true})
	case "target creature you control":
		return one(gameast.Filter{Base: "creature", Targeted: true, YouControl: true})
	case "another target creature":
		return other(gameast.Filter{Base: "creature", Targeted: true})
	case "another target creature you control":
		return other(gameast.Filter{Base: "creature", Targeted: true, YouControl: true})
	case "target attacking creature":
		return one(gameast.Filter{Base: "creature", Targeted: true, Extra: []string{"attacking"}})
	case "another target attacking creature":
		return other(gameast.Filter{Base: "creature", Targeted: true, Extra: []string{"attacking"}})
	case "target permanent":
		return one(gameast.Filter{Base: "permanent", Targeted: true})
	case "target permanent you control":
		return one(gameast.Filter{Base: "permanent", Targeted: true, YouControl: true})
	case "another target permanent you control":
		return other(gameast.Filter{Base: "permanent", Targeted: true, YouControl: true})
	case "target nonland permanent":
		return one(gameast.Filter{Base: "permanent", Targeted: true, Extra: []string{"nonland"}})
	case "target nonland permanent you control":
		return one(gameast.Filter{Base: "permanent", Targeted: true, YouControl: true, Extra: []string{"nonland"}})
	case "target artifact":
		return one(gameast.Filter{Base: "artifact", Targeted: true})
	case "target noncreature artifact":
		return one(gameast.Filter{Base: "artifact", Targeted: true, Extra: []string{"noncreature"}})
	case "target land you control":
		return one(gameast.Filter{Base: "land", Targeted: true, YouControl: true})
	case "target creature an opponent controls":
		return one(gameast.Filter{Base: "creature", Targeted: true, OpponentControls: true})

	// -- "a second target X" (the destination half of a counter move) ----
	case "a second target creature":
		return other(gameast.Filter{Base: "creature", Targeted: true})
	case "a second target creature you control":
		return other(gameast.Filter{Base: "creature", Targeted: true, YouControl: true})
	case "a second target permanent":
		return other(gameast.Filter{Base: "permanent", Targeted: true})
	case "a second target permanent you control":
		return other(gameast.Filter{Base: "permanent", Targeted: true, YouControl: true})

	// -- "up to one target X" (optional single) --------------------------
	case "up to one target permanent":
		return one(upToOne(permanent))
	case "up to one target creature":
		return one(upToOne(creature))
	case "up to one other target creature":
		return other(upToOne(creature))

	// -- "any number of target creatures" (greedy = every legal one) -----
	case "any number of target creatures":
		return one(gameast.Filter{Base: "creature", Targeted: true, Quantifier: "all"})
	case "any number of other target creatures":
		return other(gameast.Filter{Base: "creature", Targeted: true, Quantifier: "all"})
	case "any number of target creatures you control":
		return one(gameast.Filter{Base: "creature", Targeted: true, Quantifier: "all", YouControl: true})
	}

	// "target <creature type>" — the tribal subjects ("target dinosaur",
	// "another target zombie you control"). Reached only after every typed
	// subject above has missed, and only for a single bare alphabetic word,
	// so it cannot swallow one of the structured phrasings. A word that is
	// not a real creature type matches nothing and the caller refuses.
	if m := reCtrTribalSubject.FindStringSubmatch(subject); m != nil {
		f := gameast.Filter{Base: "creature", Targeted: true, CreatureTypes: []string{m[2]}}
		if m[3] != "" {
			f.YouControl = true
		}
		if m[1] != "" {
			return other(f)
		}
		return one(f)
	}
	return gameast.Filter{}, false, false
}

// reCtrTribalSubject matches "target <type>" / "another target <type> you
// control" where <type> is one bare alphabetic word.
var reCtrTribalSubject = regexp.MustCompile(`^(another )?target ([a-z]+)( you control)?$`)

func upToOne(f gameast.Filter) gameast.Filter {
	f.Targeted = true
	f.Quantifier = "up_to_n"
	f.Count = &gameast.NumberOrRef{IsInt: true, Int: 1}
	return f
}

// selfSubjectRE matches the explicit self-references: "this creature", the
// parser's "~" source placeholder, and the reflexive pronouns. NOT "it" /
// "that creature" — those are antecedent pronouns the engine cannot resolve
// from here.
var reCtrTildeName = regexp.MustCompile(`^~(?: [a-zà-ÿ'’-]+){0,3}$`)

var selfSubjectRE = regexp.MustCompile(`^(?:this (?:creature|permanent|land|artifact|enchantment|vehicle|aura|planeswalker|battle|equipment|saga|token|card|creature card)|itself|himself|herself|him|her|me|~)$`)

// isSelfCounterSubject reports whether the subject names the source permanent
// itself. Beyond the explicit forms, a subject that literally spells (part of)
// the source's own printed name is a self-reference — the parser emits
// "~ zemo", "mai", "vampire scrivener" where the card's own name appeared.
// The name heuristic is gated on the subject NOT carrying a quantifier or
// target word so it can never swallow a generic subject.
func isSelfCounterSubject(src *Permanent, subject string) bool {
	s := strings.TrimSpace(subject)
	if selfSubjectRE.MatchString(s) {
		return true
	}
	// "~ zemo", "~ varma" — the source placeholder plus a name fragment. The
	// tail is capped at three short alphabetic words so a COMPOUND body
	// ("put a +1/+1 counter on ~. then you may exile a card from a
	// graveyard") cannot pass itself off as a name: the sentence that
	// follows carries punctuation and far more words.
	if reCtrTildeName.MatchString(s) {
		return true
	}
	if src == nil || src.Card == nil {
		return false
	}
	// Quantifier / target words mean this is a class, not a name.
	for _, bad := range []string{"target ", "each ", "another ", "up to ", "a ", "an ", "the ", "that ", "those ", "its ", "your ", "all "} {
		if strings.HasPrefix(s, bad) {
			return false
		}
	}
	if len(s) < 3 {
		return false
	}
	name := strings.ToLower(src.Card.DisplayName())
	if name == "" {
		return false
	}
	return strings.Contains(name, s)
}
