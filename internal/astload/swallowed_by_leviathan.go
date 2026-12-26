package astload

import "github.com/hexdek/hexdek/internal/gameast"

// swallowed_by_leviathan.go — Swallowed by Leviathan ("Choose target
// spell. Surveil 2, then counter the chosen spell unless its controller
// pays {1} for each card in your graveyard.") exports as the long-tail
// custom slug swallowed_by_leviathan, which nothing resolves and which no
// cast gate reads (tape r13 g1203 #1237: cast with an empty stack and
// resolved to nothing). It becomes a typed Surveil 2 then CounterSpell
// sequence; the per-each unless tax is read from the raw text
// (gameengine/counter_resolve.go counterUnlessPerEachRE).

const swallowedByLeviathanRaw = "surveil 2, then counter the chosen spell unless its controller pays {1} for each card in your graveyard"

func postProcessSwallowedByLeviathan(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "custom" || len(st.Modification.Args) == 0 {
			continue
		}
		if slug, _ := st.Modification.Args[0].(string); slug != "swallowed_by_leviathan" {
			continue
		}
		st.Modification.ModKind = "typed_spell_effect"
		st.Modification.Args = []interface{}{&gameast.Sequence{Items: []gameast.Effect{
			&gameast.Surveil{Count: gameast.NumberOrRef{IsInt: true, Int: 2}},
			&gameast.CounterSpell{Target: gameast.Filter{Base: "spell", Quantifier: "one", Targeted: true}},
		}}}
		st.Raw = swallowedByLeviathanRaw
	}
}
