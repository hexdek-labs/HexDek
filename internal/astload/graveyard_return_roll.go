package astload

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Recover the complete spell shape, including the announcement-time target
// count and the shared roll-table modifier. Do not infer a target selection
// from a detached row, or replace any other dice spell's body.
func postProcessGraveyardReturnRoll(card *gameast.CardAST, oracle, typeLine string) {
	if card == nil || len(card.Faces) != 0 || (typeLine != "Instant" && typeLine != "Sorcery") {
		return
	}
	raw := strings.Join(strings.Fields(strings.ToLower(oracle)), " ")
	raw = strings.NewReplacer("\u2013", "-", "\u2014", "-").Replace(raw)
	if raw != "choose up to two target permanent cards in your graveyard. roll a d20 and add the total mana value of those cards. 1-14 | return those cards to your hand. 15+ | return those cards to your hand. you gain life equal to their total mana value." {
		return
	}
	table := newRollTable("", true, []interface{}{
		&gameast.ModificationEffect{ModKind: "roll_table_entry", Args: []interface{}{1, 14, "return those cards to your hand"}},
		&gameast.ModificationEffect{ModKind: "roll_table_entry", Args: []interface{}{15, 1 << 20, "return those cards to your hand. you gain life equal to their total mana value"}},
	})
	table.Args[2] = "add_own_graveyard_permanent_target_mv"
	card.Abilities = []gameast.Ability{&gameast.Static{Raw: raw, Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{table}}}}
}
