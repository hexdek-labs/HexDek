package gameengine

// residual_removal_r179.go — removal & tempo coverage for the four raw-text
// Modification kinds that route into resolveResidualByText
// (parsed_effect_residual, parsed_tail, untyped_effect, if_intervening_tail).
//
// Scope: destroy, sacrifice, tap, untap, and "counter target instant or
// sorcery spell". Each arm either delegates to an existing canonical engine
// primitive and returns true, or returns FALSE so the node stays visible on
// the raw-text telemetry census. Recognizing a wording is not a licence to
// return true — only an actual game-state mutation is.
//
// Deliberate design notes (see NOTES.md for the full list):
//
//   - Destroy routes through DestroyPermanent (zone_change.go), which honours
//     shield counters, indestructible, regeneration shields (TryRegenerate)
//     and the §614 die-replacement chain. Indestructible is additionally
//     pre-checked through the LAYER-AWARE gs.HasKeywordOf, because
//     DestroyPermanent's own guard (perm.IsIndestructible) reads flags,
//     granted abilities and counters only — it cannot see a layer-granted
//     indestructible from a continuous effect.
//   - Sacrifice routes through sacrificePermanentImpl (zone_change.go), the
//     same body SacrificePermanent calls, taken directly so the caller gets
//     the did-it-actually-leave boolean and can pass a real source.
//   - Untap routes through UntapPermanent (keywords_inspired.go), which
//     honours stun counters and fires inspired.
//   - Tap has NO canonical primitive in this package; every tap-transition
//     site assigns perm.Tapped directly and then fires the tap_event pair.
//     tapPermanentR179 mirrors resolveTap's transition block exactly. A
//     canonical TapPermanent should be extracted — proposed in NOTES.md.
//
// NO combat-restriction flag is written by this file. Flags["cant_block"]
// and Flags["must_attack"] were both checked for engine-side readers and
// have none that a generic residual can reach (cant_block: no reader at all;
// must_attack: the only gate, MustAttackIfAble, requires IsGoaded). Those
// wordings therefore return false rather than writing a flag nobody reads.

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// resolveRemovalResidual is the dispatch entry point. Returns true only when
// game state was actually mutated.
func resolveRemovalResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil {
		return false
	}
	body := normalizeR179(raw)
	if body == "" {
		return false
	}

	switch {
	case strings.HasPrefix(body, "destroy "):
		return r179Destroy(gs, src, strings.TrimPrefix(body, "destroy "))
	case strings.HasPrefix(body, "sacrifice "):
		return r179Sacrifice(gs, src, strings.TrimPrefix(body, "sacrifice "))
	case strings.HasPrefix(body, "untap "):
		return r179Untap(gs, src, strings.TrimPrefix(body, "untap "))
	case strings.HasPrefix(body, "tap "):
		return r179Tap(gs, src, strings.TrimPrefix(body, "tap "))
	case strings.HasPrefix(body, "counter target "):
		return r179CounterSpell(gs, src, strings.TrimPrefix(body, "counter target "))
	}
	return false
}

// normalizeR179 lowercases, trims, drops a trailing period and the
// replacement-marker tail " instead" (the residual IS the chosen branch, so
// the word carries no further instruction here).
func normalizeR179(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.Trim(s, "\"'")
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, ".")
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, " instead")
	s = strings.TrimSpace(s)
	return strings.Join(strings.Fields(s), " ")
}

// ---------------------------------------------------------------------------
// Subject parsing
// ---------------------------------------------------------------------------

// r179Subject is the parsed noun phrase that follows a removal/tempo verb.
type r179Subject struct {
	mass       bool // "all X" / "each X" — every match, no count
	anyNumber  bool // "any number of X" — a player CHOICE, not a count
	count      int  // explicit count; 0 when unspecified (single)
	useX       bool // count is the spell's X
	excludeSrc bool // "another" / "other" / "other than this creature"
	control    int  // 0 = unconstrained, 1 = you control, 2 = opponent controls
	filters    []gameast.Filter
}

// r179AdjOK reports whether a leading adjective word is one matchesPermanent
// (targets.go) can actually evaluate. Anything else fails the whole parse —
// an unrecognized adjective silently widens the effect, which is exactly the
// failure mode this file exists to remove.
func r179AdjOK(w string) bool {
	switch w {
	case "tapped", "untapped", "attacking", "blocking", "legendary", "random":
		return true
	}
	// "nonblack", "nonland", "noncreature", "non-ogre", ... — matchesPermanent
	// resolves these as colour / type negation in its Extra loop.
	return strings.HasPrefix(w, "non") && len(w) > 3
}

// r179BaseOK whitelists the singular base types this file is willing to act
// on. Everything outside it returns false from the arm.
func r179BaseOK(b string) bool {
	switch b {
	case "creature", "artifact", "enchantment", "land", "permanent",
		"planeswalker", "aura", "equipment",
		"forest", "island", "mountain", "plains", "swamp":
		return true
	}
	return false
}

// parseR179TypePhrase turns one type alternative ("nonblack creature",
// "noncreature artifact", "permanent") into a Filter.
func parseR179TypePhrase(t string) (gameast.Filter, bool) {
	var f gameast.Filter
	words := strings.Fields(t)
	i := 0
	for ; i < len(words); i++ {
		if !r179AdjOK(words[i]) {
			break
		}
		if words[i] != "random" { // "random" is a selection hint, not a filter
			f.Extra = append(f.Extra, words[i])
		}
	}
	base := singularize(strings.Join(words[i:], " "))
	if !r179BaseOK(base) {
		return f, false
	}
	f.Base = base
	return f, true
}

// parseR179Subject parses the noun phrase after the verb. Returns ok=false
// for any wording it cannot represent exactly.
func parseR179Subject(s string) (r179Subject, bool) {
	var sub r179Subject
	s = strings.TrimSpace(s)
	if s == "" {
		return sub, false
	}

	// --- trailing control / exclusion clauses -----------------------------
	for changed := true; changed; {
		changed = false
		for _, suf := range []string{" you control", " under your control"} {
			if strings.HasSuffix(s, suf) {
				s, sub.control, changed = strings.TrimSuffix(s, suf), 1, true
			}
		}
		for _, suf := range []string{
			" your opponents control", " an opponent controls",
			" that player controls", " you don't control",
		} {
			if strings.HasSuffix(s, suf) {
				s, sub.control, changed = strings.TrimSuffix(s, suf), 2, true
			}
		}
		if strings.HasSuffix(s, " other than this creature") {
			s = strings.TrimSuffix(s, " other than this creature")
			sub.excludeSrc, changed = true, true
		}
		s = strings.TrimSpace(s)
	}

	// --- leading quantifiers ---------------------------------------------
	for changed := true; changed; {
		changed = false
		switch {
		case strings.HasPrefix(s, "all "):
			s, sub.mass, changed = strings.TrimPrefix(s, "all "), true, true
		case strings.HasPrefix(s, "each "):
			s, sub.mass, changed = strings.TrimPrefix(s, "each "), true, true
		case strings.HasPrefix(s, "any number of "):
			s, sub.anyNumber, sub.mass, changed = strings.TrimPrefix(s, "any number of "), true, true, true
		case strings.HasPrefix(s, "up to "):
			s, changed = strings.TrimPrefix(s, "up to "), true
		case strings.HasPrefix(s, "one or two "):
			s, sub.count, changed = strings.TrimPrefix(s, "one or two "), 2, true
		case strings.HasPrefix(s, "x "):
			s, sub.useX, changed = strings.TrimPrefix(s, "x "), true, true
		case strings.HasPrefix(s, "target "):
			s, changed = strings.TrimPrefix(s, "target "), true
		case strings.HasPrefix(s, "another "):
			s, sub.excludeSrc, changed = strings.TrimPrefix(s, "another "), true, true
		case strings.HasPrefix(s, "other "):
			s, sub.excludeSrc, changed = strings.TrimPrefix(s, "other "), true, true
		default:
			if w, rest, found := strings.Cut(s, " "); found && sub.count == 0 && !sub.useX {
				if n, ok := r179Num(w); ok {
					s, sub.count, changed = rest, n, true
				}
			}
		}
		s = strings.TrimSpace(s)
	}
	if s == "" {
		return sub, false
	}

	// --- type alternatives -------------------------------------------------
	// A comma list is an ADJECTIVE list ("noncreature, nonland permanents")
	// unless the phrase also carries a disjunction ("artifacts, creatures,
	// and/or lands"), in which case the commas separate type alternatives.
	var parts []string
	if strings.Contains(s, "and/or") || strings.Contains(s, " or ") {
		for _, a := range strings.Split(s, ",") {
			a = strings.TrimSpace(a)
			a = strings.TrimPrefix(a, "and/or ")
			a = strings.TrimPrefix(a, "and ")
			for _, b := range strings.Split(a, " and/or ") {
				for _, c := range strings.Split(b, " or ") {
					c = strings.TrimSpace(c)
					if c != "" && c != "and" {
						parts = append(parts, c)
					}
				}
			}
		}
	} else {
		parts = []string{strings.ReplaceAll(s, ",", "")}
	}
	if len(parts) == 0 {
		return sub, false
	}
	for _, p := range parts {
		f, ok := parseR179TypePhrase(p)
		if !ok {
			return sub, false
		}
		switch sub.control {
		case 1:
			f.YouControl = true
		case 2:
			f.OpponentControls = true
		}
		sub.filters = append(sub.filters, f)
	}
	return sub, true
}

// r179Num maps a digit string or small number word to an int.
func r179Num(w string) (int, bool) {
	switch w {
	case "one", "a", "an":
		return 1, true
	case "two":
		return 2, true
	case "three":
		return 3, true
	case "four":
		return 4, true
	case "five":
		return 5, true
	case "six":
		return 6, true
	case "seven":
		return 7, true
	case "eight":
		return 8, true
	case "nine":
		return 9, true
	case "ten":
		return 10, true
	}
	if n, ok := wordToInt(w); ok {
		return n, true
	}
	return 0, false
}

// ---------------------------------------------------------------------------
// Candidate selection
// ---------------------------------------------------------------------------

// r179Count resolves the subject's effective count. Returns (n, true) when a
// positive count is known. An X that resolves to 0 returns false — the arm
// then mutates nothing and the node stays on the census.
func r179Count(gs *GameState, src *Permanent, sub r179Subject) (int, bool) {
	if sub.mass {
		return 0, true // count unused
	}
	if sub.useX {
		n, ok := evalNumber(gs, src, gameast.NumStr("x"))
		if !ok || n <= 0 {
			return 0, false
		}
		return n, true
	}
	if sub.count > 0 {
		return sub.count, true
	}
	return 1, true
}

// r179Candidates resolves a parsed subject to concrete permanents.
//
// Single-type subjects go through the canonical target pickers
// (PickTargetHarmful / PickTarget in targets.go) so announcement-time
// targets, overload fan-out and the engine's own target policy all apply.
// Multi-type subjects (the "artifacts, creatures, and/or lands" shape) are a
// union of per-type allPermanentTargets fan-outs, because a single Filter
// cannot express a three-way type disjunction.
func r179Candidates(gs *GameState, src *Permanent, sub r179Subject, harmful bool) []*Permanent {
	n, ok := r179Count(gs, src, sub)
	if !ok {
		return nil
	}
	srcSeat := controllerSeat(src)

	var targets []Target
	if len(sub.filters) == 1 {
		f := sub.filters[0]
		if sub.mass {
			f.Quantifier = "all"
		} else {
			f.Quantifier = "n"
			f.Count = gameast.NumInt(n)
			f.Targeted = true
		}
		if harmful {
			targets = PickTargetHarmful(gs, src, f)
		} else {
			targets = PickTarget(gs, src, f)
		}
	} else {
		seen := map[*Permanent]bool{}
		for _, f := range sub.filters {
			f.Quantifier = "all"
			for _, t := range allPermanentTargets(gs, f, srcSeat) {
				if t.Permanent != nil && !seen[t.Permanent] {
					seen[t.Permanent] = true
					targets = append(targets, t)
				}
			}
		}
		// A harmful multi-type effect with no explicit control clause should
		// reach across the table first, not eat the controller's own board.
		if harmful && sub.control == 0 {
			var opp, own []Target
			for _, t := range targets {
				if t.Permanent != nil && t.Permanent.Controller != srcSeat {
					opp = append(opp, t)
				} else {
					own = append(own, t)
				}
			}
			targets = append(opp, own...)
		}
	}

	out := make([]*Permanent, 0, len(targets))
	for _, t := range targets {
		if t.Kind != TargetKindPermanent || t.Permanent == nil {
			continue
		}
		if sub.excludeSrc && t.Permanent == src {
			continue
		}
		out = append(out, t.Permanent)
	}
	if !sub.mass && len(out) > n {
		out = out[:n]
	}
	return out
}

// ---------------------------------------------------------------------------
// Primitive wrappers
// ---------------------------------------------------------------------------

// r179DestroyOne destroys p through the canonical DestroyPermanent path.
// The layer-aware indestructible pre-check covers the case DestroyPermanent's
// own flag-based guard cannot see (a continuous effect granting the keyword).
func r179DestroyOne(gs *GameState, p, src *Permanent) bool {
	if gs == nil || p == nil {
		return false
	}
	if gs.HasKeywordOf(p, "indestructible") {
		gs.LogEvent(Event{
			Kind:   "destroy_prevented",
			Seat:   p.Controller,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"reason": "indestructible",
				"via":    "residual_removal_r179",
			},
		})
		return false
	}
	return DestroyPermanent(gs, p, src)
}

// tapPermanentR179 is the tap transition. There is no canonical TapPermanent
// in this package; this mirrors resolveTap's (resolve.go) transition block —
// set Tapped, log, then fire BOTH the per_card tap_event hook and the AST
// becomes-tapped triggers. Returns false when nothing transitioned.
func tapPermanentR179(gs *GameState, p, src *Permanent) bool {
	if gs == nil || p == nil || p.Tapped || p.PhasedOut {
		return false
	}
	p.Tapped = true
	name := ""
	if p.Card != nil {
		name = p.Card.DisplayName()
	}
	gs.LogEvent(Event{
		Kind:   "tap",
		Seat:   p.Controller,
		Source: sourceName(src),
		Details: map[string]interface{}{
			"target_card": name,
			"via":         "residual_removal_r179",
		},
	})
	FireCardTrigger(gs, "tap_event", map[string]interface{}{
		"seat": p.Controller,
		"perm": p,
	})
	FireTapEventASTTriggers(gs, p)
	return true
}

// r179Self returns the source permanent for a self-referential noun phrase
// ("this creature", "this aura", "~"), or nil.
func r179Self(src *Permanent, s string) *Permanent {
	switch s {
	case "~", "this", "this creature", "this artifact", "this enchantment",
		"this aura", "this land", "this permanent", "this token",
		"this equipment", "this planeswalker":
		return src
	}
	return nil
}

// r179PronounFilter maps an antecedent pronoun to the type filter it stands
// for. These appear in trigger tails ("… , destroy it") where the antecedent
// is an OPPOSING permanent named by the trigger condition, so the caller uses
// the harmful picker — matching the convention of the surrounding residual
// arms (gain-control, detain, phase-out all use the opponent-side pick).
func r179PronounFilter(s string) (gameast.Filter, bool) {
	switch s {
	case "it", "that permanent", "the permanent", "them":
		return gameast.Filter{Base: "permanent"}, true
	case "that creature", "the creature", "him", "her":
		return gameast.Filter{Base: "creature"}, true
	case "that artifact", "the artifact":
		return gameast.Filter{Base: "artifact"}, true
	case "that land", "the land":
		return gameast.Filter{Base: "land"}, true
	case "that enchantment", "the enchantment":
		return gameast.Filter{Base: "enchantment"}, true
	case "the attacking creature":
		return gameast.Filter{Base: "creature", Extra: []string{"attacking"}}, true
	case "the blocking creature":
		return gameast.Filter{Base: "creature", Extra: []string{"blocking"}}, true
	}
	return gameast.Filter{}, false
}

// r179Attached resolves "enchanted creature" / "equipped creature" to the
// permanent the Aura/Equipment source is attached to.
func r179Attached(src *Permanent, s string) *Permanent {
	switch s {
	case "enchanted creature", "enchanted permanent", "enchanted land",
		"equipped creature", "equipped permanent":
		if src != nil {
			return src.AttachedTo
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// destroy
// ---------------------------------------------------------------------------

func r179Destroy(gs *GameState, src *Permanent, body string) bool {
	if p := r179Self(src, body); p != nil {
		return r179DestroyOne(gs, p, src)
	}
	if p := r179Attached(src, body); p != nil {
		return r179DestroyOne(gs, p, src)
	}
	if f, ok := r179PronounFilter(body); ok {
		f.Quantifier = "n"
		f.Count = gameast.NumInt(1)
		f.Targeted = true
		for _, t := range PickTargetHarmful(gs, src, f) {
			if t.Kind == TargetKindPermanent && t.Permanent != nil {
				return r179DestroyOne(gs, t.Permanent, src)
			}
		}
		return false
	}

	sub, ok := parseR179Subject(body)
	if !ok || sub.anyNumber {
		// "any number of X" is a player choice whose legal minimum is zero;
		// executing it as "all" would invent a decision.
		return false
	}
	// Destruction is harmful: never read an unqualified subject as the
	// controller's own board.
	mutated := false
	for _, p := range r179Candidates(gs, src, sub, true) {
		if r179DestroyOne(gs, p, src) {
			mutated = true
		}
	}
	return mutated
}

// ---------------------------------------------------------------------------
// sacrifice
// ---------------------------------------------------------------------------

func r179Sacrifice(gs *GameState, src *Permanent, body string) bool {
	// Self-sacrifice — "sacrifice this creature" / "sacrifice it" / "sacrifice ~".
	// In a trigger tail the pronoun is the ability's own source (upkeep
	// sacrifice clauses, echo-style riders), not an opposing permanent.
	if p := r179Self(src, body); p != nil {
		return sacrificePermanentImpl(gs, p, src, "residual_removal_r179")
	}
	switch body {
	case "it", "him", "her":
		return sacrificePermanentImpl(gs, src, src, "residual_removal_r179")
	case "that token", "the token":
		// The antecedent is a token this card just created. Prefer the source
		// when the source IS a token, else any token its controller controls.
		if src != nil && src.IsToken() {
			return sacrificePermanentImpl(gs, src, src, "residual_removal_r179")
		}
		seat := controllerSeat(src)
		if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
			return false
		}
		for _, p := range gs.Seats[seat].Battlefield {
			if p != nil && p.IsToken() && !p.PhasedOut {
				return sacrificePermanentImpl(gs, p, src, "residual_removal_r179")
			}
		}
		return false
	}

	sub, ok := parseR179Subject(body)
	if !ok || sub.anyNumber {
		return false
	}
	// CR: sacrifice is not targeted and only its CONTROLLER can be made to do
	// it by this wording. "sacrifice all lands you control" is executable;
	// "its controller sacrifices …" names a seat this residual cannot
	// identify and routes nowhere, so it stays on the census.
	if sub.control != 1 {
		return false
	}
	if !sub.mass {
		// A bare count ("sacrifice two swamps") is a choice among the
		// controller's permanents; ChooseForcedSacrifice is the engine's
		// chooser for that and it belongs to the edict family, not here.
		return false
	}
	mutated := false
	for _, p := range r179Candidates(gs, src, sub, false) {
		if sacrificePermanentImpl(gs, p, src, "residual_removal_r179") {
			mutated = true
		}
	}
	return mutated
}

// ---------------------------------------------------------------------------
// tap
// ---------------------------------------------------------------------------

func r179Tap(gs *GameState, src *Permanent, body string) bool {
	// Compound: "… and put a stun counter on it". Both halves are executable
	// (tap + the canonical counter-placement chain), so the compound is
	// handled rather than dropped.
	stun := 0
	for _, suf := range []string{
		" and put a stun counter on it",
		", then put a stun counter on it",
	} {
		if strings.HasSuffix(body, suf) {
			body = strings.TrimSuffix(body, suf)
			stun = 1
			break
		}
	}
	// Any OTHER conjunction is a half this file cannot execute. Dropping it
	// silently would be worse than the current no-op, which at least leaves
	// the whole node on the census.
	if stun == 0 && r179HasUnhandledConjunction(body) {
		return false
	}

	apply := func(p *Permanent) bool {
		tapped := tapPermanentR179(gs, p, src)
		placed := false
		if stun > 0 {
			placed = PutCountersTriggered(gs, p, "stun", stun, src) > 0
		}
		return tapped || placed
	}

	if p := r179Self(src, body); p != nil {
		return apply(p)
	}
	if p := r179Attached(src, body); p != nil {
		return apply(p)
	}
	// "Tap him." / "Tap her." as a sentence of its own names the source
	// character (Witch-king of Angmar: "Discard a card: Witch-king gains
	// indestructible until end of turn. Tap him."), as r179Sacrifice
	// already treats it. Routing it to the harmful picker tapped an
	// opponent's creature instead (tape g33 #1765, #1773).
	if body == "him" || body == "her" {
		if src == nil {
			return false
		}
		return apply(src)
	}
	if f, ok := r179PronounFilter(body); ok {
		f.Quantifier = "n"
		f.Count = gameast.NumInt(1)
		f.Targeted = true
		targets := PickTargetHarmful(gs, src, f)
		targets = preferTapState(gs, src, f, targets, false)
		for _, t := range targets {
			if t.Kind == TargetKindPermanent && t.Permanent != nil {
				return apply(t.Permanent)
			}
		}
		return false
	}

	sub, ok := parseR179Subject(body)
	if !ok {
		return false
	}
	mutated := false
	for _, p := range r179Candidates(gs, src, sub, true) {
		if apply(p) {
			mutated = true
		}
	}
	return mutated
}

// r179HasUnhandledConjunction reports whether a noun phrase carries a second
// instruction this file does not execute ("… and remove all counters from
// it", "… , then proliferate", "… and remove it from combat").
func r179HasUnhandledConjunction(body string) bool {
	for _, marker := range []string{" and ", ", then ", ". ", " then ", " unless "} {
		if strings.Contains(body, marker) {
			// "artifacts, creatures, and/or lands" is a type list, not a
			// second instruction.
			if marker == " and " && strings.Contains(body, "and/or") {
				continue
			}
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// untap
// ---------------------------------------------------------------------------

func r179Untap(gs *GameState, src *Permanent, body string) bool {
	if r179HasUnhandledConjunction(body) {
		return false
	}
	if p := r179Self(src, body); p != nil {
		return UntapPermanent(gs, p, "residual_removal_r179")
	}
	if p := r179Attached(src, body); p != nil {
		return UntapPermanent(gs, p, "residual_removal_r179")
	}
	switch body {
	case "it", "the creature", "him", "her":
		// Untap is beneficial; in a trigger tail the antecedent is the
		// controller's own permanent, and the only one this residual can name
		// is the source.
		return UntapPermanent(gs, src, "residual_removal_r179")
	}

	sub, ok := parseR179Subject(body)
	if !ok {
		return false
	}
	// Beneficial default: an unqualified untap subject is the controller's
	// own board, not the table's.
	if sub.control == 0 {
		for i := range sub.filters {
			sub.filters[i].YouControl = true
		}
		sub.control = 1
	}
	mutated := false
	for _, p := range r179Candidates(gs, src, sub, false) {
		if UntapPermanent(gs, p, "residual_removal_r179") {
			mutated = true
		}
	}
	return mutated
}

// ---------------------------------------------------------------------------
// counter target spell
// ---------------------------------------------------------------------------

// r179CounterSpell handles "counter target <spell filter>" by delegating to
// ResolveCounterSpellGeneric (counter_resolve.go), which handles
// can't-be-countered and the "unless pay" rider.
//
// "instant or sorcery spell" is run as the union of two single-type filters
// rather than one compound base, because matchesCounterFilter has no
// "instant_or_sorcery_spell" case and would fall through to its
// counter-anything default.
func r179CounterSpell(gs *GameState, src *Permanent, body string) bool {
	seat := controllerSeat(src)
	var bases []string
	switch body {
	case "spell":
		bases = []string{"spell"}
	case "instant spell":
		bases = []string{"instant"}
	case "sorcery spell":
		bases = []string{"sorcery"}
	case "instant or sorcery spell", "sorcery or instant spell":
		bases = []string{"instant", "sorcery"}
	case "creature spell":
		bases = []string{"creature"}
	case "noncreature spell":
		bases = []string{"spell"}
	default:
		return false
	}
	f := gameast.Filter{Targeted: true}
	if body == "noncreature spell" {
		f.Extra = []string{"noncreature"}
	}
	for _, b := range bases {
		f.Base = b
		if ResolveCounterSpellGeneric(gs, seat, &gameast.CounterSpell{Target: f}) {
			return true
		}
	}
	return false
}
