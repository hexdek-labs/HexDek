package astload

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// pronoun_buff_grant.go — "It gets +2/+0 and gains haste until end of
// turn." after a sentence that put a creature onto the battlefield or
// targeted one (Macabre Mockery, Malevolent Whispers, Mascot Interception,
// Spidery Grasp, Steady Aim, Aim High, Prepare // Fight).
//
// The exporter writes it as a pronoun_buff_and_grant Modification that no
// resolver reads, so the creature got neither the bonus nor the keyword.
// This rebuilds it as the Buff + GrantAbility pair on "that creature" the
// engine runs for the same wording elsewhere.

var pronounBuffGrantRE = regexp.MustCompile(`^it gets ([+-]\d+)/([+-]\d+) and gains ([a-z ]+?) until end of turn$`)

func postProcessPronounBuffGrant(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "pronoun_buff_and_grant" {
			continue
		}
		m := pronounBuffGrantRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(st.Raw)))
		if m == nil {
			continue
		}
		p, _ := strconv.Atoi(m[1])
		t, _ := strconv.Atoi(m[2])
		that := gameast.Filter{Base: "that_creature", Quantifier: "one"}
		st.Modification = &gameast.Modification{
			ModKind: "typed_spell_effect",
			Args: []interface{}{&gameast.Sequence{Items: []gameast.Effect{
				&gameast.Buff{Power: p, Toughness: t, Target: that, Duration: "until_end_of_turn"},
				&gameast.GrantAbility{AbilityName: strings.TrimSpace(m[3]), Target: that, Duration: "until_end_of_turn"},
			}}},
		}
	}
	for _, f := range card.Faces {
		postProcessPronounBuffGrant(f)
	}
}
