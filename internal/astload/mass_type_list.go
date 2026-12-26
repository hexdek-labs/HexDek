package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// mass_type_list.go — "destroy all artifacts, creatures, and enchantments"
// (Nevinyrral, Urborg Tyrant; Nevinyrral's Disk; Akroma's Vengeance;
// Jokulhaups ...) exported a Destroy whose filter base is only the FIRST
// type in the list ("artifact"), so the wipe destroyed artifacts and left
// every creature and enchantment on the battlefield. The same happens for
// two-type lists ("destroy all artifacts and enchantments": Purify,
// Serenity, Bane of Progress; "exile all artifacts and creatures with
// mana value 2 or less": Pinnacle Starcage). When a mass Destroy / Exile
// sits in an ability whose text lists card types after "destroy all" /
// "exile all" and the filter base is the first of them, rewrite the base
// to "<type> or <type> [or <type>]", which matchesPermanent accepts.

var massTypeWords = map[string]string{
	"artifacts":     "artifact",
	"creatures":     "creature",
	"enchantments":  "enchantment",
	"lands":         "land",
	"planeswalkers": "planeswalker",
	"auras":         "aura",
	"equipment":     "equipment",
	"battles":       "battle",
}

var massTypeListRE = regexp.MustCompile(`\b(?:destroy|exile) all ((?:[a-z]+, )*[a-z]+,? and [a-z]+)\b(.{0,32})`)

var (
	destroyType = reflect.TypeOf(&gameast.Destroy{})
	exileType   = reflect.TypeOf(&gameast.Exile{})
)

func collectMassFilters(v reflect.Value, out *[]*gameast.Filter, depth int) {
	if depth > 24 || !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Interface:
		if !v.IsNil() {
			collectMassFilters(v.Elem(), out, depth+1)
		}
	case reflect.Pointer:
		if v.IsNil() {
			return
		}
		switch v.Type() {
		case destroyType:
			*out = append(*out, &v.Interface().(*gameast.Destroy).Target)
			return
		case exileType:
			*out = append(*out, &v.Interface().(*gameast.Exile).Target)
			return
		}
		collectMassFilters(v.Elem(), out, depth+1)
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				collectMassFilters(v.Field(i), out, depth+1)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			collectMassFilters(v.Index(i), out, depth+1)
		}
	}
}

// massTypeListBase returns the first listed type and the "a or b or c"
// base for raw's type list, or "" when raw has no plain list of card
// types after "destroy all" / "exile all".
func massTypeListBase(raw string) (first, joined, tail string) {
	m := massTypeListRE.FindStringSubmatch(raw)
	if m == nil {
		return "", "", ""
	}
	tail = m[2]
	if i := strings.IndexAny(tail, ",."); i >= 0 {
		tail = tail[:i]
	}
	// "exile all artifact and enchantment cards from all graveyards" /
	// "exile all creatures and graveyards" are not battlefield lists;
	// "attached to target creature" (Strip Bare) and "other than this
	// creature" (Grim Giganotosaurus) carry a qualifier the filter can't
	// hold, so leave those alone.
	for _, skip := range []string{"card", "from all", "attached", "other than"} {
		if strings.Contains(tail, skip) {
			return "", "", ""
		}
	}
	var types []string
	for _, w := range strings.Fields(strings.ReplaceAll(m[1], ",", " ")) {
		if w == "and" {
			continue
		}
		t, ok := massTypeWords[w]
		if !ok {
			return "", "", ""
		}
		types = append(types, t)
	}
	if len(types) < 2 {
		return "", "", ""
	}
	return types[0], strings.Join(types, " or "), tail
}

func fixMassTypeList(raw string, root interface{}) {
	first, joined, tail := massTypeListBase(strings.ToLower(raw))
	if joined == "" {
		return
	}
	var fs []*gameast.Filter
	collectMassFilters(reflect.ValueOf(root), &fs, 0)
	for _, f := range fs {
		if f.Quantifier != "all" {
			continue
		}
		b := strings.ToLower(strings.TrimSpace(f.Base))
		if b == first || b == first+"s" {
			f.Base = joined
			// "destroy all artifacts and enchantments your opponents
			// control" (Ori, Plate Stacker) lost its controller too.
			if strings.Contains(tail, "opponents control") {
				f.OpponentControls = true
			} else if strings.Contains(tail, "you control") {
				f.YouControl = true
			}
		}
	}
}

func postProcessMassTypeList(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			fixMassTypeList(a.Raw, a.Effect)
		case *gameast.Triggered:
			fixMassTypeList(a.Raw, a.Effect)
		case *gameast.Static:
			if a.Modification != nil {
				fixMassTypeList(a.Raw, a.Modification.Args)
			}
		}
	}
	for _, f := range card.Faces {
		postProcessMassTypeList(f)
	}
}
