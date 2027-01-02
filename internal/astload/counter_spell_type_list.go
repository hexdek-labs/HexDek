package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// counter_spell_type_list.go — "counter target A, B, or C spell".
//
//	Swan Song        "Counter target enchantment, instant, or sorcery spell."
//	Quash            "Counter target instant or sorcery spell."
//	Reject           "Counter target creature or planeswalker spell ..."
//	Deny the Divine  "Counter target creature or enchantment spell."
//
// The exporter keeps only the first type as the filter's base (Swan Song:
// Filter{base: enchantment}), so 45 counterspells could not target the
// other types they name (Swan Song passed on Swords to Plowshares aimed at
// Blightsteel Colossus: MAS decision board protect-the-winner). This pass
// records the whole list as one Extra entry, "anyof:enchantment|instant|
// sorcery", which the engine's counter matcher reads as alternatives.

var counterTypeListRE = regexp.MustCompile(`\bcounter target ([a-z ,]+? or [a-z ]+?) spell\b`)

var counterListItem = map[string]string{
	"creature": "creature", "noncreature": "noncreature", "instant": "instant", "sorcery": "sorcery",
	"artifact": "artifact", "enchantment": "enchantment", "planeswalker": "planeswalker", "battle": "battle",
	"aura": "aura", "white": "white", "blue": "blue", "black": "black", "red": "red", "green": "green",
	"activated ability": "activated", "triggered ability": "triggered",
}

func recoverCounterSpellTypeList(raw string, root interface{}) {
	ms := counterTypeListRE.FindAllStringSubmatch(strings.ToLower(raw), -1)
	if len(ms) != 1 {
		return
	}
	var items []string
	for _, part := range strings.Split(strings.ReplaceAll(ms[0][1], " or ", ", "), ",") {
		part = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(part), "or "))
		if part == "" {
			continue
		}
		alt, ok := counterListItem[part]
		if !ok {
			return // a compound item ("red instant") is not read here
		}
		items = append(items, alt)
	}
	if len(items) < 2 {
		return
	}
	var nodes []*gameast.CounterSpell
	counterSpellNodes(reflect.ValueOf(root), &nodes, 0)
	if len(nodes) != 1 {
		return
	}
	f := &nodes[0].Target
	for _, ex := range f.Extra {
		if strings.HasPrefix(ex, "anyof:") {
			return
		}
	}
	f.Extra = append(f.Extra, "anyof:"+strings.Join(items, "|"))
}

func postProcessCounterSpellTypeList(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			recoverCounterSpellTypeList(a.Raw, a.Effect)
		case *gameast.Triggered:
			recoverCounterSpellTypeList(a.Raw, a.Effect)
		case *gameast.Static:
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" {
				recoverCounterSpellTypeList(a.Raw, a.Modification.Args)
			}
		}
	}
	for _, f := range card.Faces {
		postProcessCounterSpellTypeList(f)
	}
}
