package astload

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"regexp"
	"strconv"
	"strings"
)

var nonSubtypeModalRE = regexp.MustCompile(`^choose one [—-] • draw cards equal to the greatest power among non-([a-z-]+) creatures you control\. • non-([a-z-]+) creatures you control get \+([0-9]+)/\+([0-9]+) until end of turn\.$`)

// Recover the complete untargeted draw-or-pump spell body. The whole
// oracle shape must match, and both modes must exclude the same subtype.
// No card-name branch, and no mutation of the exported corpus.
func postProcessNonSubtypeModal(card *gameast.CardAST, oracle, typeLine string) {
	if card == nil || len(card.Faces) > 0 || (typeLine != "Instant" && typeLine != "Sorcery") {
		return
	}
	raw := strings.Join(strings.Fields(strings.ToLower(oracle)), " ")
	m := nonSubtypeModalRE.FindStringSubmatch(raw)
	if m == nil || m[1] != m[2] || !creatureTypes[m[1]] {
		return
	}
	power, err := strconv.Atoi(m[3])
	if err != nil {
		return
	}
	tough, err := strconv.Atoi(m[4])
	if err != nil {
		return
	}
	choice := &gameast.Choice{Pick: *gameast.NumInt(1), Options: []gameast.Effect{
		&gameast.ModificationEffect{ModKind: "draw_greatest_non_subtype_power", Args: []interface{}{m[1]}},
		&gameast.Buff{Power: power, Toughness: tough, Duration: "until_end_of_turn", Target: gameast.Filter{Base: "creature", Quantifier: "all", YouControl: true, Extra: []string{"without_creature_type:" + m[1]}}},
	}}
	card.Abilities = []gameast.Ability{&gameast.Static{Raw: raw, Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{choice}}}}
}
