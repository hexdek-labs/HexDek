package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r9 g804: Worldwalker Helm's "{1}{U}, {T}: Create a token that's a
// copy of target artifact token you control" had no legal target (its
// controller had no artifact token) and copied an opponent's Zombie token
// anyway, via a fallback scan that ignored the filter's type and
// controller. Row is the verbatim prod ast_dataset.jsonl entry.
const worldwalkerHelmR9Row = `
{"name": "Worldwalker Helm", "oracle_text": "If you would create one or more artifact tokens, instead create those tokens plus an additional Map token. (It's an artifact with \"{1}, {T}, Sacrifice this token: Target creature you control explores. Activate only as a sorcery.\")\n{1}{U}, {T}: Create a token that's a copy of target artifact token you control.", "type_line": "Artifact", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Worldwalker Helm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["you would create one or more artifact tokens", "instead create those tokens plus an additional map token"], "layer": null}, "raw": "if you would create one or more artifact tokens, instead create those tokens plus an additional map token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": [], "color": [], "keywords": [], "is_copy_of": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{1}{u}, {t}: create a token that's a copy of target artifact token you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func worldwalkerHelmR9Game(t *testing.T) (*GameState, *Permanent, gameast.Effect) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(worldwalkerHelmR9Row)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Worldwalker Helm")
	var eff gameast.Effect
	for _, ab := range ast.Abilities {
		if a, ok := ab.(*gameast.Activated); ok {
			eff = a.Effect
		}
	}
	if eff == nil {
		t.Fatal("no activated ability")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 2
	helm := addBattlefield(gs, 2, "Worldwalker Helm", 0, 0, "artifact")
	helm.Card.AST = ast
	// Non-artifact creature tokens on both sides of the table.
	CreateCreatureToken(gs, 1, "Zombie", []string{"creature", "zombie"}, 2, 2)
	CreateCreatureToken(gs, 2, "Zombie", []string{"creature", "zombie"}, 2, 2)
	return gs, helm, eff
}

func helmR9TokenNames(gs *GameState, seat int) []string {
	var out []string
	for _, p := range gs.Seats[seat].Battlefield {
		if p.IsToken() {
			out = append(out, p.Card.DisplayName())
		}
	}
	return out
}

func TestWorldwalkerHelm_NoArtifactTokenCopiesNothing(t *testing.T) {
	gs, helm, eff := worldwalkerHelmR9Game(t)
	ResolveEffect(gs, helm, eff)
	if got := helmR9TokenNames(gs, 2); len(got) != 1 {
		t.Fatalf("seat 2 tokens %v, want just its Zombie (no artifact token to copy)", got)
	}
}

func TestWorldwalkerHelm_CopiesItsControllersArtifactToken(t *testing.T) {
	gs, helm, eff := worldwalkerHelmR9Game(t)
	CreateTreasureToken(gs, 2)
	before := len(helmR9TokenNames(gs, 2))
	ResolveEffect(gs, helm, eff)
	got := helmR9TokenNames(gs, 2)
	if len(got) <= before {
		t.Fatalf("seat 2 tokens %v, want a copy of its Treasure", got)
	}
	for _, n := range got[before:] {
		if strings.Contains(strings.ToLower(n), "zombie") {
			t.Fatalf("Helm copied a Zombie: %v", got)
		}
	}
}
