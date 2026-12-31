package gameengine

// residual_ptkeyword_r179.go — power/toughness modification and keyword
// granting for the raw-text residual matcher.
//
// resolveResidualByText is the text matcher that four raw-text AST
// Modification kinds route into (parsed_effect_residual, parsed_tail,
// untyped_effect, if_intervening_tail). Of 10,393 nodes routed in, only
// 470 reach an arm that mutates state. This file covers the P/T-and-
// keyword family of the remainder: "+N/+N until end of turn", "gets
// -N/-N", "enchanted/equipped creature gets ...", mass anthems, and the
// conditional keyword grants the existing until-EOT grant handler
// (mod_tail_grant_keyword_eot_r63.go) does not reach.
//
// WHERE THE P/T ACTUALLY LANDS
//
// Two channels, both inside the §613 layer system, chosen by duration:
//
//   until end of turn → Permanent.Modifications (the proven bloodrush
//     channel, keywords_bloodrush.go:281). This is NOT a write to base
//     P/T: applyCounters reads perm.Modifications at layers.go:950 as
//     part of the §613.4c post-layer pass, and ScanExpiredDurations
//     reaps Duration=="until_end_of_turn" entries at the cleanup step
//     (phases.go:418-429). It is also the semantically correct channel
//     for a one-shot mass pump: the set of affected creatures is locked
//     at resolution, so a creature entering later is not buffed — which
//     a predicate-based ContinuousEffect would get wrong.
//
//   no duration (a static on an attachment, or a conditional self-grant)
//     → a registered ContinuousEffect with DurationUntilSourceLeaves and
//     a live predicate, the registerAnthemPT / registerKeywordGrant
//     house pattern (scaffold_attachment_buff_r63.go).
//
// Keywords granted until end of turn go on Permanent.GrantedAbilities,
// which foldGrantedAbilities folds into the characteristics baseline
// (layers.go:380) — so gs.HasKeywordOf sees them — and which the cleanup
// step clears wholesale (phases.go:450). Keywords granted by a static go
// through a layer-6 ContinuousEffect.
//
// WHAT IS DELIBERATELY REFUSED (returns false, stays on the census)
//
// Returning true without mutating is the exact bug class this work
// exists to remove, so every wording this file recognizes but cannot
// execute returns false rather than logging a reassuring event:
//
//   - any X-valued delta ("+x/+x", "-x/-0") and any "where x is" /
//     "for each" scaling — the count is not derivable here;
//   - "instead" / "unless" / "may" / "your choice" — a replacement, a
//     cost, or a choice nobody is here to make;
//   - "counter" (enters-with / put-a-counter is a different primitive),
//     "becomes"/"is a <type>" (layer 4), "loses all abilities" (layer 6
//     strip), and any inline quoted granted ability;
//   - a durationless MASS or TARGET effect. The matcher cannot tell a
//     static ability's tail from a resolving one-shot at this call site,
//     and registering a permanent-duration effect from a synthetic
//     resolution Permanent would produce an effect that never expires —
//     strictly worse than one that never applies. Only the two shapes
//     whose source is provably a real battlefield permanent (an
//     attachment with AttachedTo set, and a self-referential "this
//     creature has <kw> as long as <cond>") take the static path.
//   until your next turn → a registered ContinuousEffect with
//     DurationUntilYourNextTurn over a SNAPSHOT of the affected
//     permanents. Permanent.Modifications cannot carry this duration:
//     the cleanup sweep reaps only "until_end_of_turn"/"end_of_turn"
//     entries (phases.go:418-429), so a Modification tagged
//     "until_your_next_turn" would never be removed. The
//     ContinuousEffect channel does support it — durationExpiresNow
//     expires DurationUntilYourNextTurn at the untap step of a strictly
//     later turn of the effect's controller (phases.go:564-565).
//   - compound "as long as" gates containing " and " / " or ", refused
//     by reparseRawCondition rather than guessed (r178's boundary).

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// ---------------------------------------------------------------------------
// Parsing — pure, no GameState. Separated so coverage over the real corpus
// is measurable in a test without standing up a board per text.
// ---------------------------------------------------------------------------

type ptkwDuration int

const (
	ptkwDurStatic ptkwDuration = iota
	ptkwDurEOT
	ptkwDurYourNextTurn
)

type ptkwSubjectKind int

const (
	ptkwNone        ptkwSubjectKind = iota
	ptkwSelf                        // "this creature", "~"
	ptkwSingleOwn                   // "target creature you control", "another target creature"
	ptkwSingleOpp                   // "target creature an opponent controls"
	ptkwSingleAmbig                 // "target creature", "that creature", "it"
	ptkwMassOwn                     // "creatures you control", "each creature you control"
	ptkwMassOpp                     // "creatures your opponents control", "creatures you don't control"
	ptkwMassAll                     // "all creatures", "each creature", "creatures"
	ptkwAttached                    // "enchanted creature", "equipped creature"
)

// ptkwPlan is a fully-decomposed clause. Every field is executable; a
// clause that cannot be decomposed this far is refused, not approximated.
type ptkwPlan struct {
	Subject     ptkwSubjectKind
	ExcludeSelf bool   // "other creatures you control"
	FilterKw    string // "creatures you control with flying" → "flying"
	FilterColor string // "red creatures" → "red"
	// FilterNotType: "all non-Zombie creatures" → "zombie" (Noxious
	// Ghoul; tape r10 g904 left the sweep unresolved).
	FilterNotType string
	Pow, Tough  int
	HasPT       bool
	// XPhrase is the "where x is <count>" source for an X-valued delta.
	// XPow / XTough mark which side scales with X and with which sign.
	XPhrase      string
	XPow, XTough int
	// XFromCast: X is the announced X of the resolving spell or ability
	// (gs.Flags["x"], bound by ResolveStackTop / resolveActivatedAbility).
	XFromCast bool
	Keywords     []string
	Dur          ptkwDuration
	Condition    string // the raw text after "as long as"; "" when none
	// UpTo is N for "[up to] N target creatures [each] get ..." (#1191):
	// the single-target subject applies to up to N creatures. 0 = one.
	UpTo int
}

var (
	// "until end of turn, <clause>" and "<clause> until end of turn".
	rePTKWLeadEOT  = regexp.MustCompile(`(?i)^until end of turn,\s+`)
	rePTKWTrailEOT = regexp.MustCompile(`(?i)\s+until end of turn\b`)

	// "until your next turn" — a genuinely longer duration, carried on a
	// ContinuousEffect rather than a Modification (see the file header).
	rePTKWLeadNext  = regexp.MustCompile(`(?i)^until your next turn,\s+`)
	rePTKWTrailNext = regexp.MustCompile(`(?i)\s+until your next turn\b`)

	// Activation-restriction boilerplate the parser leaves glued to the
	// effect text; it is not an effect, so it is stripped, not refused.
	rePTKWActivateOnly = regexp.MustCompile(`(?i)[.,]?\s*activate only (?:as a sorcery|once each turn)[.,]?"?\s*$`)

	// "<subject> gets|get +N/+M<tail>" — N is a literal or "x".
	rePTKWDelta = regexp.MustCompile(`(?i)^(.+?)\s+(?:gets|get)\s+([+-](?:\d+|x))/([+-](?:\d+|x))(.*)$`)

	// The reverse clause order: "<subject> gains <kw> and gets +N/+M".
	rePTKWGrantThenDelta = regexp.MustCompile(`(?i)^(.+?)\s+(?:gains?|gain)\s+([a-z, ]+?)\s+and\s+(?:gets|get)\s+([+-](?:\d+|x))/([+-](?:\d+|x))$`)

	// "..., where x is <count>" — the X definition, stripped before the
	// refusal scan and resolved through parseSelfCalcCount.
	rePTKWWhereX = regexp.MustCompile(`(?i)[,;]?\s*where x is\s+(.+?)\s*$`)

	// The only tail a P/T clause may carry: a keyword grant.
	rePTKWTailGrant = regexp.MustCompile(`(?i)^and\s+(?:gains?|has|have)\s+([a-z, ]+)$`)

	// Keyword-only grant, used for the conditional static arm.
	rePTKWGrantOnly = regexp.MustCompile(`(?i)^(.+?)\s+(?:gains?|has|have)\s+([a-z, ]+)$`)

	// "<clause> as long as <condition>".
	rePTKWAsLongAs = regexp.MustCompile(`(?i)^(.+?)\s+as long as\s+(.+)$`)

	// Trailing " with <keyword>" subject filter.
	rePTKWWithKw = regexp.MustCompile(`(?i)^(.+?)\s+with\s+([a-z ]+)$`)

	// "up to two target creatures each" / "two target creatures you
	// control each" (#1191) — the count and the singular subject it
	// distributes over.
	rePTKWNonType = regexp.MustCompile(`(?i)^((?:all|each) (?:other )?)non-([a-z]+) (creatures?\b.*)$`)
	rePTKWUpToN = regexp.MustCompile(`(?i)^(?:up to )?(two|three|four|five) (target (?:attacking )?creatures?(?: you control| an opponent controls| you don't control)?)(?: each)?$`)
)

// ptkwRefusals are substrings that make a clause inexecutable here. Each
// one is a primitive this file does not own; matching one returns false so
// the node stays visible on the telemetry census.
var ptkwRefusals = []string{
	"\"", "for each", "perpetually", "instead", "unless",
	" may ", "your choice", "twice", "additional", "counter", "becomes",
	"become ", " enters", "loses all abilities", "and/or", " fight",
	"whenever", "at the beginning", "equal to", "devotion", "plus the",
	"for as long as", " x ",
}

// parsePTKeywordClause decomposes a residual text into an executable plan.
// ok is false for anything it cannot execute exactly.
func parsePTKeywordClause(raw string) (ptkwPlan, bool) {
	var plan ptkwPlan
	s := strings.ToLower(strings.TrimSpace(raw))
	s = rePTKWActivateOnly.ReplaceAllString(s, "")
	s = strings.TrimSpace(strings.TrimRight(s, ". "))
	if s == "" {
		return plan, false
	}

	// Duration, from either position. A clause naming two different
	// durations is not one this file models.
	seen := 0
	for _, d := range []struct {
		lead, trail *regexp.Regexp
		dur         ptkwDuration
	}{
		{rePTKWLeadEOT, rePTKWTrailEOT, ptkwDurEOT},
		{rePTKWLeadNext, rePTKWTrailNext, ptkwDurYourNextTurn},
	} {
		hit := false
		if loc := d.lead.FindStringIndex(s); loc != nil {
			hit = true
			s = strings.TrimSpace(s[loc[1]:])
		}
		if loc := d.trail.FindStringIndex(s); loc != nil {
			hit = true
			s = strings.TrimSpace(s[:loc[0]] + s[loc[1]:])
		}
		if hit {
			seen++
			plan.Dur = d.dur
		}
	}
	if seen > 1 {
		return plan, false
	}

	// The X definition, pulled out before the refusal scan (which rejects
	// a bare " x ") so an X-valued delta is resolvable rather than refused
	// on its own explanatory clause.
	if m := rePTKWWhereX.FindStringSubmatchIndex(s); m != nil {
		plan.XPhrase = strings.TrimSpace(s[m[2]:m[3]])
		s = strings.TrimSpace(strings.TrimRight(s[:m[0]], ", "))
	}

	for _, bad := range ptkwRefusals {
		if strings.Contains(s, bad) {
			return plan, false
		}
	}
	// " if " as a word (not "if able", which the tail regex rejects anyway).
	if strings.HasPrefix(s, "if ") || strings.Contains(s, " if ") {
		return plan, false
	}

	// Conditional gate. Only legal on the durationless static arm: a
	// one-shot "until end of turn" effect with an "as long as" rider is a
	// shape this file does not model.
	if m := rePTKWAsLongAs.FindStringSubmatch(s); m != nil {
		if plan.Dur != ptkwDurStatic {
			return plan, false
		}
		plan.Condition = strings.TrimSpace(m[2])
		s = strings.TrimSpace(m[1])
	}

	var subject string
	// "<subject> gains <kw> and gets +N/+M" is tried first: the lazy
	// subject of rePTKWDelta would otherwise swallow "... gains trample
	// and" and the subject would never classify (Summon: Titan III,
	// tape r8 g703 #565-#566: saga_chapter_generic resolved=false).
	if m := rePTKWGrantThenDelta.FindStringSubmatch(s); m != nil {
		subject = strings.TrimSpace(m[1])
		plan.HasPT = true
		plan.Keywords = parseGrantableKeywords(m[2])
		if len(plan.Keywords) == 0 {
			return plan, false
		}
		if !parsePTKWDelta(&plan, m[3], m[4]) {
			return plan, false
		}
	} else if m := rePTKWDelta.FindStringSubmatch(s); m != nil {
		subject = strings.TrimSpace(m[1])
		plan.HasPT = true
		if !parsePTKWDelta(&plan, m[2], m[3]) {
			return plan, false
		}
		if tail := strings.TrimSpace(m[4]); tail != "" {
			tm := rePTKWTailGrant.FindStringSubmatch(tail)
			if tm == nil {
				return plan, false
			}
			plan.Keywords = parseGrantableKeywords(tm[1])
			// A grant clause whose keywords are all outside the
			// whitelist (protection from X, ward) is only half
			// executable — refuse rather than apply the P/T alone.
			if len(plan.Keywords) == 0 {
				return plan, false
			}
		}
	} else if plan.Condition != "" {
		// Keyword-only grant. Unconditional until-EOT keyword grants are
		// mod_tail_grant_keyword_eot_r63.go's family, so only the gated
		// static shape is claimed here.
		m := rePTKWGrantOnly.FindStringSubmatch(s)
		if m == nil {
			return plan, false
		}
		subject = strings.TrimSpace(m[1])
		plan.Keywords = parseGrantableKeywords(m[2])
		if len(plan.Keywords) == 0 {
			return plan, false
		}
	} else {
		return plan, false
	}

	// An X-valued delta needs a count this engine can actually resolve; an
	// unrecognized count phrase is refused, not read as zero.
	if plan.XPow != 0 || plan.XTough != 0 {
		switch {
		case plan.XPhrase == "" && plan.Dur != ptkwDurStatic:
			// A one-shot "-x/-x until end of turn" with no "where x is":
			// X is the value announced for the resolving spell or ability
			// (CR 107.3a/107.3m) — Toxic Deluge, Hatred. Checked at
			// execution: nothing resolving with an X refuses.
			plan.XFromCast = true
		case plan.XPhrase == "":
			return plan, false
		default:
			if _, ok := parseSelfCalcCount(plan.XPhrase); !ok {
				return plan, false
			}
		}
	} else if plan.XPhrase != "" {
		// "where x is ..." with no X in the delta: the X belongs to some
		// other part of the clause this file does not model.
		return plan, false
	}

	if m := rePTKWNonType.FindStringSubmatch(strings.TrimSpace(subject)); m != nil {
		plan.FilterNotType = strings.ToLower(m[2])
		subject = m[1] + m[3]
	}
	if m := rePTKWUpToN.FindStringSubmatch(strings.TrimSpace(subject)); m != nil {
		n, ok := wordToInt(m[1])
		if !ok {
			return plan, false
		}
		plan.UpTo = n
		subject = strings.Replace(strings.ToLower(m[2]), "creatures", "creature", 1)
	}
	plan.Subject, plan.ExcludeSelf, plan.FilterKw, plan.FilterColor = classifyPTKWSubject(subject)
	if plan.Subject == ptkwNone {
		return plan, false
	}
	if plan.UpTo > 1 {
		switch plan.Subject {
		case ptkwSingleOwn, ptkwSingleOpp, ptkwSingleAmbig:
		default:
			return plan, false
		}
	}
	// A durationless effect may only come from a source this matcher can
	// prove is a real battlefield permanent (checked at execution by
	// ptkwOnBattlefield) — and only for subject shapes that are statics by
	// construction. A durationless P/T modification of a SET of creatures
	// is always a static ability: a one-shot has to state its duration, so
	// there is no one-shot reading of "all creatures get -1/-1" to get
	// wrong. A durationless SINGLE-TARGET clause has no such guarantee
	// ("target creature gets +1/+0" is a pump whose duration the parser
	// dropped), so those stay refused.
	if plan.Dur == ptkwDurStatic {
		switch plan.Subject {
		case ptkwAttached, ptkwSelf, ptkwMassOwn, ptkwMassOpp, ptkwMassAll:
		default:
			return plan, false
		}
	}
	// A conditional gate is only modelled for the self arm.
	if plan.Condition != "" && plan.Subject != ptkwSelf {
		return plan, false
	}
	return plan, true
}

// parsePTKWDelta fills the plan's P/T fields from the two matched delta
// tokens, each either a signed literal or a signed "x".
func parsePTKWDelta(plan *ptkwPlan, pow, tough string) bool {
	set := func(tok string, lit *int, xmul *int) bool {
		sign := 1
		switch {
		case strings.HasPrefix(tok, "-"):
			sign = -1
		case strings.HasPrefix(tok, "+"):
		default:
			return false
		}
		body := tok[1:]
		if body == "x" {
			*xmul = sign
			return true
		}
		n := 0
		if _, err := fmt.Sscanf(body, "%d", &n); err != nil {
			return false
		}
		*lit = sign * n
		return true
	}
	if !set(pow, &plan.Pow, &plan.XPow) {
		return false
	}
	return set(tough, &plan.Tough, &plan.XTough)
}

// ptkwResolveDelta returns the concrete delta for a plan, folding in the
// X count resolved at execution time (CR: X is locked when the effect
// resolves, which is exactly when this runs).
func ptkwResolveDelta(gs *GameState, src *Permanent, plan ptkwPlan) (int, int) {
	pow, tough := plan.Pow, plan.Tough
	if plan.XPow != 0 || plan.XTough != 0 {
		n := 0
		if plan.XFromCast {
			n = max(0, gs.Flags["x"])
		} else if fn, ok := parseSelfCalcCount(plan.XPhrase); ok {
			if n = fn(gs, src); n < 0 {
				n = 0
			}
		}
		pow += plan.XPow * n
		tough += plan.XTough * n
	}
	return pow, tough
}

// ptkwSubjects maps an exact subject phrase to its resolution kind. Exact
// matching (after a small, enumerated set of prefix/suffix strips) is
// deliberate: a fuzzy subject match is how an effect lands on the wrong
// permanents, which is worse than not landing at all.
var ptkwSubjects = map[string]ptkwSubjectKind{
	"this creature": ptkwSelf,
	"~":             ptkwSelf,

	"target creature you control":           ptkwSingleOwn,
	"another target creature you control":   ptkwSingleOwn,
	"target attacking creature":             ptkwSingleOwn,
	"another target attacking creature":     ptkwSingleOwn,
	"target creature you control attacking": ptkwSingleOwn,

	"target creature an opponent controls":      ptkwSingleOpp,
	"target creature you don't control":         ptkwSingleOpp,
	"target creature defending player controls": ptkwSingleOpp,

	"target creature":  ptkwSingleAmbig,
	"that creature":    ptkwSingleAmbig,
	"it":               ptkwSingleAmbig,
	"another creature": ptkwSingleAmbig,
	// "another target creature gets +3/+3 and gains trample" (Wose
	// Pathfinder): any creature but the source.
	"another target creature": ptkwSingleAmbig,

	"creatures you control":        ptkwMassOwn,
	"creature you control":         ptkwMassOwn,
	"creatures your team controls": ptkwMassOwn,

	"creatures your opponents control":    ptkwMassOpp,
	"creature your opponents control":     ptkwMassOpp,
	"creatures you don't control":         ptkwMassOpp,
	"creatures defending player controls": ptkwMassOpp,

	"creatures": ptkwMassAll,
	"creature":  ptkwMassAll,

	"enchanted creature": ptkwAttached,
	"equipped creature":  ptkwAttached,
}

// ptkwColors are the colour words usable as a mass-subject filter.
var ptkwColors = map[string]bool{
	"white": true, "blue": true, "black": true, "red": true, "green": true,
}

// classifyPTKWSubject resolves a subject phrase to a kind plus its
// modifiers. Returns ptkwNone when the phrase is not one of the
// enumerated shapes.
func classifyPTKWSubject(sub string) (kind ptkwSubjectKind, excludeSelf bool, filterKw, filterColor string) {
	sub = strings.TrimSpace(sub)

	// "other creatures you control" — excludes the source.
	if rest := strings.TrimPrefix(sub, "other "); rest != sub {
		excludeSelf = true
		sub = strings.TrimSpace(rest)
	}

	// Distributive / count prefixes. "each"/"all"/"any number of" force a
	// singular noun phrase to be read as a mass subject.
	forceMass := false
	for _, pfx := range []string{"each other ", "each ", "all other ", "all ", "any number of "} {
		if rest := strings.TrimPrefix(sub, pfx); rest != sub {
			if strings.HasPrefix(pfx, "each other") || strings.HasPrefix(pfx, "all other") {
				excludeSelf = true
			}
			forceMass = true
			sub = strings.TrimSpace(rest)
			break
		}
	}
	for _, pfx := range []string{"up to one ", "up to two ", "up to three "} {
		if rest := strings.TrimPrefix(sub, pfx); rest != sub {
			sub = strings.TrimSpace(rest)
			break
		}
	}

	// Trailing " with <keyword>" filter.
	if m := rePTKWWithKw.FindStringSubmatch(sub); m != nil {
		kw := strings.TrimSpace(m[2])
		if !grantableKeywords[kw] {
			return ptkwNone, false, "", ""
		}
		filterKw = kw
		sub = strings.TrimSpace(m[1])
	}

	// Leading colour word on a mass subject ("red creatures").
	for c := range ptkwColors {
		if rest := strings.TrimPrefix(sub, c+" "); rest != sub {
			filterColor = c
			sub = strings.TrimSpace(rest)
			break
		}
	}

	k, ok := ptkwSubjects[sub]
	if !ok {
		return ptkwNone, false, "", ""
	}
	// "another target creature you control" / "another creature" never
	// picks the source (Summon: Titan pumped itself).
	if strings.HasPrefix(sub, "another ") {
		excludeSelf = true
	}
	if forceMass {
		switch k {
		case ptkwSelf, ptkwSingleOwn, ptkwSingleOpp, ptkwSingleAmbig, ptkwAttached:
			// "each this creature" is not a thing; refuse rather than guess.
			return ptkwNone, false, "", ""
		}
	}
	// A colour or keyword filter only makes sense on a set.
	if (filterColor != "" || filterKw != "") && (k == ptkwSelf || k == ptkwAttached) {
		return ptkwNone, false, "", ""
	}
	return k, excludeSelf, filterKw, filterColor
}

// ---------------------------------------------------------------------------
// Execution
// ---------------------------------------------------------------------------

// resolvePTKeywordResidual recognizes the P/T-modification and
// keyword-granting residual family and executes it. It returns true only
// when game state was actually mutated.
func resolvePTKeywordResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || src == nil || src.Card == nil {
		return false
	}
	plan, ok := parsePTKeywordClause(raw)
	if !ok {
		return false
	}
	if plan.XFromCast {
		if _, bound := gs.Flags["x"]; !bound {
			return false // no spell or ability with an X is resolving
		}
	}
	switch plan.Dur {
	case ptkwDurEOT:
		return applyPTKWUntilEOT(gs, src, plan, raw)
	case ptkwDurYourNextTurn:
		return applyPTKWUntilYourNextTurn(gs, src, plan, raw)
	}
	return applyPTKWStatic(gs, src, plan, raw)
}

// applyPTKWUntilEOT writes the delta into Permanent.Modifications (read by
// the §613.4c post-pass, reaped at cleanup) and the keywords into
// GrantedAbilities (folded into the characteristics baseline, cleared at
// cleanup).
func applyPTKWUntilEOT(gs *GameState, src *Permanent, plan ptkwPlan, raw string) bool {
	targets := resolvePTKWTargets(gs, src, plan)
	if len(targets) == 0 {
		return false
	}
	pow, tough := ptkwResolveDelta(gs, src, plan)
	mutated := false
	for _, p := range targets {
		if plan.HasPT && (pow != 0 || tough != 0) {
			p.Modifications = append(p.Modifications, Modification{
				Power:     pow,
				Toughness: tough,
				Duration:  "until_end_of_turn",
				Timestamp: gs.NextTimestamp(),
			})
			mutated = true
		}
		for _, kw := range plan.Keywords {
			if permHasGranted(p, kw) {
				continue
			}
			p.GrantedAbilities = append(p.GrantedAbilities, kw)
			mutated = true
		}
	}
	if !mutated {
		return false
	}
	gs.InvalidateCharacteristicsCache()
	gs.LogEvent(Event{
		Kind:   "pt_keyword_residual_eot",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Amount: len(targets),
		Details: map[string]interface{}{
			"power":     pow,
			"toughness": tough,
			"keywords":  plan.Keywords,
			"targets":   len(targets),
			"text":      raw,
		},
	})
	return true
}

// applyPTKWStatic registers §613 continuous effects for the two shapes
// whose source is provably a live battlefield permanent: an attachment's
// buff clause, and a gated self keyword grant.
func applyPTKWStatic(gs *GameState, src *Permanent, plan ptkwPlan, raw string) bool {
	if !ptkwOnBattlefield(gs, src) {
		return false
	}
	// The predicate runs inside applyLayer, thirteen times per
	// GetEffectiveCharacteristics and thousands of times per game, so it
	// does only pointer and seat comparisons. Anything that would need the
	// effective characteristics (creature-ness, colour, keyword filter) is
	// evaluated in the ApplyFn against the IN-PROGRESS chars instead —
	// both because that is cheap and because calling
	// GetEffectiveCharacteristics from a predicate would re-enter the
	// layer computation that is already running.
	self := src
	seat := src.Controller
	var pred func(*GameState, *Permanent) bool
	switch plan.Subject {
	case ptkwAttached:
		if src.AttachedTo == nil {
			return false
		}
		pred = func(_ *GameState, t *Permanent) bool {
			return self.AttachedTo != nil && t == self.AttachedTo
		}
	case ptkwSelf:
		pred = func(_ *GameState, t *Permanent) bool { return t == self }
	case ptkwMassOwn:
		excl := plan.ExcludeSelf
		pred = func(_ *GameState, t *Permanent) bool {
			return t != nil && t.Controller == seat && !(excl && t == self)
		}
	case ptkwMassOpp:
		pred = func(_ *GameState, t *Permanent) bool {
			return t != nil && t.Controller != seat
		}
	case ptkwMassAll:
		excl := plan.ExcludeSelf
		pred = func(_ *GameState, t *Permanent) bool {
			return t != nil && !(excl && t == self)
		}
	default:
		return false
	}
	// Colour / keyword subject filters, read off the in-progress chars so a
	// layer-4 colour change or a layer-6 keyword grant feeds them (§613
	// ordering puts both before layer 7c).
	wantColor, wantKw := plan.FilterColor, plan.FilterKw
	charsPass := func(chars *Characteristics) bool {
		if !charsHaveType(chars.Types, "creature") {
			return false
		}
		if wantColor != "" && !charsHaveColor(chars, wantColor) {
			return false
		}
		if plan.FilterNotType != "" && charsHaveType(chars.Types, plan.FilterNotType) {
			return false
		}
		if wantKw != "" && !charsHaveKeyword(chars, wantKw) {
			return false
		}
		return true
	}

	// Gate. r178 refuses compound gates rather than guessing; honour that
	// boundary by refusing the whole clause when the gate is unanswerable.
	var gate *gameast.Condition
	if plan.Condition != "" {
		gate = ptkwGate(plan.Condition)
		if gate == nil {
			return false
		}
	}

	key := ptkwHandlerKey(raw)
	registered := 0
	if plan.HasPT && (plan.Pow != 0 || plan.Tough != 0 || plan.XPow != 0 || plan.XTough != 0) {
		// An X-valued static recomputes its count on every layer pass —
		// the count is a live characteristic, not a resolution snapshot.
		live := plan
		holder := src
		before := len(gs.ContinuousEffects)
		gs.RegisterContinuousEffect(&ContinuousEffect{
			Layer:           LayerPT,
			Sublayer:        "c",
			Duration:        DurationUntilSourceLeaves,
			Timestamp:       src.Timestamp,
			SourcePerm:      src,
			SourceCardName:  src.Card.DisplayName(),
			ControllerSeat:  src.Controller,
			HandlerID:       "r179-pt-" + key,
			StaticCondition: gate,
			Predicate:       pred,
			ApplyFn: func(g *GameState, _ *Permanent, chars *Characteristics) {
				if !charsPass(chars) {
					return
				}
				dp, dt := ptkwResolveDelta(g, holder, live)
				chars.Power += dp
				chars.Toughness += dt
			},
		})
		if len(gs.ContinuousEffects) > before {
			registered++
		}
	}
	for _, kw := range plan.Keywords {
		keyword := kw
		before := len(gs.ContinuousEffects)
		gs.RegisterContinuousEffect(&ContinuousEffect{
			Layer:           LayerAbility,
			Duration:        DurationUntilSourceLeaves,
			Timestamp:       src.Timestamp,
			SourcePerm:      src,
			SourceCardName:  src.Card.DisplayName(),
			ControllerSeat:  src.Controller,
			HandlerID:       "r179-kw-" + keyword + "-" + key,
			StaticCondition: gate,
			Predicate:       pred,
			ApplyFn: func(_ *GameState, _ *Permanent, chars *Characteristics) {
				if !charsPass(chars) {
					return
				}
				for _, existing := range chars.Keywords {
					if strings.EqualFold(existing, keyword) {
						return
					}
				}
				chars.Keywords = append(chars.Keywords, keyword)
			},
		})
		if len(gs.ContinuousEffects) > before {
			registered++
		}
	}
	if registered == 0 {
		// Already registered on an earlier pass — idempotent, and nothing
		// changed on this call, so claiming a mutation would be a lie.
		return false
	}
	gs.InvalidateCharacteristicsCache()
	gs.LogEvent(Event{
		Kind:   "pt_keyword_residual_static",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Amount: registered,
		Details: map[string]interface{}{
			"power":     plan.Pow,
			"toughness": plan.Tough,
			"x":         plan.XPhrase,
			"keywords":  plan.Keywords,
			"gated":     gate != nil,
			"text":      raw,
		},
	})
	return true
}

// ptkwHandlerKey builds a stable per-(source, text) HandlerID suffix so a
// re-resolution of the same static is idempotent, while two different
// clauses on one card do not collapse into each other — the failure mode
// registerAnthemPT's "ast-self-buff" key has today.
func ptkwHandlerKey(raw string) string {
	var h uint64 = 1469598103934665603
	for i := 0; i < len(raw); i++ {
		h ^= uint64(raw[i])
		h *= 1099511628211
	}
	return fmt.Sprintf("%x", h)
}

func ptkwOnBattlefield(gs *GameState, p *Permanent) bool {
	if gs == nil || p == nil {
		return false
	}
	for _, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		for _, q := range seat.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}

// resolvePTKWTargets maps a plan's subject to the permanents it affects.
func resolvePTKWTargets(gs *GameState, src *Permanent, plan ptkwPlan) []*Permanent {
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) {
		return nil
	}
	switch plan.Subject {
	case ptkwSelf:
		if !gs.IsCreatureOf(src) || src.PhasedOut {
			return nil
		}
		return []*Permanent{src}

	case ptkwAttached:
		if src.AttachedTo == nil || !gs.IsCreatureOf(src.AttachedTo) {
			return nil
		}
		return []*Permanent{src.AttachedTo}

	case ptkwSingleOwn:
		return ptkwBestCreatures(gs, src, plan, false)
	case ptkwSingleOpp:
		return ptkwBestCreatures(gs, src, plan, true)
	case ptkwSingleAmbig:
		// A pump goes to the controller's own board; a debuff goes to an
		// opponent's. Every "target creature" wording in this family is
		// one or the other, and the sign is the only signal available.
		opp := plan.Pow < 0 || plan.Tough < 0
		return ptkwBestCreatures(gs, src, plan, opp)

	case ptkwMassOwn:
		return ptkwMassCreatures(gs, src, plan, func(c int) bool { return c == seat })
	case ptkwMassOpp:
		return ptkwMassCreatures(gs, src, plan, func(c int) bool { return c != seat })
	case ptkwMassAll:
		return ptkwMassCreatures(gs, src, plan, func(int) bool { return true })
	}
	return nil
}

// ptkwMassCreatures collects every creature whose controller passes
// seatOK and which satisfies the plan's colour / keyword filters.
func ptkwMassCreatures(gs *GameState, src *Permanent, plan ptkwPlan,
	seatOK func(int) bool) []*Permanent {
	var out []*Permanent
	for _, seat := range gs.Seats {
		if seat == nil || !seatOK(seat.Idx) {
			continue
		}
		for _, p := range seat.Battlefield {
			if !ptkwEligible(gs, src, p, plan) {
				continue
			}
			out = append(out, p)
		}
	}
	return out
}

// ptkwBestCreature picks the highest-power eligible creature on the
// controller's board (opponent == false) or on an opponent's.
// ptkwBestCreatures returns the single best target, or for "up to N
// target creatures" (plan.UpTo) the N highest-power eligible creatures,
// distinct (a creature can't be chosen twice as a target, CR 115.3).
func ptkwBestCreatures(gs *GameState, src *Permanent, plan ptkwPlan, opponent bool) []*Permanent {
	n := plan.UpTo
	if n < 1 {
		n = 1
	}
	var out []*Permanent
	chosen := map[*Permanent]bool{}
	for len(out) < n {
		p := ptkwBestCreatureExcluding(gs, src, plan, opponent, chosen)
		if p == nil {
			break
		}
		chosen[p] = true
		out = append(out, p)
	}
	return out
}

func ptkwBestCreature(gs *GameState, src *Permanent, plan ptkwPlan, opponent bool) *Permanent {
	return ptkwBestCreatureExcluding(gs, src, plan, opponent, nil)
}

func ptkwBestCreatureExcluding(gs *GameState, src *Permanent, plan ptkwPlan, opponent bool, skip map[*Permanent]bool) *Permanent {
	seat := controllerSeat(src)
	var best *Permanent
	bestPow := -1 << 30
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		if opponent == (s.Idx == seat) {
			continue
		}
		for _, p := range s.Battlefield {
			if !ptkwEligible(gs, src, p, plan) || skip[p] {
				continue
			}
			if pw := gs.PowerOf(p); pw > bestPow {
				bestPow, best = pw, p
			}
		}
	}
	return best
}

func ptkwEligible(gs *GameState, src *Permanent, p *Permanent, plan ptkwPlan) bool {
	if p == nil || p.PhasedOut || !gs.IsCreatureOf(p) {
		return false
	}
	if plan.ExcludeSelf && p == src {
		return false
	}
	if plan.FilterColor != "" && !permHasColor(gs, p, plan.FilterColor) {
		return false
	}
	if plan.FilterNotType != "" && p.Card != nil && cardHasType(p.Card, plan.FilterNotType) {
		return false
	}
	// Layer-aware keyword read: a "creatures you control with flying"
	// filter must see a flying granted by another continuous effect, not
	// only a printed one.
	if plan.FilterKw != "" && !gs.HasKeywordOf(p, plan.FilterKw) {
		return false
	}
	return true
}

// applyPTKWUntilYourNextTurn carries a longer-than-a-turn effect on a
// ContinuousEffect, which is the only channel that supports the duration:
// ScanExpiredDurations reaps a ContinuousEffect whose Duration is
// DurationUntilYourNextTurn at the untap step of a strictly later turn of
// its controller, whereas the Permanent.Modifications sweep only ever
// removes the end-of-turn tag — a Modification with this duration would
// never be reaped at all.
//
// The affected set is SNAPSHOT at resolution, matching the one-shot
// semantics: a creature that enters later is not affected.
func applyPTKWUntilYourNextTurn(gs *GameState, src *Permanent, plan ptkwPlan, raw string) bool {
	targets := resolvePTKWTargets(gs, src, plan)
	if len(targets) == 0 {
		return false
	}
	if !plan.HasPT && len(plan.Keywords) == 0 {
		return false
	}
	affected := make(map[*Permanent]bool, len(targets))
	for _, p := range targets {
		affected[p] = true
	}
	pred := func(_ *GameState, t *Permanent) bool { return affected[t] }

	// Unique per resolution: two casts in one turn must stack, so the key
	// cannot be derived from the text alone.
	key := fmt.Sprintf("r179-next-%s-%d", ptkwHandlerKey(raw), gs.NextTimestamp())
	registered := 0
	snapPow, snapTough := ptkwResolveDelta(gs, src, plan)
	if plan.HasPT && (snapPow != 0 || snapTough != 0) {
		pow, tough := snapPow, snapTough
		gs.RegisterContinuousEffect(&ContinuousEffect{
			Layer:          LayerPT,
			Sublayer:       "c",
			Duration:       DurationUntilYourNextTurn,
			SourcePerm:     nil, // survives the source leaving play
			SourceCardName: sourceName(src),
			ControllerSeat: controllerSeat(src),
			HandlerID:      "pt-" + key,
			Predicate:      pred,
			ApplyFn: func(_ *GameState, _ *Permanent, chars *Characteristics) {
				if !charsHaveType(chars.Types, "creature") {
					return
				}
				chars.Power += pow
				chars.Toughness += tough
			},
		})
		registered++
	}
	for _, kw := range plan.Keywords {
		keyword := kw
		gs.RegisterContinuousEffect(&ContinuousEffect{
			Layer:          LayerAbility,
			Duration:       DurationUntilYourNextTurn,
			SourcePerm:     nil,
			SourceCardName: sourceName(src),
			ControllerSeat: controllerSeat(src),
			HandlerID:      "kw-" + keyword + "-" + key,
			Predicate:      pred,
			ApplyFn: func(_ *GameState, _ *Permanent, chars *Characteristics) {
				if !charsHaveType(chars.Types, "creature") {
					return
				}
				for _, existing := range chars.Keywords {
					if strings.EqualFold(existing, keyword) {
						return
					}
				}
				chars.Keywords = append(chars.Keywords, keyword)
			},
		})
		registered++
	}
	if registered == 0 {
		return false
	}
	gs.InvalidateCharacteristicsCache()
	gs.LogEvent(Event{
		Kind:   "pt_keyword_residual_next_turn",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Amount: len(targets),
		Details: map[string]interface{}{
			"power":     snapPow,
			"toughness": snapTough,
			"keywords":  plan.Keywords,
			"targets":   len(targets),
			"text":      raw,
		},
	})
	return true
}

// ptkwGate turns an "as long as <text>" rider into a structured condition
// the layer gate can answer, or nil when it cannot. nil means refuse the
// whole clause: r178's boundary is that an unanswerable gate is left
// visible rather than guessed at, and a keyword grant whose gate was
// dropped is a fail-open that silently changes combat math.
//
// The second attempt expands the "it's" contraction. parseConditionText's
// self-tapped/untapped arms are anchored on "it is untapped" (conditional_
// parser.go:152-153) while the corpus writes "as long as it's untapped" —
// so the gate for that whole cluster read unanswerable on a contraction,
// not on a semantic gap. Expanding a contraction is not a guess about
// meaning; the arms that already accept "it's" (reYourTurn) are tried
// first on the unexpanded text, so neither form is lost. A one-line fix
// in conditional_parser.go would make this retry unnecessary — see
// NOTES.md; this file edits nothing outside itself.
func ptkwGate(condText string) *gameast.Condition {
	if g := reparseRawCondition(&gameast.Condition{
		Kind: "if", Args: []interface{}{condText},
	}); g != nil {
		return g
	}
	expanded := strings.ReplaceAll(strings.ToLower(condText), "it's ", "it is ")
	if expanded == strings.ToLower(condText) {
		return nil
	}
	return reparseRawCondition(&gameast.Condition{
		Kind: "if", Args: []interface{}{expanded},
	})
}

// charsHaveKeyword reads a keyword off an in-progress characteristics bag,
// covering both surfaces gs.HasKeywordOf consults (the Keywords slice and
// a gameast.Keyword ability). Used by the static subject filters, which
// cannot call gs.HasKeywordOf: that would re-enter the layer computation
// already in progress.
func charsHaveKeyword(chars *Characteristics, kw string) bool {
	if chars == nil {
		return false
	}
	for _, k := range chars.Keywords {
		if strings.EqualFold(strings.TrimSpace(k), kw) {
			return true
		}
	}
	for _, ab := range chars.Abilities {
		if k, ok := ab.(*gameast.Keyword); ok && strings.EqualFold(strings.TrimSpace(k.Name), kw) {
			return true
		}
	}
	return false
}

// charsHaveColor reads a WUBRG colour word off an in-progress bag.
func charsHaveColor(chars *Characteristics, colorWord string) bool {
	letter := map[string]string{"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G"}[colorWord]
	if letter == "" || chars == nil {
		return false
	}
	for _, c := range chars.Colors {
		if strings.EqualFold(c, letter) {
			return true
		}
	}
	return false
}
