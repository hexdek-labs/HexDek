package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// extra_combat_sentence.go — "After this main phase, there is an additional
// combat phase followed by an additional main phase." (Relentless Assault,
// Seize the Day, Fury of the Horde, Waves of Aggression, Response //
// Resurgence, Aggravated Assault; "two additional combat phases": Full
// Throttle). The exporter writes the sentence as an arg-less
// extra_combat_phase_static that neither the spell-body reader nor the
// ability-continuation reader took, so these spells untapped creatures and
// gave no combat (Aggravated Assault had a handler that refused to run
// after its cost was paid). It is the ExtraCombat effect.

// extraCombatSentenceEffect is the effect of an extra_combat_phase_static
// sentence, or nil.
func extraCombatSentenceEffect(st *gameast.Static) gameast.Effect {
	if st == nil || st.Modification == nil || st.Modification.ModKind != "extra_combat_phase_static" || st.Condition != nil {
		return nil
	}
	if strings.Contains(strings.ToLower(st.Raw), "two additional combat phases") {
		return &gameast.Sequence{Items: []gameast.Effect{
			&gameast.ExtraCombat{AfterThis: true}, &gameast.ExtraCombat{AfterThis: true},
		}}
	}
	return &gameast.ExtraCombat{AfterThis: true}
}
