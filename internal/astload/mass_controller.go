package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// mass_controller.go — tape r4 (Ruinous Ultimatum).
//
// The exporter drops "your opponents control" from an all/each subject:
// "Destroy all nonland permanents your opponents control" decodes to
// Filter{base: permanent, quantifier: all, opponent_controls: false}, so
// the spell destroyed its caster's board too. Same shape on ~35 cards
// (Bond of Discipline, Blazing Volley, Siege Dragon, Llawan, Nicol Bolas
// God-Pharaoh's -12, ...). When the text says "all|each <noun phrase>
// your opponents control" and the ability carries exactly one untargeted
// all/each object filter with no controller set, set OpponentControls.

var massOpponentRE = regexp.MustCompile(`\b(?:all|each) ((?:[a-z+/-]+ ){0,4}?[a-z+/-]+) your opponents control\b`)

// massFilters collects pointers to every untargeted all/each Filter with no
// controller qualifier reachable from v.
func massFilters(v reflect.Value, out *[]*gameast.Filter, depth int) {
	if depth > 24 || !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return
		}
		massFilters(v.Elem(), out, depth+1)
	case reflect.Struct:
		if v.Type() == filterType {
			if v.CanAddr() {
				f := v.Addr().Interface().(*gameast.Filter)
				q := strings.ToLower(f.Quantifier)
				if !f.Targeted && (q == "all" || q == "each") {
					*out = append(*out, f)
				}
			}
			return
		}
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				massFilters(v.Field(i), out, depth+1)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			massFilters(v.Index(i), out, depth+1)
		}
	}
}

func recoverMassOpponentController(raw string, root interface{}) {
	r := strings.ToLower(raw)
	m := massOpponentRE.FindStringSubmatch(r)
	if m == nil {
		return
	}
	// The words between all/each and the qualifier must be the object's
	// own noun phrase, not a clause ("each opponent and each creature"
	// is fine — the match starts at the last all/each).
	for _, w := range strings.Fields(m[1]) {
		switch w {
		case "equal", "number", "where", "as", "to", "from", "among", "for", "that",
			"this", "if", "the", "of", "player", "players", "opponent", "opponents", "you":
			return
		}
	}
	var all []*gameast.Filter
	massFilters(reflect.ValueOf(root), &all, 0)
	var fs []*gameast.Filter
	for _, f := range all {
		switch strings.ToLower(strings.TrimSpace(f.Base)) {
		case "player", "players", "opponent", "opponents", "each_opponent", "you",
			"self", "this", "it", "that_thing", "that_creature":
			continue
		}
		if f.YouControl || f.OpponentControls {
			continue
		}
		fs = append(fs, f)
	}
	if len(fs) != 1 {
		return
	}
	fs[0].OpponentControls = true
}

func postProcessMassOpponentController(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			recoverMassOpponentController(a.Raw, a)
		case *gameast.Triggered:
			recoverMassOpponentController(a.Raw, a)
		case *gameast.Static:
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" {
				recoverMassOpponentController(a.Raw, a)
			}
		}
	}
	for _, f := range card.Faces {
		postProcessMassOpponentController(f)
	}
}
