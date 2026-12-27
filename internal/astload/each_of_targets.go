package astload

import (
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// each_of_targets.go — "put a +1/+1 counter on each of up to two target
// creatures" / "it deals 3 damage to each of up to two target creatures" /
// "deals 2 damage to each of up to three targets".
//
// The export reads "each of" as the noun: the counter or damage node's
// target decodes as Filter{base: "of", quantifier: "each"}, which matches
// no permanent, so the effect did nothing (Ancient Bronze Dragon's d20
// counters, tape r18 g1701; Angelic Quartermaster, Felidar Savior, The
// Reaper, Glorifier of Suffering, Protection Magic, Fire Shrine Keeper,
// Smoldering Werewolf, Myojin of Roaring Blades, Shower of Coals ...).
//
// When the ability's text holds exactly one "each of [up to] N [other]
// target <noun>[ you control]" phrase and the ability has exactly one
// base-"of" filter, the filter becomes that N-target filter. Any other
// shape ("each of them", "each of those creatures", mixed target lists)
// is left alone.

var eachOfTargetsRE = regexp.MustCompile(
	`\beach of (up to )?(one|two|three|four|five|x|\d+) (other )?target(?:s\b| (creatures?|permanents?|artifacts?|lands?|planeswalkers?|players?|opponents?)\b)( you control| you don't control| your opponents control)?`)

var eachOfCountWords = map[string]int{"one": 1, "two": 2, "three": 3, "four": 4, "five": 5}

// filtersWithBase collects pointers to every Filter whose base is base.
func filtersWithBase(v reflect.Value, base string, out *[]*gameast.Filter, depth int) {
	if depth > 24 || !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return
		}
		filtersWithBase(v.Elem(), base, out, depth+1)
	case reflect.Struct:
		if v.Type() == filterType {
			if v.CanAddr() {
				if f := v.Addr().Interface().(*gameast.Filter); f.Base == base {
					*out = append(*out, f)
				}
			}
			return
		}
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				filtersWithBase(v.Field(i), base, out, depth+1)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			filtersWithBase(v.Index(i), base, out, depth+1)
		}
	}
}

func recoverEachOfTargets(raw string, root interface{}) {
	r := strings.ToLower(raw)
	if !strings.Contains(r, "each of ") || !strings.Contains(r, "target") {
		return
	}
	ms := eachOfTargetsRE.FindAllStringSubmatch(r, -1)
	if len(ms) != 1 {
		return
	}
	// "each of up to one target land and up to one target creature" (Omo)
	// is a list of differently-typed targets: not this shape.
	if loc := eachOfTargetsRE.FindStringIndex(r); loc != nil {
		rest := strings.TrimLeft(r[loc[1]:], " ,")
		if strings.HasPrefix(rest, "and up to") || strings.HasPrefix(rest, "up to") ||
			strings.HasPrefix(rest, "and/or up to") || strings.HasPrefix(rest, "and target") {
			return
		}
	}
	var fs []*gameast.Filter
	filtersWithBase(reflect.ValueOf(root), "of", &fs, 0)
	if len(fs) != 1 {
		return
	}
	m := ms[0]
	f := fs[0]
	switch noun := m[4]; {
	case noun == "":
		f.Base = "any_target"
	default:
		f.Base = strings.TrimSuffix(noun, "s")
	}
	if m[1] != "" {
		f.Quantifier = "up_to_n"
	} else {
		f.Quantifier = "n"
	}
	if n, ok := eachOfCountWords[m[2]]; ok {
		f.Count = gameast.NumInt(n)
	} else if n, err := strconv.Atoi(m[2]); err == nil {
		f.Count = gameast.NumInt(n)
	} else {
		f.Count = gameast.NumStr("x")
	}
	f.Targeted = true
	switch strings.TrimSpace(m[5]) {
	case "you control":
		f.YouControl = true
	case "you don't control", "your opponents control":
		f.OpponentControls = true
	}
	if m[3] != "" {
		addExtra(f, "another")
	}
}

func postProcessEachOfTargets(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			recoverEachOfTargets(a.Raw, a.Effect)
		case *gameast.Triggered:
			recoverEachOfTargets(a.Raw, a.Effect)
		case *gameast.Static:
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" {
				recoverEachOfTargets(a.Raw, a.Modification.Args)
			}
		}
	}
	for _, f := range card.Faces {
		postProcessEachOfTargets(f)
	}
}
