package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r6 g503 #314: Command Beacon was sacrificed and its effect ("Put
// your commander into your hand from the command zone") resolved as a
// residual doing nothing. Row as exported by scripts/export_ast_dataset.py.
const commandBeaconRow = `{"name": "Command Beacon", "oracle_text": "{T}: Add {C}.\n{T}, Sacrifice this land: Put your commander into your hand from the command zone.", "type_line": "Land", "ast": {"__ast_type__": "CardAST", "name": "Command Beacon", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put your commander into your hand from the command zone"], "layer": null}, "timing_restriction": null, "raw": "{t}, sacrifice this land: put your commander into your hand from the command zone"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestCommandBeacon_PutsCommanderIntoHand(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.CommanderFormat = true
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	cmdr := &Card{Name: "Sin, Spira's Punishment", Owner: 0, Types: []string{"creature", "legendary"}}
	gs.Seats[0].CommanderNames = []string{cmdr.Name}
	gs.Seats[0].CommandZone = append(gs.Seats[0].CommandZone, cmdr)
	corpus, err := astload.LoadReader(strings.NewReader(commandBeaconRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Command Beacon")
	if !ok {
		t.Fatal("row not loaded")
	}
	beacon := addBattlefield(gs, 0, "Command Beacon", 0, 0, "land")
	beacon.Card.AST = ast
	if err := ActivateAbility(gs, 0, beacon, 1, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	inHand := false
	for _, c := range gs.Seats[0].Hand {
		inHand = inHand || c == cmdr
	}
	if !inHand {
		t.Fatal("the commander was not put into its owner's hand")
	}
	for _, c := range gs.Seats[0].CommandZone {
		if c == cmdr {
			t.Fatal("the commander is still in the command zone")
		}
	}
}
