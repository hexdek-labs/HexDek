package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1322 — Rapid Hybridization: "Destroy target creature. It can't be
// regenerated. That creature's controller creates a 3/3 green Frog Lizard
// creature token." The last sentence (chain_possessive_controller) had no
// case, so no Frog Lizard was made (tape g101 #344). Row is the verbatim
// prod ast_dataset.jsonl entry (2026-12-23 export).
const rapidHybridizationRow = `{"name": "Rapid Hybridization", "oracle_text": "Destroy target creature. It can't be regenerated. That creature's controller creates a 3/3 green Frog Lizard creature token.", "type_line": "Instant", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Rapid Hybridization", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_regen_tail_it", "args": [], "layer": null}, "raw": "it can't be regenerated"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chain_possessive_controller", "args": ["that creature's controller creates a 3/3 green frog lizard creature token"], "layer": null}, "raw": "that creature's controller creates a 3/3 green frog lizard creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestChainController_RapidHybridizationGivesFrogLizard(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(rapidHybridizationRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Rapid Hybridization")
	gs := sbGame(t)
	victim := addBattlefield(gs, 1, "Craw Wurm", 6, 4, "creature")
	card := &Card{Name: "Rapid Hybridization", Owner: 0, Types: []string{"instant"}, ManaCostString: "{U}", CMC: 1, AST: ast}
	sbCast(t, gs, card, 1)
	if permanentOnBattlefield(gs, victim) {
		t.Fatalf("Craw Wurm was not destroyed")
	}
	frogs := 0
	for _, p := range gs.Seats[1].Battlefield {
		if p.IsToken() && gs.PowerOf(p) == 3 && gs.ToughnessOf(p) == 3 {
			frogs++
		}
	}
	if frogs != 1 {
		t.Errorf("opponent has %d 3/3 tokens, want 1 Frog Lizard", frogs)
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			t.Errorf("caster got a token %s", p.Card.Name)
		}
	}
}

const solitudeRow = `{"name": "Solitude", "oracle_text": "Flash\nLifelink\nWhen this creature enters, exile up to one other target creature. That creature's controller gains life equal to its power.\nEvoke—Exile a white card from your hand.", "type_line": "Creature — Elemental Incarnation", "mana_cost": "{3}{W}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Solitude", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "other", "quantifier": "up_to_n", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, exile up to one other target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chain_possessive_controller", "args": ["that creature's controller gains life equal to its power"], "layer": null}, "raw": "that creature's controller gains life equal to its power"}, {"__ast_type__": "Keyword", "name": "evoke", "args": ["exile a white card from your hand"], "raw": "evoke-exile a white card from your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Solitude: "When this creature enters, exile up to one other target
// creature. That creature's controller gains life equal to its power."
func TestChainController_SolitudeControllerGainsPower(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(solitudeRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Solitude")
	gs := sbGame(t)
	victim := addBattlefield(gs, 1, "Craw Wurm", 6, 4, "creature")
	card := &Card{Name: "Solitude", Owner: 0, Types: []string{"creature", "elemental", "incarnation"},
		ManaCostString: "{3}{W}{W}", CMC: 5, BasePower: 3, BaseToughness: 2, AST: ast}
	sbCast(t, gs, card, 5)
	if permanentOnBattlefield(gs, victim) {
		t.Fatalf("Craw Wurm was not exiled")
	}
	if got := gs.Seats[1].Life; got != 26 {
		t.Errorf("opponent life %d, want 26 (gains the exiled Wurm's power 6)", got)
	}
	if got := gs.Seats[0].Life; got != 20 {
		t.Errorf("caster life %d, want 20", got)
	}
}
