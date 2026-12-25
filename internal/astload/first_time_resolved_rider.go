package astload

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// first_time_resolved_rider.go — "Whenever an artifact you control enters,
// you gain 1 life. If this is the first time this ability has resolved
// this turn, put a +1/+1 counter on this creature." (Teething Wurmlet;
// tape r6 g501 #1151).
//
// The exporter splits the second sentence into its own Static
// if_intervening_tail ability, which never resolves, so the counter never
// came. Fold it back into the preceding triggered ability as the last
// step of its effect; the engine's if_intervening_tail resolution checks
// "the first time this ability has resolved this turn".

const firstTimeResolvedCond = "this is the first time this ability has resolved this turn"

func postProcessFirstTimeResolvedRider(card *gameast.CardAST) {
	if card == nil {
		return
	}
	out := make([]gameast.Ability, 0, len(card.Abilities))
	for _, ab := range card.Abilities {
		st, ok := ab.(*gameast.Static)
		if ok && st.Modification != nil && st.Modification.ModKind == "if_intervening_tail" &&
			len(st.Modification.Args) >= 2 && len(out) > 0 {
			cond, _ := st.Modification.Args[0].(string)
			if strings.EqualFold(strings.TrimSpace(cond), firstTimeResolvedCond) {
				if prev, ok := out[len(out)-1].(*gameast.Triggered); ok && prev.Effect != nil {
					rider := &gameast.ModificationEffect{ModKind: "if_intervening_tail", Args: st.Modification.Args}
					if seq, isSeq := prev.Effect.(*gameast.Sequence); isSeq {
						seq.Items = append(seq.Items, rider)
					} else {
						prev.Effect = &gameast.Sequence{Items: []gameast.Effect{prev.Effect, rider}}
					}
					continue
				}
			}
		}
		out = append(out, ab)
	}
	card.Abilities = out
	for _, f := range card.Faces {
		postProcessFirstTimeResolvedRider(f)
	}
}
