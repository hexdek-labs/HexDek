package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// graveyard_to_library_top.go — "put target [X] card from your graveyard
// on top of your library" (Reclaim, Salvage, False Mourning, Volrath's
// Stronghold, Academy Ruins, Hua Tuo, Haunted Crossroads, Bubble Up ...).
//
// The export renders it as Bounce{target: Filter{base: "self"}, to:
// top_of_library}: "put target card from your graveyard" lost both the
// card and the graveyard, so the ability looked like "put this on top of
// your library". Reclaim was cast with an empty graveyard (tape r18 g1703
// #24) and resolved doing nothing with 22 cards there (r19 g1803 #2000).
// The loader restores the target: a card of the named type in its
// controller's graveyard (from_graveyard, which the resolver and the cast
// gate search).

var graveyardToLibraryTopRE = regexp.MustCompile(
	`\bput (up to one )?target ((?:[a-z]+ or )?[a-z]+ )?card from your graveyard on top of your library\b`)

// graveyardTopBases are the type phrases the card matcher reads as a base.
var graveyardTopBases = map[string]string{
	"": "card", "creature": "creature", "artifact": "artifact", "enchantment": "enchantment",
	"land": "land", "instant": "instant", "sorcery": "sorcery", "permanent": "permanent",
	"instant or sorcery": "instant or sorcery", "artifact or enchantment": "artifact or enchantment",
	"creature or land": "creature or land", "creature or enchantment": "creature or enchantment",
}

func postProcessGraveyardToLibraryTop(card *gameast.CardAST) {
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
		m := graveyardToLibraryTopRE.FindStringSubmatch(strings.ToLower(raw))
		if m == nil {
			continue
		}
		base, ok := graveyardTopBases[strings.TrimSpace(m[2])]
		if !ok {
			continue
		}
		var bounces []*gameast.Bounce
		collectBounces(reflect.ValueOf(ab), &bounces, 0)
		if len(bounces) != 1 || bounces[0].To != "top_of_library" {
			continue
		}
		f := &bounces[0].Target
		switch f.Base {
		case "self", "card", "", "it", base:
		default:
			continue
		}
		f.Base = base
		f.Targeted = true
		f.YouControl = true
		if m[1] != "" {
			f.Quantifier = "up_to_n"
			f.Count = gameast.NumInt(1)
		}
		addExtra(f, "from_graveyard")
	}
	for _, f := range card.Faces {
		postProcessGraveyardToLibraryTop(f)
	}
}
