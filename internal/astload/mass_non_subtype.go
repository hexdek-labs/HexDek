package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// A bare negative creature subtype must not become a mass permanent filter.
// Reuse the mass-removal AST walker. Restrict recovery to an entire final
// clause with a known subtype and a single, non-targeted removal leaf;
// other qualifiers, compound modes, and ambiguous leaves stay untouched.
var massNonSubtypeRE = regexp.MustCompile(`(?:^|, )((?:destroy|exile) all non[- ]?([a-z-]+) creatures)\.?$`)

func fixMassNonSubtype(raw string, root interface{}) bool {
	raw = strings.ToLower(strings.TrimSpace(raw))
	m := massNonSubtypeRE.FindStringSubmatch(raw)
	if m == nil || !creatureTypes[m[2]] {
		return false
	}
	var fs []*gameast.Filter
	collectMassFilters(reflect.ValueOf(root), &fs, 0)
	if len(fs) != 1 || fs[0].Targeted {
		return false
	}
	// The raw clause explicitly says ALL creatures except the subtype.
	// Do not retain an erroneously broadened base or stray subtype extras.
	*fs[0] = gameast.Filter{Base: "creature", Quantifier: "all", Extra: []string{"without_creature_type:" + m[2]}}
	return true
}

func postProcessMassNonSubtype(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			fixMassNonSubtype(a.Raw, a.Effect)
		case *gameast.Triggered:
			if fixMassNonSubtype(a.Raw, a.Effect) && strings.Contains(strings.ToLower(a.Raw), ", if you cast it from your hand, ") {
				// CR 603.4: an intervening if is checked at both boundaries.
				a.InterveningIf = &gameast.Condition{Kind: "self_was_cast", Args: []interface{}{true}}
			}
		case *gameast.Static:
			if a.Modification != nil {
				fixMassNonSubtype(a.Raw, a.Modification.Args)
			}
		}
	}
	for _, face := range card.Faces {
		postProcessMassNonSubtype(face)
	}
}
