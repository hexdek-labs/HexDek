package astload

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// winnowing.go — Winnowing's body ("For each player, you choose a creature
// that player controls. Then each player sacrifices all other creatures
// they control that don't share a creature type with the chosen creature
// they control.") exports as a for_each Conditional the engine cannot
// read plus a Sacrifice that made the caster sacrifice. It becomes the
// engine's "winnowing" modification (gameengine/winnowing.go).

const winnowingSpellRaw = "for each player, you choose a creature that player controls. then each player sacrifices all other creatures they control that don't share a creature type with the chosen creature they control"

func postProcessWinnowing(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "typed_spell_effect" {
			continue
		}
		if strings.TrimSuffix(strings.ToLower(strings.TrimSpace(st.Raw)), ".") != winnowingSpellRaw {
			continue
		}
		st.Modification.Args = []interface{}{&gameast.Modification{ModKind: "winnowing"}}
	}
}
