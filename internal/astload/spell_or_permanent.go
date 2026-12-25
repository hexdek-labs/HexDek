package astload

import (
	"reflect"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// spell_or_permanent.go — "return target spell or permanent to its owner's
// hand" (Venser, Shaper Savant; #1507).
//
// The exporter keeps only base "spell" and drops "or permanent", so the
// engine looked for a spell on the stack and, with none there, returned
// nothing. Mark that Bounce's target "or_permanent" so the resolver falls
// back to a permanent when it does not return a spell.

func postProcessSpellOrPermanent(card *gameast.CardAST) {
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
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" {
				raw = a.Raw
			}
		}
		if !strings.Contains(strings.ToLower(raw), "target spell or permanent") {
			continue
		}
		var bounces []*gameast.Bounce
		collectBounces(reflect.ValueOf(ab), &bounces, 0)
		if len(bounces) != 1 || !bounces[0].Target.Targeted ||
			strings.ToLower(strings.TrimSpace(bounces[0].Target.Base)) != "spell" {
			continue
		}
		f := &bounces[0].Target
		marked := false
		for _, e := range f.Extra {
			marked = marked || e == "or_permanent"
		}
		if !marked {
			f.Extra = append(f.Extra, "or_permanent")
		}
	}
	for _, f := range card.Faces {
		postProcessSpellOrPermanent(f)
	}
}
