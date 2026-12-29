package astload

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// cast_counter_that_spell.go — "Whenever a player casts a spell with mana
// value equal to the number of charge counters on this artifact, counter
// that spell" (Chalice of the Void).
//
// The exporter keeps the mana value rider and the effect together as one
// raw with_modifier string, so the trigger's effect did nothing. The rider
// is checked by the cast-trigger dispatcher from the ability's raw text
// (cast_mana_value_rider.go); the loader replaces the effect with
// counter_spell_ability, which counters the spell the trigger triggered on.
func postProcessCastCounterThatSpell(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok {
			continue
		}
		me, ok := t.Effect.(*gameast.ModificationEffect)
		if !ok || me.ModKind != "with_modifier" || len(me.Args) == 0 {
			continue
		}
		s, _ := me.Args[0].(string)
		s = strings.ToLower(strings.TrimSpace(s))
		if !strings.HasPrefix(s, "with mana value") || !strings.HasSuffix(s, ", counter that spell") {
			continue
		}
		t.Effect = &gameast.ModificationEffect{ModKind: "counter_spell_ability", Args: []interface{}{"counter that spell"}}
	}
	for _, f := range card.Faces {
		postProcessCastCounterThatSpell(f)
	}
}
