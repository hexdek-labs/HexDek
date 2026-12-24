package astload

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// postProcessRingTemptsRider folds a "The Ring tempts you." sentence that
// the exporter split off a permanent's triggered or activated ability
// back into that ability's effect (#1399).
//
// The export emits the sentence as a bare Keyword right after the ability
// it ends: Boromir, Warden of the Tower's "Sacrifice Boromir: Creatures you
// control gain indestructible until end of turn. The Ring tempts you." and
// Witch-king of Angmar's combat-damage trigger. A Keyword is never
// resolved, so the Ring never tempted. Instants and sorceries are handled
// at cast time (spellKeywordSentence, #1366); this covers the abilities of
// permanents. The Keyword itself is left in place so ability indices (per_card
// OnActivated / ownership indices) do not shift.
func postProcessRingTemptsRider(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for i := 1; i < len(card.Abilities); i++ {
		kw, ok := card.Abilities[i].(*gameast.Keyword)
		if !ok || strings.ToLower(strings.TrimSpace(kw.Name)) != "the ring tempts you" {
			continue
		}
		tempt := &gameast.ModificationEffect{ModKind: "ring_tempts"}
		switch prev := card.Abilities[i-1].(type) {
		case *gameast.Triggered:
			prev.Effect = appendRingTempt(prev.Effect, tempt)
		case *gameast.Activated:
			prev.Effect = appendRingTempt(prev.Effect, tempt)
		}
	}
}

func appendRingTempt(eff gameast.Effect, tempt gameast.Effect) gameast.Effect {
	if eff == nil {
		return tempt
	}
	if seq, ok := eff.(*gameast.Sequence); ok {
		seq.Items = append(seq.Items, tempt)
		return seq
	}
	return &gameast.Sequence{Items: []gameast.Effect{eff, tempt}}
}
