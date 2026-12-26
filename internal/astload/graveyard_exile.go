package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// graveyard_exile.go — "exile target <type> card from a graveyard" (Thraben
// Heretic, Deathrite Shaman, Lazotep Quarry, Tamiyo, Compleated Sage's -X,
// Myr Welder + ~40).
//
// The exporter renders it as an Exile whose target filter lost "card ...
// from a graveyard": Thraben Heretic's "exile target creature card from a
// graveyard" became base "creature", targeted. Only a bare base "card"
// reached the engine's graveyard search; every typed one was picked from
// the battlefield, so Thraben Heretic exiled an opponent's creature and
// Tamiyo's -X exiled an opponent's nonland permanent. Mark the Exile's
// target "from_graveyard" (and whose graveyard), as graveyard_return.go
// does for Bounce.

var graveyardExileRE = regexp.MustCompile(`\bexile (?:up to (?:one|two|three) )?(?:another )?target [a-z ,/-]*?cards?(?: with [a-z ]+?)? from (your|target player's|an opponent's|a|an) graveyard\b`)

func postProcessGraveyardExile(card *gameast.CardAST) {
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
		m := graveyardExileRE.FindStringSubmatch(strings.ToLower(raw))
		if m == nil {
			continue
		}
		var exiles []*gameast.Exile
		collectExiles(reflect.ValueOf(ab), &exiles, 0)
		if len(exiles) != 1 || !exiles[0].Target.Targeted {
			continue
		}
		f := &exiles[0].Target
		marked := false
		for _, e := range f.Extra {
			marked = marked || e == "from_graveyard"
		}
		if marked {
			continue
		}
		f.Extra = append(f.Extra, "from_graveyard")
		switch m[1] {
		case "your":
			f.YouControl = true
		case "an opponent's":
			f.OpponentControls = true
		}
	}
	for _, f := range card.Faces {
		postProcessGraveyardExile(f)
	}
}

func collectExiles(v reflect.Value, out *[]*gameast.Exile, depth int) {
	if depth > 24 || !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Interface:
		if v.IsNil() {
			return
		}
		collectExiles(v.Elem(), out, depth+1)
	case reflect.Pointer:
		if v.IsNil() {
			return
		}
		if v.Type() == exileType {
			*out = append(*out, v.Interface().(*gameast.Exile))
			return
		}
		collectExiles(v.Elem(), out, depth+1)
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				collectExiles(v.Field(i), out, depth+1)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			collectExiles(v.Index(i), out, depth+1)
		}
	}
}
