package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Gain control of X target creatures" (Mass Manipulation), "untap X
// target lands" (Candelabra of Tawnos, Magus of the Candelabra): the
// exporter writes the target Count as "x", which the picker couldn't read,
// so every X picked ONE target. 4 seats; verbatim prod ast_dataset.jsonl.

func xCountAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(xTargetCountRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	return ast
}

func xCountGame() *GameState {
	gs := NewGameState(4, rand.New(rand.NewSource(7)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	return gs
}

func TestXTargetCount_MassManipulationTakesXCreatures(t *testing.T) {
	for _, x := range []int{1, 2, 3} {
		gs := xCountGame()
		var opp []*Permanent
		for s := 1; s <= 3; s++ {
			opp = append(opp, addBattlefield(gs, s, "Opp Bear", 2, 2, "creature"))
		}
		card := &Card{Name: "Mass Manipulation", Owner: 0, Types: []string{"sorcery"}, CMC: 4, AST: xCountAST(t, "Mass Manipulation")}
		gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 0, Card: card, ChosenX: x, Effect: collectSpellEffect(card)})
		ResolveStackTop(gs)
		stolen := 0
		for _, p := range opp {
			if p.Controller == 0 {
				stolen++
			}
		}
		if stolen != x {
			t.Errorf("X=%d: Mass Manipulation took %d creatures, want %d", x, stolen, x)
		}
	}
}

func TestXTargetCount_CandelabraUntapsXLands(t *testing.T) {
	for _, name := range []string{"Candelabra of Tawnos", "Magus of the Candelabra"} {
		gs := xCountGame()
		var lands []*Permanent
		for i := 0; i < 5; i++ {
			l := addBattlefield(gs, 0, "Island", 0, 0, "land")
			l.Tapped = true
			lands = append(lands, l)
		}
		types := []string{"artifact"}
		if name == "Magus of the Candelabra" {
			types = []string{"creature"}
		}
		src := addBattlefieldWithAST(gs, 0, name, 1, 2, xCountAST(t, name), types...)
		gs.Seats[0].ManaPool = 3
		if err := ActivateAbility(gs, 0, src, 0, nil); err != nil {
			t.Fatalf("%s: activate: %v", name, err)
		}
		DrainStack(gs)
		untapped := 0
		for _, l := range lands {
			if !l.Tapped {
				untapped++
			}
		}
		if untapped != 3 {
			t.Errorf("%s with X=3 untapped %d lands, want 3", name, untapped)
		}
	}
}

const xTargetCountRows = `
{"name": "Mass Manipulation", "oracle_text": "Gain control of X target creatures and/or planeswalkers.", "type_line": "Sorcery", "mana_cost": "{X}{X}{U}{U}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mass Manipulation", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainControl", "kind": "gain_control", "target": {"__ast_type__": "Filter", "base": "creatures and/or planeswalkers", "quantifier": "one", "count": "x", "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "permanent"}], "layer": null}, "raw": "gain control of x target creatures and/or planeswalkers"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Candelabra of Tawnos", "oracle_text": "{X}, {T}: Untap X target lands.", "type_line": "Artifact", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Candelabra of Tawnos", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{x}", "generic": 0, "color": [], "is_x": true, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "land", "quantifier": "exact", "count": "x", "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{x}, {t}: untap x target lands"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Magus of the Candelabra", "oracle_text": "{X}, {T}: Untap X target lands.", "type_line": "Creature — Human Wizard", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Magus of the Candelabra", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{x}", "generic": 0, "color": [], "is_x": true, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "land", "quantifier": "exact", "count": "x", "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{x}, {t}: untap x target lands"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
