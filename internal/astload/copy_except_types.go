package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// copy_except_types.go — "create a token that's a copy of …, except it's an
// artifact / a Spirit in addition to its other types".
//
// The exporter keeps the copy (CreateToken.IsCopyOf) and drops the
// exception, so Saheeli Rai's, Faerie Artisans' and Vaultborn Tyrant's
// copies were not artifacts and Hofri Ghostforge's were not Spirits. The
// exception is part of the copy's copiable values (CR 707.9b); this pass
// writes the added type into CreateToken.Types, which the token-copy
// resolver adds to the copy. Only an ability with exactly one such phrase
// and exactly one copy-token node is touched.

var copyExceptTypeRE = regexp.MustCompile(`\bcopy of [^.]*?, except (?:it's|its|they're) (?:an? )?([a-z]+) in addition to (?:its|their) other types\b`)

func copyTokenNodes(v reflect.Value, out *[]*gameast.CreateToken, depth int) {
	if depth > 24 || !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return
		}
		if ct, ok := v.Interface().(*gameast.CreateToken); ok {
			if ct.IsCopyOf != nil {
				*out = append(*out, ct)
			}
			return
		}
		copyTokenNodes(v.Elem(), out, depth+1)
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				copyTokenNodes(v.Field(i), out, depth+1)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			copyTokenNodes(v.Index(i), out, depth+1)
		}
	}
}

func recoverCopyExceptType(raw string, root interface{}) {
	// A modal ability ("choose one or both — • … • …", Saheeli's
	// Artistry) is matched mode by mode.
	if args, ok := root.([]interface{}); ok && len(args) == 1 {
		root = args[0]
	}
	if ch, ok := root.(*gameast.Choice); ok {
		segs := strings.Split(raw, "•")
		if len(segs)-1 == len(ch.Options) {
			for i, opt := range ch.Options {
				recoverCopyExceptType(segs[i+1], opt)
			}
		}
		return
	}
	ms := copyExceptTypeRE.FindAllStringSubmatch(strings.ToLower(raw), -1)
	if len(ms) != 1 {
		return
	}
	var cts []*gameast.CreateToken
	copyTokenNodes(reflect.ValueOf(root), &cts, 0)
	if len(cts) != 1 || len(cts[0].Types) != 0 {
		return
	}
	cts[0].Types = []string{ms[0][1]}
}

func postProcessCopyExceptTypes(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			recoverCopyExceptType(a.Raw, a.Effect)
		case *gameast.Triggered:
			recoverCopyExceptType(a.Raw, a.Effect)
		case *gameast.Static:
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" {
				recoverCopyExceptType(a.Raw, a.Modification.Args)
			}
		}
	}
	for _, f := range card.Faces {
		postProcessCopyExceptTypes(f)
	}
}
