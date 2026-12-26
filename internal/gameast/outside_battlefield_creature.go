package gameast

import (
	"regexp"
	"strconv"
	"strings"
)

// OutsideBattlefieldCreatureRule describes the narrow additive type/P/T
// ability that operates outside the battlefield. It is not a battlefield
// continuous effect. CR 113.6c, 604, 903.3.
type OutsideBattlefieldCreatureRule struct {
	Power, Toughness int
	Subtype          string
}

var outsideBattlefieldCreatureRE = regexp.MustCompile(`^as long as (.+) isn't on the battlefield, it's a ([0-9]+)/([0-9]+) ([a-z][a-z-]*) creature in addition to its other types$`)

func ParseOutsideBattlefieldCreatureRule(name, raw string) (OutsideBattlefieldCreatureRule, bool) {
	normalize := func(s string) string {
		return strings.Join(strings.Fields(strings.ReplaceAll(strings.ToLower(s), "\u2019", "'")), " ")
	}
	m := outsideBattlefieldCreatureRE.FindStringSubmatch(strings.TrimSuffix(normalize(raw), "."))
	if m == nil {
		return OutsideBattlefieldCreatureRule{}, false
	}
	full := normalize(name)
	short, _, _ := strings.Cut(full, ",")
	// The subject must denote this card, not another named permanent.
	if m[1] != "~" && m[1] != "this card" && (full == "" || (m[1] != full && m[1] != short)) {
		return OutsideBattlefieldCreatureRule{}, false
	}
	p, e1 := strconv.Atoi(m[2])
	t, e2 := strconv.Atoi(m[3])
	if e1 != nil || e2 != nil {
		return OutsideBattlefieldCreatureRule{}, false
	}
	return OutsideBattlefieldCreatureRule{Power: p, Toughness: t, Subtype: m[4]}, true
}

// OutsideBattlefieldCreatureFromOracle is the same recognition path for
// deck construction checks, where the caller has Oracle rather than AST.
func OutsideBattlefieldCreatureFromOracle(name, oracle string) (OutsideBattlefieldCreatureRule, bool) {
	for _, line := range strings.Split(oracle, "\n") {
		if rule, ok := ParseOutsideBattlefieldCreatureRule(name, line); ok {
			return rule, true
		}
	}
	return OutsideBattlefieldCreatureRule{}, false
}

func OutsideBattlefieldCreatureFromAST(card *CardAST) (OutsideBattlefieldCreatureRule, bool) {
	if card == nil {
		return OutsideBattlefieldCreatureRule{}, false
	}
	for _, ab := range card.Abilities {
		st, ok := ab.(*Static)
		if !ok || st == nil || st.Modification == nil || st.Modification.ModKind != "conditional_static" {
			continue
		}
		if rule, ok := ParseOutsideBattlefieldCreatureRule(card.Name, st.Raw); ok {
			return rule, true
		}
	}
	return OutsideBattlefieldCreatureRule{}, false
}
