package astload

import (
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// counter_spell_mana_value.go — "counter target spell with mana value N or
// less / greater".
//
//	Spell Snare        "Counter target spell with mana value 2."  (exact, not here)
//	Mental Misstep     "Counter target spell with mana value 1."  (exact, not here)
//	Disdainful Stroke  "Counter target spell with mana value 4 or greater."
//	Spell Blast        (X — not here)
//	Minor Misstep      "Counter target spell with mana value 1 or less."
//	Mesmeric Glare     "Counter target spell with mana value 4 or less."
//	Thoughtbind        "Counter target spell with mana value 4 or less."
//	Horribly Awry      "Counter target creature spell with mana value 4 or less."
//
// The exporter keeps the counterspell's target as Filter{base: spell} and
// drops the rider, so Disdainful Stroke countered a one-drop. The stat
// qualifier pass (stat_qualifiers.go) only knows battlefield nouns; this
// pass writes the rider into the CounterSpell's own filter, which the
// engine's counter matcher reads against the spell's mana value on the
// stack.

var counterSpellMVRE = regexp.MustCompile(`\bcounter target (?:(creature|noncreature|instant|sorcery|artifact|enchantment|instant or sorcery) )?spell with mana value (\d+) or (greater|less|more)\b`)

var counterSpellType = reflect.TypeOf(gameast.CounterSpell{})

func counterSpellNodes(v reflect.Value, out *[]*gameast.CounterSpell, depth int) {
	if depth > 24 || !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if !v.IsNil() {
			counterSpellNodes(v.Elem(), out, depth+1)
		}
	case reflect.Struct:
		if v.Type() == counterSpellType {
			if v.CanAddr() {
				*out = append(*out, v.Addr().Interface().(*gameast.CounterSpell))
			}
			return
		}
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				counterSpellNodes(v.Field(i), out, depth+1)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			counterSpellNodes(v.Index(i), out, depth+1)
		}
	}
}

// recoverCounterSpellManaValue applies the rider when the text has exactly
// one such phrase and the ability exactly one CounterSpell.
func recoverCounterSpellManaValue(raw string, root interface{}) {
	ms := counterSpellMVRE.FindAllStringSubmatch(strings.ToLower(raw), -1)
	if len(ms) != 1 {
		return
	}
	var nodes []*gameast.CounterSpell
	counterSpellNodes(reflect.ValueOf(root), &nodes, 0)
	if len(nodes) != 1 {
		return
	}
	f := &nodes[0].Target
	if f.ManaValueOp != "" {
		return
	}
	n, err := strconv.Atoi(ms[0][2])
	if err != nil {
		return
	}
	op := ">="
	if ms[0][3] == "less" {
		op = "<="
	}
	f.ManaValueOp, f.ManaValue = op, &n
}

func postProcessCounterSpellManaValue(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			recoverCounterSpellManaValue(a.Raw, a.Effect)
		case *gameast.Triggered:
			recoverCounterSpellManaValue(a.Raw, a.Effect)
		case *gameast.Static:
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" {
				recoverCounterSpellManaValue(a.Raw, a.Modification.Args)
			}
		}
	}
	for _, f := range card.Faces {
		postProcessCounterSpellManaValue(f)
	}
}
