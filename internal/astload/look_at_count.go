package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// look_at_count.go — "Look at the top four cards of your library" exports
// a LookAt{zone: library_top_n} whose count is always 1 (314 of 323 corpus
// nodes: Forbidden Alchemy, Ponder, Sleight of Hand, Collected Company,
// ...). The count is read back from the ability's text.

var lookAtTopNRE = regexp.MustCompile(`\blook at the top (one|two|three|four|five|six|seven|eight|nine|ten|\d+) cards? of\b`)

var lookAtCountWords = map[string]int{
	"one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
	"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
}

var lookAtType = reflect.TypeOf(&gameast.LookAt{})

func postProcessLookAtCount(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		raw := ""
		switch a := ab.(type) {
		case *gameast.Activated:
			raw = a.Raw
		case *gameast.Triggered:
			raw = a.Raw
		case *gameast.Static:
			raw = a.Raw
		}
		m := lookAtTopNRE.FindStringSubmatch(strings.ToLower(raw))
		if m == nil {
			continue
		}
		n, ok := lookAtCountWords[m[1]]
		if !ok {
			v := 0
			for _, ch := range m[1] {
				v = v*10 + int(ch-'0')
			}
			n = v
		}
		if n <= 0 {
			continue
		}
		var looks []*gameast.LookAt
		collectLookAts(reflect.ValueOf(ab), &looks, 0)
		if len(looks) != 1 || looks[0].Zone != "library_top_n" {
			continue
		}
		if v, ok := looks[0].Count.IntVal(); ok && v == 1 && n != 1 {
			looks[0].Count = *gameast.NumInt(n)
		}
	}
	for _, f := range card.Faces {
		postProcessLookAtCount(f)
	}
}

func collectLookAts(v reflect.Value, out *[]*gameast.LookAt, depth int) {
	if depth > 24 || !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Interface:
		if v.IsNil() {
			return
		}
		collectLookAts(v.Elem(), out, depth+1)
	case reflect.Pointer:
		if v.IsNil() {
			return
		}
		if v.Type() == lookAtType {
			*out = append(*out, v.Interface().(*gameast.LookAt))
			return
		}
		collectLookAts(v.Elem(), out, depth+1)
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				collectLookAts(v.Field(i), out, depth+1)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			collectLookAts(v.Index(i), out, depth+1)
		}
	}
}
