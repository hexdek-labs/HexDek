package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// named_land_tokens.go — #1321 (Mutable Explorer / Culling Ritual).
//
// "Create a tapped Mutavault token. (It's a land with '{T}: Add {C}' and
// '{1}: This token becomes a 2/2 creature with all creature types until
// end of turn. It's still a land.')" parses to CreateToken{types:
// [mutavault]}. The generic minter made a typeless "mutavault Token" —
// not a land, with no abilities — so Culling Ritual ("destroy each
// nonland permanent with mana value 2 or less") destroyed it, and it
// never tapped for mana. A token named after a card is that card's
// characteristics, as its reminder text spells out; the engine has no
// card-by-name lookup at resolution time, so the one such land token in
// the corpus is defined here.

type namedLandToken struct {
	name string
	ast  func() *gameast.CardAST
}

// "tapped" comes from the creating ability (astload recovers the word the
// parser drops for these token shapes), not from the token definition.
var namedLandTokens = map[string]namedLandToken{
	"mutavault": {name: "Mutavault", ast: mutavaultTokenAST},
}

func mutavaultTokenAST() *gameast.CardAST {
	return &gameast.CardAST{
		Name: "Mutavault",
		Abilities: []gameast.Ability{
			&gameast.Activated{
				Cost:   gameast.Cost{Tap: true},
				Effect: &gameast.AddMana{Pool: []gameast.ManaSymbol{{Raw: "{c}", Color: []string{"C"}}}},
				Raw:    "{t}: add {c}",
			},
			&gameast.Activated{
				Cost: gameast.Cost{Mana: &gameast.ManaCost{Symbols: []gameast.ManaSymbol{{Raw: "{1}", Generic: 1}}}},
				Effect: &gameast.ModificationEffect{ModKind: "animate_subject", Args: []interface{}{
					[]interface{}{"subj", "this land"}, []interface{}{"pt", ""},
					[]interface{}{"descr", "2/2"}, []interface{}{"type", "creature"},
				}},
				Raw: "{1}: this land becomes a 2/2 creature with all creature types until end of turn",
			},
			&gameast.Static{
				Modification: &gameast.Modification{ModKind: "type_add_still", Args: []interface{}{"land"}},
				Raw:          "it's still a land",
			},
		},
	}
}

// lookupNamedLandToken returns the definition when a CreateToken's types
// (ignoring "token") are exactly one known named-land-token word.
func lookupNamedLandToken(types []string) (namedLandToken, bool) {
	var words []string
	for _, t := range types {
		lt := strings.ToLower(strings.TrimSpace(t))
		if lt != "" && lt != "token" {
			words = append(words, lt)
		}
	}
	if len(words) != 1 {
		return namedLandToken{}, false
	}
	d, ok := namedLandTokens[words[0]]
	return d, ok
}
