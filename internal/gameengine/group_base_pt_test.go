package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r12 g1106 #1652: with nine Wraiths after the new token, Lord of the
// Nazgûl's "Wraiths you control have base power and toughness 9/9 until
// end of turn" logged untyped_effect and the tokens stayed 3/3. Verbatim
// prod row.
const lordOfTheNazgulRow = `{"name": "Lord of the Nazgûl", "oracle_text": "Flying\nWraiths you control have protection from Ring-bearers.\nWhenever you cast an instant or sorcery spell, create a 3/3 black Wraith creature token with menace. Then if you control nine or more Wraiths, Wraiths you control have base power and toughness 9/9 until end of turn.", "type_line": "Legendary Creature — Wraith Noble", "mana_cost": "{3}{U}{B}", "cmc": 5.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "Lord of the Nazgûl", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["wraiths you control have protection from ring-bearers"], "layer": null}, "raw": "wraiths you control have protection from ring-bearers"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [3, 3], "types": ["wraith"], "color": ["B"], "keywords": ["menace"], "is_copy_of": null, "legendary": false, "tapped": false}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["you control nine or more wraiths"]}, "body": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["wraiths you control have base power and toughness 9/9 until end of turn"], "layer": null}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast an instant or sorcery spell, create a 3/3 black wraith creature token with menace. then if you control nine or more wraiths, wraiths you control have base power and toughness 9/9 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestGroupBasePT_LordOfTheNazgulNineWraiths(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(lordOfTheNazgulRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Lord of the Nazgûl")
	if !ok {
		t.Fatal("no Lord of the Nazgûl row")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 45, 2, "main", "precombat_main"
	lord := addBattlefield(gs, 2, "Lord of the Nazgûl", 4, 3, "legendary", "creature", "wraith", "noble")
	lord.Card.AST = ast
	var wraiths []*Permanent
	for i := 0; i < 7; i++ {
		wraiths = append(wraiths, addBattlefield(gs, 2, "Wraith Token", 3, 3, "token", "creature", "wraith"))
	}
	bear := addBattlefield(gs, 2, "Bear", 2, 2, "creature", "bear")
	spell := &Card{Name: "Opt", Owner: 2, Types: []string{"instant"}, CMC: 1, ManaCostString: "{U}"}
	fireCastTriggers(gs, 2, spell)
	DrainStack(gs)
	for _, w := range wraiths {
		if gs.PowerOf(w) != 9 || gs.ToughnessOf(w) != 9 {
			t.Fatalf("a Wraith is %d/%d with nine Wraiths, want 9/9", gs.PowerOf(w), gs.ToughnessOf(w))
		}
	}
	if gs.PowerOf(lord) != 9 {
		t.Fatalf("Lord of the Nazgûl (a Wraith) has power %d, want 9", gs.PowerOf(lord))
	}
	if gs.PowerOf(bear) != 2 {
		t.Fatalf("the non-Wraith Bear has power %d, want 2", gs.PowerOf(bear))
	}
	ScanExpiredDurations(gs, "ending", "cleanup")
	if gs.PowerOf(wraiths[0]) != 3 {
		t.Fatalf("Wraith power %d after cleanup, want 3", gs.PowerOf(wraiths[0]))
	}
}
