package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// library_tuck_target.go — "Put target creature on top of its owner's
// library" (Time Ebb, Griptide, Repel, Submerge, Excommunicate), "put
// target attacking creature on the bottom of its owner's library"
// (Condemn), "put target artifact, creature, or enchantment on the bottom
// of its owner's library" (Banishing Stroke) and ~60 more. The exporter
// writes the Bounce's target as Filter{base: self}, so the spell tucked
// nothing (a spell is not a permanent) and an ability tucked its own
// source (lane 28 corpus probe: Time Ebb, Grasp of Phantoms resolved with
// no effect and no gap event). The noun phrase in the text becomes the
// target filter.

var libraryTuckRE = regexp.MustCompile(`\bput target (.+?) on (?:the )?(top|bottom) of its owner's library\b`)

var libraryTuckTypes = map[string]bool{
	"creature": true, "permanent": true, "land": true, "artifact": true,
	"enchantment": true, "planeswalker": true, "battle": true,
}

var libraryTuckColors = map[string]string{
	"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G",
}

// libraryTuckFilter maps the target noun phrase to a filter; ok=false for
// a phrase it doesn't understand (left as exported).
func libraryTuckFilter(noun string) (gameast.Filter, bool) {
	f := gameast.Filter{Quantifier: "one", Targeted: true}
	noun = strings.TrimSpace(noun)
	switch {
	case strings.HasSuffix(noun, " you control"):
		f.YouControl = true
		noun = strings.TrimSuffix(noun, " you control")
	case strings.HasSuffix(noun, " an opponent controls"):
		f.OpponentControls = true
		noun = strings.TrimSuffix(noun, " an opponent controls")
	case strings.HasSuffix(noun, " you don't control"):
		f.OpponentControls = true
		noun = strings.TrimSuffix(noun, " you don't control")
	}
	if strings.HasSuffix(noun, " with flying") {
		f.Extra = append(f.Extra, "flying")
		noun = strings.TrimSuffix(noun, " with flying")
	}
	words := strings.Fields(strings.NewReplacer(",", " ", " or ", " or ").Replace(noun))
	var types []string
	for _, w := range words {
		switch {
		case w == "or" || w == "and":
		case libraryTuckTypes[w]:
			types = append(types, w)
		case w == "attacking" || w == "tapped" || w == "nontoken" || w == "nonlegendary":
			f.Extra = append(f.Extra, w)
		case w == "nonland" || w == "noncreature" || w == "nonartifact" || w == "nonenchantment":
			f.Extra = append(f.Extra, "non-"+strings.TrimPrefix(w, "non"))
		case libraryTuckColors[w] != "":
			f.ColorFilter = append(f.ColorFilter, libraryTuckColors[w])
		default:
			return gameast.Filter{}, false // blocking, power N, subtypes, ...
		}
	}
	if len(types) == 0 || strings.Contains(noun, "attacking or blocking") {
		return gameast.Filter{}, false
	}
	f.Base = strings.Join(types, " or ")
	return f, true
}

// bounceNodes collects every Bounce reachable from v.
func bounceNodes(v reflect.Value, out *[]*gameast.Bounce, depth int) {
	if depth > 24 || !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return
		}
		if b, ok := v.Interface().(*gameast.Bounce); ok {
			*out = append(*out, b)
			return
		}
		bounceNodes(v.Elem(), out, depth+1)
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				bounceNodes(v.Field(i), out, depth+1)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			bounceNodes(v.Index(i), out, depth+1)
		}
	}
}

func recoverLibraryTuckTarget(raw string, root interface{}) {
	ms := libraryTuckRE.FindAllStringSubmatch(strings.ToLower(raw), -1)
	if len(ms) != 1 {
		return
	}
	m := ms[0]
	var bs []*gameast.Bounce
	bounceNodes(reflect.ValueOf(root), &bs, 0)
	var hit *gameast.Bounce
	for _, b := range bs {
		if b.Target.Base == "self" && (b.To == m[2]+"_of_library") {
			if hit != nil {
				return
			}
			hit = b
		}
	}
	if hit == nil {
		return
	}
	f, ok := libraryTuckFilter(m[1])
	if !ok {
		return
	}
	hit.Target = f
}

func postProcessLibraryTuckTarget(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			recoverLibraryTuckTarget(a.Raw, a)
		case *gameast.Triggered:
			recoverLibraryTuckTarget(a.Raw, a)
		case *gameast.Static:
			recoverLibraryTuckTarget(a.Raw, a)
		}
	}
	for _, f := range card.Faces {
		postProcessLibraryTuckTarget(f)
	}
}
