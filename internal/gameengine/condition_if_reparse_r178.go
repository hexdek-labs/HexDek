package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// r178 — Thor stores an intervening-if / ETB-if gate as
//
//	Condition{Kind: "if", Args: ["<raw oracle clause>"]}
//
// a shape no arm of evalCondition understands, so every one of them fell
// through to the fail-closed default. The live grinder census on .206 read
// if:984,985 across 272,914 games — ~3.6 dead gates per game, the third
// largest unrecognized kind on the box behind for_each and
// paid_optional_cost. 921 nodes across 888 distinct cards carry the kind in
// the 2026-10-16 AST dataset.
//
// parseConditionText already understands this grammar: it is what
// resolveConditionalEffect uses to decompose "if CONDITION, EFFECT" raw
// text. This file routes the "if" arg through it.
//
// What it deliberately does NOT do is accept the parser's "raw" fallback.
// parseConditionText never returns nil — text it cannot decompose comes back
// as Kind "raw", which evalCondition treats as TRUE for historical reasons.
// Accepting that here would convert 516 of the 921 nodes (500 cards) from
// fail-closed to fail-OPEN in a single commit, silently granting effects
// whose gate nobody has evaluated. That is the exact failure evalCondition's
// own doc comment exists to prevent. A gate we cannot read stays shut, and
// stays counted under its original kind so the burn-down stays comparable
// run to run.

// rawConditionKinds are the Condition kinds whose single Arg is undecomposed
// oracle text rather than structured arguments.
var rawConditionKinds = map[string]bool{
	"if":     true,
	"etb_if": true,
}

// reparseRawCondition returns a structured Condition for a raw-text gate, or
// nil when the text does not map to something evalCondition can answer
// honestly. nil means "leave it unrecognized" — the caller then falls through
// to the fail-closed default and the census.
func reparseRawCondition(c *gameast.Condition) *gameast.Condition {
	if c == nil || !rawConditionKinds[c.Kind] || len(c.Args) == 0 {
		return nil
	}
	txt, ok := c.Args[0].(string)
	if !ok || strings.TrimSpace(txt) == "" {
		return nil
	}
	if isCompoundConditionText(txt) {
		return nil
	}
	inner := parseConditionText(txt)
	if inner == nil || inner.Kind == "raw" || rawConditionKinds[inner.Kind] {
		return nil
	}
	if !conditionIsEvaluable(inner) {
		return nil
	}
	return inner
}

// reNumericComparator is the "N or more / less / fewer / greater" phrasing
// that legitimately contains the word "or" without being a disjunction.
var reNumericComparator = regexp.MustCompile(` or (?:more|less|fewer|greater)\b`)

// isCompoundConditionText reports whether a raw gate joins two clauses.
//
// Most of parseConditionText's whole-clause regexes are anchored at the
// START only — reYourTurn is `^it'?s your turn` with no terminator — so
// they match a PREFIX and silently discard the rest. "as long as it's
// your turn AND you control four or more mountains" parsed as plain
// your_turn: the mountain requirement vanished and the gate read
// satisfied on any turn of yours. That is a fail-open, and it is the
// same shape as the you_control filter rejects, just reached through a
// different arm, so it has to be caught before the arms run rather than
// per-kind afterwards.
//
// Anchoring every regex with $ was the alternative and it is worse: it
// would also reject the harmless trailing tails the corpus is full of
// ("it's the first combat phase OF THE TURN", "a permanent left the
// battlefield UNDER YOUR CONTROL this turn"), which parse correctly
// today. A conjunction is the thing that changes the answer.
func isCompoundConditionText(txt string) bool {
	low := strings.ToLower(txt)
	if strings.Contains(low, " and ") {
		return true
	}
	// Strip the comparator phrasings, then any remaining " or " is a
	// genuine disjunction whose second half nothing would evaluate.
	return strings.Contains(reNumericComparator.ReplaceAllString(low, " "), " or ")
}

// conditionIsEvaluable reports whether a parsed Condition's arguments are
// ones the matching evalCondition arm can actually answer.
//
// This gate exists because the you_control family's filter is free text fed
// to countControlledByType, which understands a type/subtype with an optional
// color prefix and an optional "with power N or greater" suffix — and nothing
// else. A compound filter ("an artifact and an enchantment", "a creature with
// the greatest power among creatures on the battlefield") matches no
// permanent, so you_control reads a confident false and you_dont_control
// reads a confident — and fail-open — true. Both are worse than admitting the
// gate is unread: a false gate is a visible no-op, a true one silently grants.
func conditionIsEvaluable(c *gameast.Condition) bool {
	if c == nil {
		return false
	}
	switch c.Kind {
	case "you_control", "you_dont_control", "you_control_count":
		if len(c.Args) == 0 {
			return true // bare "you control a permanent" — battlefield non-empty
		}
		filter, _ := c.Args[0].(string)
		return controlFilterIsEvaluable(filter)
	case "self_is_type":
		// self_is_type compares against Card.Types and the subtype list.
		// A compound or numeric clause ("~ is your ring-bearer and the
		// ring has tempted you twice", "that creature is 1/1") is not a
		// type and would read false forever.
		if len(c.Args) == 0 {
			return false
		}
		typeName, _ := c.Args[0].(string)
		return controlFilterIsEvaluable(typeName)
	}
	return true
}

// reControlPowerSuffix is countControlledByType's one understood suffix. It
// is stripped before the compound-phrase scan because it legitimately
// contains " or ".
var reControlPowerSuffix = regexp.MustCompile(` with power \d+ or (?:greater|more)$`)

// controlFilterRejects are substrings that mean the filter is a predicate
// countControlledByType cannot express. Each was observed in the corpus.
var controlFilterRejects = []string{
	" or ", " and ", "other than", "named", "same name", "greatest",
	"different", "share", "don't own", "do not own", " each ", "with a ",
	"with an ", "with the ", " than ", "no cards in hand",
	// Modifiers countControlledByType does not read. It strips a color
	// prefix and a "with power N or greater" suffix and nothing else, so
	// a filter like "untapped lands" matches no permanent at all. For an
	// affirmative gate that is a wrong-but-closed false; for a NEGATED one
	// ("you control no untapped lands") it is a confident, fail-OPEN true
	// — the gate would read satisfied while the player controls a dozen
	// untapped lands. Rejecting the whole class keeps both honest.
	"tapped", "face-down", "face down", "face up", "token", "colorless",
	"multicolored", "monocolored", "modified", "nonland", "noncreature",
	"nonbasic", "non-human", "snow ", "legendary ", "basic ", "suspected",
}

func controlFilterIsEvaluable(filter string) bool {
	f := strings.ToLower(strings.TrimSpace(filter))
	if f == "" {
		return true
	}
	f = reControlPowerSuffix.ReplaceAllString(f, "")
	for _, bad := range controlFilterRejects {
		if strings.Contains(f, bad) {
			return false
		}
	}
	// A quantifier left in the filter means the count form did not claim it
	// (e.g. "one or more eggs" — handled above by the " or " reject) or the
	// phrase is a shape nobody parsed. Digits in a type filter are never
	// meaningful to countControlledByType.
	if strings.ContainsAny(f, "0123456789") {
		return false
	}
	// countControlledByType matches one noun phrase. Anything longer is a
	// clause it will silently fail to match.
	if len(strings.Fields(f)) > 2 {
		return false
	}
	return true
}

// singularPlural covers the irregular plurals that appear as MTG type and
// subtype filters. Regular plurals fall through to the trailing-s rule.
var singularPlural = map[string]string{
	"elves": "elf", "wolves": "wolf", "dwarves": "dwarf", "thieves": "thief",
	"leaves": "leaf", "knives": "knife", "scarecrows": "scarecrow",
	"plains": "plains", "lotuses": "lotus", "sphinxes": "sphinx",
	"foxes": "fox", "berserkers": "berserker", "wurms": "wurm",
	"phoenixes": "phoenix", "hydras": "hydra",
}

// singularizeFilter maps a plural type/subtype filter to its singular form.
// Oracle text quantifies in the plural ("three or more artifacts") while
// Card.Types and the subtype list are singular, so without this every
// quantified control filter matched nothing. Returns "" when the input is
// already singular, so callers can skip a redundant second match attempt.
func singularizeFilter(filter string) string {
	f := strings.ToLower(strings.TrimSpace(filter))
	if f == "" {
		return ""
	}
	// Multi-word filters ("snow permanents", "artifact creatures") pluralize
	// on the last word only.
	fields := strings.Fields(f)
	last := fields[len(fields)-1]
	if s, ok := singularPlural[last]; ok {
		if s == last {
			return "" // "plains" is its own plural
		}
		fields[len(fields)-1] = s
		return strings.Join(fields, " ")
	}
	if strings.HasSuffix(last, "ies") && len(last) > 4 {
		fields[len(fields)-1] = last[:len(last)-3] + "y"
		return strings.Join(fields, " ")
	}
	if strings.HasSuffix(last, "ss") || strings.HasSuffix(last, "us") {
		return ""
	}
	if strings.HasSuffix(last, "es") && len(last) > 3 &&
		(strings.HasSuffix(last, "ches") || strings.HasSuffix(last, "shes") ||
			strings.HasSuffix(last, "xes") || strings.HasSuffix(last, "zes")) {
		fields[len(fields)-1] = last[:len(last)-2]
		return strings.Join(fields, " ")
	}
	if strings.HasSuffix(last, "s") && len(last) > 2 {
		fields[len(fields)-1] = last[:len(last)-1]
		return strings.Join(fields, " ")
	}
	return ""
}

// matchesControlFilter is countControlledByType's per-permanent predicate.
// It tries the filter as written, then its singular form: oracle text
// quantifies in the plural ("three or more artifacts", "two or more gates")
// while Card.Types and the subtype list are singular, so before r178 every
// plural control filter matched nothing — reading a confident zero for
// you_control and a confident, fail-open "none" for you_dont_control.
func matchesControlFilter(p *Permanent, filter string) bool {
	if p == nil || p.Card == nil {
		return false
	}
	if p.hasType(filter) || cardHasType(p.Card, filter) || cardHasSubtype(p.Card, filter) {
		return true
	}
	if sing := singularizeFilter(filter); sing != "" && sing != filter {
		if sing == "permanent" {
			return true
		}
		return p.hasType(sing) || cardHasType(p.Card, sing) || cardHasSubtype(p.Card, sing)
	}
	return false
}
