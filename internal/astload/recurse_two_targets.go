package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// recurse_two_targets.go — "Return up to one target creature card and up
// to one target noncreature permanent card from your graveyard to your
// hand" (Retrieve; also artifact+enchantment, creature+land, instant+
// sorcery: 6 prod rows). The exporter collapses both targets into one
// Recurse whose query is base "card", so the engine returned any card —
// Retrieve brought back an instant (tape r15 #464). It becomes two
// Recurses, each up to one card of its own type.

var recurseTwoTargetsRE = regexp.MustCompile(`^return up to one target ([a-z ]+?) card and up to one target ([a-z ]+?) card from your graveyard to your hand$`)

var recurseTwoTargetTypes = map[string]bool{
	"creature": true, "land": true, "artifact": true, "enchantment": true,
	"planeswalker": true, "instant": true, "sorcery": true, "battle": true,
}

// recurseNounFilter maps "creature" / "noncreature permanent" to a filter.
func recurseNounFilter(noun string) (gameast.Filter, bool) {
	f := gameast.Filter{Quantifier: "up_to_n", Targeted: true}
	noun = strings.TrimSpace(noun)
	if recurseTwoTargetTypes[noun] {
		f.Base = noun
		return f, true
	}
	w := strings.Fields(noun)
	if len(w) == 2 && w[1] == "permanent" && strings.HasPrefix(w[0], "non") && recurseTwoTargetTypes[strings.TrimPrefix(w[0], "non")] {
		f.Base = "permanent"
		f.Extra = []string{w[0]}
		return f, true
	}
	return gameast.Filter{}, false
}

func postProcessRecurseTwoTargets(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "typed_spell_effect" || len(st.Modification.Args) != 1 {
			continue
		}
		rec, ok := st.Modification.Args[0].(*gameast.Recurse)
		if !ok || rec == nil {
			continue
		}
		m := recurseTwoTargetsRE.FindStringSubmatch(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(st.Raw)), "."))
		if m == nil {
			continue
		}
		a, okA := recurseNounFilter(m[1])
		b, okB := recurseNounFilter(m[2])
		if !okA || !okB {
			continue
		}
		dest := rec.Destination
		st.Modification.Args = []interface{}{&gameast.Sequence{Items: []gameast.Effect{
			&gameast.Recurse{Query: a, FromZone: rec.FromZone, Destination: dest},
			&gameast.Recurse{Query: b, FromZone: rec.FromZone, Destination: dest},
		}}}
	}
}
