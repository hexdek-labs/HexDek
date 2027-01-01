package astload

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Plunge into Darkness exports its two modes and its entwine keyword once
// the per-card placeholder stub is gone (scripts/test_plunge_any_number.py).
// Row from a candidate export with that change.
func TestLoad_PlungeIntoDarknessIsAChoice(t *testing.T) {
	c, err := LoadReader(strings.NewReader(plungeRowExport))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get("Plunge into Darkness")
	if !ok {
		t.Fatal("missing")
	}
	var ch *gameast.Choice
	entwine := false
	for _, ab := range ast.Abilities {
		switch a := ab.(type) {
		case *gameast.Static:
			if a.Modification != nil && len(a.Modification.Args) > 0 {
				if c, ok := a.Modification.Args[0].(*gameast.Choice); ok {
					ch = c
				}
			}
			if a.Modification != nil && a.Modification.ModKind == "custom" {
				t.Errorf("still a custom placeholder")
			}
		case *gameast.Keyword:
			entwine = entwine || a.Name == "entwine"
		}
	}
	if ch == nil || len(ch.Options) != 2 || !entwine {
		t.Errorf("choice=%v entwine=%v, want two modes and entwine", ch, entwine)
	}
}

const plungeRowExport = `{"name": "Plunge into Darkness", "oracle_text": "Choose one —\n• Sacrifice any number of creatures. You gain 3 life for each creature sacrificed this way.\n• Pay any amount of life, then look at that many cards from the top of your library. Put one of those cards into your hand and exile the rest.\nEntwine {B} (Choose both if you pay the entwine cost.)", "type_line": "Instant", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Plunge into Darkness", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Modification", "kind": "sacrifice_effect", "args": ["sacrifice any number of creatures. you gain 3 life for each creature sacrificed this way"], "layer": null}, {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "pay_any_amount_life", "args": [], "layer": null}, {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["look at that many cards from the top of your library. put one of those cards into your hand"], "layer": null}]}, {"__ast_type__": "Modification", "kind": "exile_effect", "args": ["exile the rest"], "layer": null}]}], "pick": 1, "or_more": false}], "layer": null}, "raw": "choose one — • sacrifice any number of creatures. you gain 3 life for each creature sacrificed this way. ; • pay any amount of life, then look at that many cards from the top of your library. put one of those cards into your hand and exile the rest"}, {"__ast_type__": "Keyword", "name": "entwine", "args": ["{b}"], "raw": "entwine {b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
