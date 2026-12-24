package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// token_tapped.go — #1321 (Mutable Explorer). "Create a tapped Mutavault
// token" / "create a tapped Vibranium token" exported CreateToken with
// tapped=false: the parser keeps "tapped" only for the token shapes it
// knows. When an ability creates exactly one kind of token and its text
// says "create a/one/N tapped …", restore the flag.

var createTappedRE = regexp.MustCompile(`\bcreate (?:a|an|one|two|three|four|five|x|that many|\d+) tapped\b`)

var createTokenType = reflect.TypeOf(&gameast.CreateToken{})

func collectCreateTokens(v reflect.Value, out *[]*gameast.CreateToken, depth int) {
	if depth > 24 || !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Interface:
		if !v.IsNil() {
			collectCreateTokens(v.Elem(), out, depth+1)
		}
	case reflect.Pointer:
		if v.IsNil() {
			return
		}
		if v.Type() == createTokenType {
			*out = append(*out, v.Interface().(*gameast.CreateToken))
			return
		}
		collectCreateTokens(v.Elem(), out, depth+1)
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				collectCreateTokens(v.Field(i), out, depth+1)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			collectCreateTokens(v.Index(i), out, depth+1)
		}
	}
}

func recoverTokenTapped(raw string, root interface{}) {
	if !createTappedRE.MatchString(strings.ToLower(raw)) {
		return
	}
	var ts []*gameast.CreateToken
	collectCreateTokens(reflect.ValueOf(root), &ts, 0)
	if len(ts) == 1 && !ts[0].Tapped {
		ts[0].Tapped = true
	}
}

func postProcessTokenTapped(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			recoverTokenTapped(a.Raw, a)
		case *gameast.Triggered:
			recoverTokenTapped(a.Raw, a)
		case *gameast.Static:
			recoverTokenTapped(a.Raw, a)
		}
	}
	for _, f := range card.Faces {
		postProcessTokenTapped(f)
	}
}
