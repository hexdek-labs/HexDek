package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r11 g1004 #1233-#1245: Golgari Rot Farm ("When this land enters,
// return a land you control to its owner's hand") fizzled with
// all_targets_illegal after Simic Growth Chamber had already bounced the
// same land, and S3 kept an extra land. The text has no "target": the
// land is chosen on resolution and the trigger can't fizzle. Row is the
// verbatim prod ast_dataset.jsonl entry (its export says targeted: true).
const golgariRotFarmRow = `{"name": "Golgari Rot Farm", "oracle_text": "This land enters tapped.\nWhen this land enters, return a land you control to its owner's hand.\n{T}: Add {B}{G}.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Golgari Rot Farm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this land enters tapped"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "land", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "intervening_if": null, "timing_restriction": null, "raw": "when this land enters, return a land you control to its owner's hand"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {b}{g}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestGolgariRotFarm_ReturnIsUntargetedAndCannotFizzle(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(golgariRotFarmRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Golgari Rot Farm")
	var trig *gameast.Triggered
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			trig = tr
		}
	}
	if trig == nil {
		t.Fatal("no ETB trigger")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 3
	farm := addBattlefieldWithAST(gs, 3, "Golgari Rot Farm", 0, 0, ast, "land")
	swamp := addTestPerm(gs, 3, "Swamp", "land")
	_ = addTestPerm(gs, 3, "Forest", "land")

	item := PushTriggeredAbilityNode(gs, farm, trig)
	if item == nil {
		t.Fatal("trigger not pushed")
	}
	// Another effect returns a land first: the one the trigger locked in
	// as its target if it (wrongly) chose one, else the Swamp.
	gone := swamp
	for _, tg := range item.Targets {
		if tg.Permanent != nil {
			gone = tg.Permanent
		}
	}
	BouncePermanent(gs, gone, nil, "hand")
	DrainStack(gs)

	if got := len(gs.Seats[3].Hand); got != 2 {
		t.Fatalf("seat 3 hand has %d land(s), want 2 (the earlier bounce plus Rot Farm's return; the trigger must not fizzle)", got)
	}
	for _, ev := range gs.EventLog {
		if ev.Kind == "fizzle" && ev.Source == "Golgari Rot Farm" {
			t.Fatalf("Rot Farm's untargeted trigger fizzled: %+v", ev)
		}
	}
}
