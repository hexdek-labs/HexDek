package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine/counters"
)

// r179 — for_each was the single largest unhandled condition kind in live
// play: the production grinder's condunk census reads for_each:715375 over
// 163,811 games (4.37 occurrences per game, more than twice the next kind).
// 268 AST nodes carry it and every one of them was a no-op, because
// evalCondition has no "for_each" case and falls through to its fail-closed
// default.
//
// A "for each X, <body>" clause is not a gate — it is an iteration count. So
// the fix is not a new evalCondition case (a boolean cannot carry a count);
// it is an arm in resolveConditional, in the same shape as the
// paid_optional_cost arm that already lives there.
//
// WHAT THIS DELIBERATELY DOES NOT DO. A corpus census of all 268 nodes
// (FOREACH_CENSUS.md) shows 193 of them have a body that REFERENCES the
// iterated element — "for each opponent, destroy target noncreature
// permanent that player controls". The parser drops that referent: the body
// of Bronzebeak Foragers parses to Exile{Filter{base:permanent,
// you_control:false, opponent_controls:false}}, with "that player controls"
// surviving only in the oracle text. Repeating such a body N times would
// apply it to an arbitrarily-chosen permanent N times instead of once per
// opponent — a WRONG answer where today there is a visible no-op. A no-op
// is on the census and a wrong answer is not, so those nodes are left
// hitting the census on purpose. Implementing them needs a per-element
// binding that does not exist; see NOTES.md.
//
// This arm therefore fires only when BOTH halves are provable:
//
//	(1) the iterated SET can be counted from game state, and
//	(2) the BODY is element-independent, so N applications of it is
//	    exactly what the card says.
//
// Both gates fail closed. A clause either gate cannot answer returns
// handled=false and keeps hitting the census under kind "for_each".
//
// CR 608.2h: "If an effect requires information from the game (such as the
// number of creatures on the battlefield), the answer is determined only
// once, when the effect is applied." The count is therefore snapshotted
// BEFORE the loop — Cadira, Caller of the Small ("for each token you
// control, create a 1/1 white Rabbit creature token") must not have its own
// new Rabbits feed back into its count. The same rule's last-known-
// information clause is what makes the counters-on-self arm legal for
// Eumidian Hatchery, whose count is read off a permanent that has already
// left the battlefield.

// forEachMaxIterations caps a single for_each expansion. Every recognized
// set clause is bounded by real game objects, so this cap should never
// bind; it exists because an unbounded repeat driven by a parsed count is
// the shape that has produced hangs in this engine before.
const forEachMaxIterations = 64

// forEachElementAnaphors are the phrases that mean "the element currently
// being iterated". Their presence in the body clause proves a binding is
// required even when the body's STRUCTURE looks safe, because the parser
// drops the referent on the way into the Filter.
//
// This text gate is only consultable because the parser now carries the raw
// body clause on the condition itself (scripts/extensions/compound_seq.py).
// Before that change the body text was absent from the node and a
// classification built on it was worthless — which is exactly how an
// earlier attempt at this fix mis-classified 65 nodes as safe.
var forEachElementAnaphors = regexp.MustCompile(
	`(?i)\bthat (player|opponent|creature|permanent|card|colou?r|token|spell|land|` +
		`artifact|enchantment|counter|kind|power|mana|way)\b` +
		`|\bthose\b|\bthem\b|\bthey\b|\btheir\b|\bthe copy\b|\bthe difference\b` +
		`|\beach of them\b|\bthe chosen\b|\bits controller\b`)

// resolveForEach is resolveConditional's "for each X, <body>" arm.
//
// Returns handled=false for any clause the two gates cannot both answer, in
// which case the caller falls through to the historical path and the node
// keeps hitting the condition census.
func resolveForEach(gs *GameState, src *Permanent, e *gameast.Conditional) bool {
	if e == nil || e.Condition == nil || e.Body == nil {
		return false
	}
	if e.Condition.Kind != "for_each" || len(e.Condition.Args) == 0 {
		return false
	}
	setClause, _ := e.Condition.Args[0].(string)
	if strings.TrimSpace(setClause) == "" {
		return false
	}
	// Gate 2 first: it is pure and cheap, and a body that needs a binding
	// must not even provoke a state count.
	if !forEachBodyIsElementIndependent(e.Body, forEachBodyText(e.Condition)) {
		return false
	}
	// Gate 1: CR 608.2h — snapshot the count once, before any iteration.
	n, ok := forEachIterationCount(gs, src, setClause)
	if !ok {
		return false
	}
	if n <= 0 {
		// A recognized set that is currently empty. Zero iterations is the
		// correct answer, and it is NOT a census hit: the clause was
		// understood.
		if gs != nil {
			gs.LogEvent(Event{
				Kind:   "for_each_resolved",
				Seat:   controllerSeat(src),
				Target: -1,
				Source: sourceName(src),
				Details: map[string]interface{}{
					"set": setClause, "iterations": 0,
				},
			})
		}
		return true
	}
	if n > forEachMaxIterations {
		n = forEachMaxIterations
	}
	if gs != nil {
		gs.LogEvent(Event{
			Kind:   "for_each_resolved",
			Seat:   controllerSeat(src),
			Target: -1,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"set": setClause, "iterations": n,
			},
		})
	}
	// "For each color among permanents you control, add one mana of that
	// color" (Bloom Tender): the pool is colour-aware, so each colour is
	// credited as itself, not as "any".
	if cols := forEachColorManaSet(gs, src, setClause, e); cols != nil {
		for _, c := range cols {
			AddMana(gs, gs.Seats[controllerSeat(src)], c, 1, sourceName(src))
		}
		return true
	}
	for i := 0; i < n; i++ {
		// Delegate to the canonical resolver so each iteration goes through
		// the doubler chains, token-created triggers and counter pipeline
		// rather than re-implementing any of them here.
		ResolveEffect(gs, src, e.Body)
	}
	return true
}

// forEachBodyText returns the raw body clause the parser attached to the
// condition, or "" when the node predates that parser change. An empty
// string is NOT treated as "no anaphor present" — see the caller.
func forEachBodyText(c *gameast.Condition) string {
	if c == nil || len(c.Args) < 2 {
		return ""
	}
	s, _ := c.Args[1].(string)
	return s
}

// forEachBodyIsElementIndependent reports whether body can be applied n
// times in place of once-per-element.
//
// bodyText is the raw clause from the condition. When it is present it is
// the stronger signal and an anaphor in it is disqualifying on its own.
// When it is absent (a dataset exported before the parser carried it) the
// structural gate stands alone, which is why that gate rejects any targeted
// filter — a targeted body whose referent was dropped is precisely the
// "wrong answer" case.
func forEachBodyIsElementIndependent(body gameast.Effect, bodyText string) bool {
	if body == nil {
		return false
	}
	if bodyText != "" && forEachElementAnaphors.MatchString(bodyText) {
		// ONE carve-out, and it is a property of this engine's mana model
		// rather than of the card. "for each color among permanents you
		// control, add one mana of that color" (Bloom Tender, Faeburrow
		// Elder, Tarnation Vista) carries a colour anaphor, but
		// resolveAddMana credits every add as "any" colour — the pool is
		// still colourless-bucketed — so N iterations of "one mana of that
		// colour" and "one mana of each of the N colours" are the same
		// observable result. The carve-out is therefore unobservable TODAY
		// and must be removed the moment the pool becomes colour-aware.
		// TestR179_AddManaColorCarveOutIsNarrow pins both halves: it fires
		// only for an AddMana body, and only for a colour anaphor.
		if !forEachAddManaColorOnly(body, bodyText) {
			return false
		}
	}
	// The type switch below IS the allowlist, and its `default: return
	// false` is the gate. An earlier draft also carried a parallel
	// forEachSafeBodyKinds map; it was removed because it was unreachable
	// redundancy — the calibration stub for it passed, which is the
	// signature of a check that cannot fail.
	//
	// Each accepted kind is additive and names its own subject, so "do it
	// once per element" and "do it N times" coincide. A kind nobody has
	// classified must keep hitting the census rather than get a guessed
	// answer. TestR179_UnsafeBodyKindsAreRefused drives one rejection per
	// excluded family, sized by its corpus count.
	switch b := body.(type) {
	case *gameast.CreateToken:
		if forEachCountIsDerived(b.Count) || b.IsCopyOf != nil {
			return false
		}
	case *gameast.Draw:
		if forEachCountIsDerived(b.Count) || !forEachFilterIsStatic(b.Target) {
			return false
		}
	case *gameast.CounterMod:
		// "move"/"double" read the element's existing counters; only a
		// plain additive put/remove is element-independent.
		if b.Op != "put" && b.Op != "remove" {
			return false
		}
		if forEachCountIsDerived(b.Count) || !forEachFilterIsStatic(b.Target) {
			return false
		}
	case *gameast.GainLife:
		if forEachCountIsDerived(b.Amount) || !forEachFilterIsStatic(b.Target) {
			return false
		}
	case *gameast.LoseLife:
		if forEachCountIsDerived(b.Amount) || !forEachFilterIsStatic(b.Target) {
			return false
		}
	case *gameast.AddMana:
		// resolveAddMana credits every add as "any" colour — the engine's
		// mana pool is still colourless-bucketed — so N iterations of
		// "add one mana of that color" and "add one mana of each of the N
		// colors" are the same observable result today. When the pool
		// becomes colour-aware this arm MUST grow a real colour binding;
		// TestR179_AddManaArmIsPoolModelDependent pins that dependency.
		if b.AnyColorCount <= 0 && len(b.Pool) == 0 {
			return false
		}
	default:
		return false
	}
	return true
}

// reForEachColorAnaphorOnly matches a body clause whose ONLY element
// reference is to the iterated colour.
var reForEachColorAnaphorOnly = regexp.MustCompile(
	`(?i)^add (?:one|a|1) mana of that colou?r$`)

// forEachAddManaColorOnly reports whether the single documented carve-out
// applies: an AddMana body whose whole text is "add one mana of that
// color". Anything else — another anaphor, another body kind, extra clauses
// — is refused.
func forEachAddManaColorOnly(body gameast.Effect, bodyText string) bool {
	if _, ok := body.(*gameast.AddMana); !ok {
		return false
	}
	return reForEachColorAnaphorOnly.MatchString(strings.TrimSpace(bodyText))
}

// forEachCountIsDerived reports whether an amount is itself derived from
// the iterated element ("put a number of counters equal to the difference").
// Such a body needs the binding twice over.
func forEachCountIsDerived(n gameast.NumberOrRef) bool {
	if n.IsScaling {
		return true
	}
	if n.IsStr {
		switch strings.ToLower(strings.TrimSpace(n.Str)) {
		case "", "var", "x":
			return true
		}
		return true
	}
	return false
}

// forEachFilterIsStatic rejects the filter shapes that cannot be resolved
// identically on every iteration: a targeted filter (the engine would pick
// a target per iteration with the referent missing) and an anaphoric base.
func forEachFilterIsStatic(f gameast.Filter) bool {
	if f.Targeted {
		return false
	}
	switch strings.ToLower(f.Base) {
	case "it", "them", "that", "those":
		return false
	}
	return true
}

// -----------------------------------------------------------------------
// Gate 1 — counting the iterated set.
// -----------------------------------------------------------------------

var (
	reForEachEitherSubtype = regexp.MustCompile(
		`^creature you control that'?s an? ([a-z]+) or an? ([a-z]+)$`)
	reForEachCountersOnSelf = regexp.MustCompile(
		`^([a-z0-9+/\-]+) counters? on (?:it|~|this [a-z]+)$`)
	reForEachPermYouControl = regexp.MustCompile(
		`^([a-z][a-z' ]*?) you control$`)
	reForEachCardsInGY = regexp.MustCompile(
		`^(?:([a-z]+) )?cards? in your graveyard$`)
)

// forEachIterationCount counts the subject of a "for each <clause>".
// Returns (n, false) for any clause it cannot answer honestly.
//
// Every arm here delegates its count to an existing engine helper where one
// exists, rather than walking zones inline.
func forEachIterationCount(gs *GameState, src *Permanent, clause string) (int, bool) {
	if src == nil {
		return 0, false
	}
	return forEachIterationCountFor(gs, src, src.Controller, clause)
}

// forEachIterationCountFor is forEachIterationCount with "you" read as
// seatIdx instead of src's controller ("for each creature that player
// controls" counts on the affected player's side). Counters on the source
// still read src.
func forEachIterationCountFor(gs *GameState, src *Permanent, seatIdx int, clause string) (int, bool) {
	if gs == nil || src == nil {
		return 0, false
	}
	if seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return 0, false
	}
	c := strings.TrimSpace(strings.ToLower(clause))
	c = strings.TrimSuffix(c, ".")
	c = strings.TrimPrefix(c, "each ")

	switch c {
	case "opponent", "opponents", "other player", "other players":
		n := 0
		for _, o := range gs.OpponentsOf(seatIdx) {
			if gs.Seats[o] != nil && !gs.Seats[o].Lost {
				n++
			}
		}
		return n, true
	case "player", "players":
		n := 0
		for _, s := range gs.Seats {
			if s != nil && !s.Lost {
				n++
			}
		}
		return n, true
	case "color among permanents you control", "colour among permanents you control":
		return forEachDistinctColors(gs, seatIdx, false), true
	case "color among monocolored permanents you control",
		"colour among monocolored permanents you control":
		return forEachDistinctColors(gs, seatIdx, true), true
	}

	if m := reForEachCountersOnSelf.FindStringSubmatch(c); m != nil {
		// CR 608.2h last-known-information: the source may already have
		// left the battlefield (Eumidian Hatchery is a dies-trigger), in
		// which case the Permanent we still hold IS the LKI snapshot.
		return forEachCounterTotal(src, m[1]), true
	}
	if m := reForEachCardsInGY.FindStringSubmatch(c); m != nil {
		return forEachCountGraveyard(gs, seatIdx, m[1]), true
	}
	if m := reForEachEitherSubtype.FindStringSubmatch(c); m != nil {
		n := 0
		for _, p := range gs.Seats[seatIdx].Battlefield {
			if p == nil || !gs.IsCreatureOf(p) {
				continue
			}
			if permanentHasTypeLower(p, m[1]) || permanentHasTypeLower(p, m[2]) {
				n++
			}
		}
		return n, true
	}
	if m := reForEachPermYouControl.FindStringSubmatch(c); m != nil {
		subject := strings.TrimSpace(m[1])
		if subject == "token" || subject == "tokens" {
			n := 0
			for _, p := range gs.Seats[seatIdx].Battlefield {
				if p != nil && p.IsToken() {
					n++
				}
			}
			return n, true
		}
		// Delegate to the canonical battlefield type counter. It is
		// conjunctive over whitespace-separated words, so "untapped
		// creature" and other state adjectives would silently count as a
		// type and return 0; reject anything it cannot mean.
		if strings.ContainsAny(subject, " ") {
			return 0, false
		}
		subject = strings.TrimSuffix(subject, "s")
		return CountPermanentsByType(gs, seatIdx, subject), true
	}
	return 0, false
}

// forEachCounterTotal reads a counter count off BOTH counter stores.
//
// This engine keeps two: the legacy Permanent.Counters map (what
// Permanent.AddCounter, and therefore the canonical PutCountersTriggered,
// writes) and the Counter-DB CounterStacks store (what
// counters.CounterCount reads). Reading only one of them answered 0 for a
// permanent whose counters had gone through the canonical placer. Same
// both-surface convention as hasAnyCounter.
func forEachCounterTotal(p *Permanent, kind string) int {
	if p == nil {
		return 0
	}
	if n, ok := p.Counters[kind]; ok && n > 0 {
		return n
	}
	return counters.CounterCount(p.AsCounterTarget(), kind)
}

// forEachColorManaSet returns the colours to add, one each, for an "add
// one mana of that color" body over "color among [monocolored] permanents
// you control"; nil when the body or set is anything else.
func forEachColorManaSet(gs *GameState, src *Permanent, setClause string, e *gameast.Conditional) []string {
	if gs == nil {
		return nil
	}
	// Every corpus "add" over a colour set is "one mana of that color";
	// a node exported without its body text carries it as one any-colour
	// AddMana with no fixed pool.
	if txt := forEachBodyText(e.Condition); txt != "" {
		if !forEachAddManaColorOnly(e.Body, txt) {
			return nil
		}
	} else if am, ok := e.Body.(*gameast.AddMana); !ok || len(am.Pool) != 0 || am.AnyColorCount != 1 {
		return nil
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return nil
	}
	mono := false
	switch strings.ToLower(strings.TrimSpace(setClause)) {
	case "color among permanents you control", "colour among permanents you control":
	case "color among monocolored permanents you control", "colour among monocolored permanents you control":
		mono = true
	default:
		return nil
	}
	seen := forEachColorSet(gs, seat, mono)
	out := []string{}
	for _, c := range []string{"W", "U", "B", "R", "G"} {
		if seen[c] {
			out = append(out, c)
		}
	}
	return out
}

// forEachDistinctColors counts distinct colors among a seat's battlefield.
func forEachDistinctColors(gs *GameState, seatIdx int, monoOnly bool) int {
	return len(forEachColorSet(gs, seatIdx, monoOnly))
}

func forEachColorSet(gs *GameState, seatIdx int, monoOnly bool) map[string]bool {
	seen := map[string]bool{}
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p == nil || p.Card == nil {
			continue
		}
		cols := p.Card.Colors
		if monoOnly && len(cols) != 1 {
			continue
		}
		for _, col := range cols {
			if col == "" {
				continue
			}
			seen[strings.ToUpper(col)] = true
		}
	}
	return seen
}

// forEachCountGraveyard counts cards of an optional type in a seat's
// graveyard. typeWord "" means every card.
func forEachCountGraveyard(gs *GameState, seatIdx int, typeWord string) int {
	seat := gs.Seats[seatIdx]
	if typeWord == "" || typeWord == "card" || typeWord == "cards" {
		return len(seat.Graveyard)
	}
	return countGYWhere(seat, func(c *Card) bool {
		return cardHasType(c, typeWord)
	})
}
