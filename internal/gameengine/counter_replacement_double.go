package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// counter_replacement_double.go — the printed +1/+1 counter doubler
// (Corpsejack Menace, Branching Evolution, Primal Vigor, The Earth Crystal,
// Shang-Chi, Martial Mentor): "If one or more +1/+1 counters would be put
// on a creature [you control], twice that many +1/+1 counters are put on
// it instead" (CR 614.1a, 122.1g).
//
// The exporter writes it as Static{counter_replacement_double, [kind,
// scope, kind, pronoun]}. Only Branching Evolution and Primal Vigor had a
// registration (by name), so Corpsejack Menace and the rest doubled
// nothing. The static now registers the shared doubler itself.
func registerCounterReplacementDouble(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	for _, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "counter_replacement_double" {
			continue
		}
		args := st.Modification.Args
		if len(args) < 2 {
			continue
		}
		kind, _ := args[0].(string)
		scope, _ := args[1].(string)
		if kind != "+1/+1" {
			continue
		}
		scope = strings.ToLower(strings.TrimSpace(scope))
		switch scope {
		case "a creature you control":
			registerPlusOneCounterDoubler(gs, p, p.Card.DisplayName(), true)
		case "a creature":
			registerPlusOneCounterDoubler(gs, p, p.Card.DisplayName(), false)
		}
	}
}
