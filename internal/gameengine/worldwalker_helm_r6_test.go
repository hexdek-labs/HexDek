package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r5 g404 / r6 g505: Worldwalker Helm's "{1}{U}, {T}: Create a token
// that's a copy of target artifact token you control" copied Tree of Tales
// and Sol Ring (nontoken cards). The exporter dropped "token" from the copy
// source filter. Verbatim prod AST row.
const worldwalkerHelmRow = `{"name": "Worldwalker Helm", "oracle_text": "If you would create one or more artifact tokens, instead create those tokens plus an additional Map token. (It's an artifact with \"{1}, {T}, Sacrifice this token: Target creature you control explores. Activate only as a sorcery.\")\n{1}{U}, {T}: Create a token that's a copy of target artifact token you control.", "type_line": "Artifact", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Worldwalker Helm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["you would create one or more artifact tokens", "instead create those tokens plus an additional map token"], "layer": null}, "raw": "if you would create one or more artifact tokens, instead create those tokens plus an additional map token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": [], "color": [], "keywords": [], "is_copy_of": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{1}{u}, {t}: create a token that's a copy of target artifact token you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestWorldwalkerHelm_CopiesOnlyArtifactTokens(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(worldwalkerHelmRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Worldwalker Helm")
	var copyEff gameast.Effect
	for _, ab := range ast.Abilities {
		if a, ok := ab.(*gameast.Activated); ok {
			if ct, ok := a.Effect.(*gameast.CreateToken); ok && ct.IsCopyOf != nil {
				copyEff = ct
			}
		}
	}
	if copyEff == nil {
		t.Fatal("no copy ability")
	}
	gs := NewGameState(2, rand.New(rand.NewSource(59)), nil)
	gs.Turn, gs.Active = 3, 0
	helm := addBattlefieldWithAST(gs, 0, "Worldwalker Helm", 0, 0, ast, "artifact")
	addBattlefield(gs, 0, "Sol Ring", 0, 0, "artifact")
	addBattlefield(gs, 0, "Tree of Tales", 0, 0, "artifact", "land")
	before := len(gs.Seats[0].Battlefield)
	ResolveEffect(gs, helm, copyEff)
	for _, p := range gs.Seats[0].Battlefield[before:] {
		t.Fatalf("with no artifact token, the Helm copied %s", p.Card.Name)
	}
	gremlin := CreateCreatureToken(gs, 0, "Gremlin Token", []string{"artifact", "creature", "gremlin"}, 2, 2)
	_ = gremlin
	before = len(gs.Seats[0].Battlefield)
	ResolveEffect(gs, helm, copyEff)
	made := gs.Seats[0].Battlefield[before:]
	if len(made) != 1 || made[0].Card.DisplayName() != "Gremlin Token" {
		names := []string{}
		for _, p := range made {
			names = append(names, p.Card.DisplayName())
		}
		t.Fatalf("the Helm made %v, want one copy of the Gremlin Token", names)
	}
}
