package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r11 #424-#431: Demolition Field's sacrifice ability logged
// untyped_effect raw=<per-card:demolition_field_sac_strip_fetch> and did
// nothing: no land destroyed, no basic fetched. Verbatim prod row.
const demolitionFieldRow = `{"name": "Demolition Field", "oracle_text": "{T}: Add {C}.\n{2}, {T}, Sacrifice this land: Destroy target nonbasic land an opponent controls. That land's controller may search their library for a basic land card, put it onto the battlefield, then shuffle. You may search your library for a basic land card, put it onto the battlefield, then shuffle.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Demolition Field", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{C}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{T}: Add {C}."}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["{2}"]}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<per-card:demolition_field_sac_strip_fetch>"], "layer": null}, "timing_restriction": null, "raw": "<per-card:demolition_field_sac_strip_fetch>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["demolition_field_symmetric_basic_fetch"], "layer": null}, "raw": "<per-card:demolition_field_symmetric_basic_fetch>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestDemolitionField_DestroysNonbasicAndBothFetch(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(demolitionFieldRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Demolition Field")
	if !ok {
		t.Fatal("no Demolition Field row")
	}
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 18, 0, "main", "precombat_main"
	field := addPerm(gs, 0, "Demolition Field", "land")
	field.Card.AST = ast
	tower := addPerm(gs, 2, "Gaea's Cradle", "legendary", "land")
	addPerm(gs, 3, "Forest", "basic", "land", "forest")
	gs.Seats[0].Library = []*gameengine.Card{{Name: "Plains", Owner: 0, Types: []string{"basic", "land", "plains"}}}
	gs.Seats[2].Library = []*gameengine.Card{{Name: "Island", Owner: 2, Types: []string{"basic", "land", "island"}}}
	gameengine.AddMana(gs, gs.Seats[0], "C", 2, "test")
	if err := gameengine.ActivateAbility(gs, 0, field, 1, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	for _, p := range gs.Seats[2].Battlefield {
		if p == tower {
			t.Fatal("the opponent's nonbasic land was not destroyed")
		}
	}
	if !permanentOnBattlefield(gs, 2, "Island") {
		t.Fatal("the destroyed land's controller did not fetch a basic")
	}
	if !permanentOnBattlefield(gs, 0, "Plains") {
		t.Fatal("Demolition Field's controller did not fetch a basic")
	}
	if permanentOnBattlefield(gs, 0, "Demolition Field") {
		t.Error("Demolition Field was not sacrificed")
	}
	if gs.Seats[0].ManaPool != 0 {
		t.Errorf("mana pool %d after activation, want 0 ({2} paid)", gs.Seats[0].ManaPool)
	}
	if !permanentOnBattlefield(gs, 3, "Forest") {
		t.Fatal("a basic land was destroyed")
	}
}
