package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1290 (remainder) — "var" amounts that count something: "N for each
// <thing>", "X, where X is the number of <thing>", "equal to the number of
// <thing>", and "discard your hand". All evaluated to 0 (draw / discard
// floored to 1). Rows are verbatim prod ast_dataset.jsonl entries
// (2026-12-23 export).
const varCountRows = `
{"name": "Bedlam Reveler", "oracle_text": "This spell costs {1} less to cast for each instant and sorcery card in your graveyard.\nProwess (Whenever you cast a noncreature spell, this creature gets +1/+1 until end of turn.)\nWhen this creature enters, discard your hand, then draw three cards.", "type_line": "Creature — Devil Horror", "mana_cost": "{6}{R}{R}", "cmc": 8.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Bedlam Reveler", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "this_spell_colored_cost_reduce", "args": ["{1}", "for each instant and sorcery card in your graveyard"], "layer": null}, "raw": "this spell costs {1} less to cast for each instant and sorcery card in your graveyard"}, {"__ast_type__": "Keyword", "name": "prowess", "args": [], "raw": "prowess"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Discard", "kind": "discard", "count": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "controller"}, {"__ast_type__": "Draw", "kind": "draw", "count": 3, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, discard your hand, then draw three cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Folk Medicine", "oracle_text": "You gain 1 life for each creature you control.\nFlashback {1}{W} (You may cast this card from your graveyard for its flashback cost. Then exile it.)", "type_line": "Instant", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Folk Medicine", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain 1 life for each creature you control"}, {"__ast_type__": "Keyword", "name": "flashback", "args": ["{1}{w}"], "raw": "flashback {1}{w}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Collective Unconscious", "oracle_text": "Draw a card for each creature you control.", "type_line": "Sorcery", "mana_cost": "{4}{G}{G}", "cmc": 6.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Collective Unconscious", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card for each creature you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Malakir Blood-Priest", "oracle_text": "When this creature enters, each opponent loses X life and you gain X life, where X is the number of creatures in your party. (Your party consists of up to one each of Cleric, Rogue, Warrior, and Wizard.)", "type_line": "Creature — Vampire Cleric", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Malakir Blood-Priest", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": "x", "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, each opponent loses x life and you gain x life, where x is the number of creatures in your party"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func varCountAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(varCountRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

// Folk Medicine with three creatures: gain 3.
func TestVarCount_FolkMedicineGainsPerCreature(t *testing.T) {
	gs := sbGame(t)
	for i := 0; i < 3; i++ {
		addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	}
	addBattlefield(gs, 0, "Forest", 0, 0, "land")
	addBattlefield(gs, 1, "Hill Giant", 3, 3, "creature")
	card := &Card{Name: "Folk Medicine", Owner: 0, Types: []string{"instant"}, ManaCostString: "{2}{G}", CMC: 3,
		AST: varCountAST(t, "Folk Medicine")}
	sbCast(t, gs, card, 3)
	if got := gs.Seats[0].Life; got != 23 {
		t.Errorf("life %d, want 23 (gain 1 for each of 3 creatures)", got)
	}
}

// Collective Unconscious draws one card per creature — and none with none.
func TestVarCount_CollectiveUnconsciousDrawsPerCreature(t *testing.T) {
	gs := sbGame(t)
	addLibrary(gs, 0, "a", "b", "c", "d", "e")
	for i := 0; i < 4; i++ {
		addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	}
	card := &Card{Name: "Collective Unconscious", Owner: 0, Types: []string{"sorcery"}, ManaCostString: "{4}{G}{G}", CMC: 6,
		AST: varCountAST(t, "Collective Unconscious")}
	before := len(gs.Seats[0].Hand)
	sbCast(t, gs, card, 6)
	if got := len(gs.Seats[0].Hand) - before; got != 4 {
		t.Errorf("drew %d, want 4 (one per creature)", got)
	}

	gs = sbGame(t)
	card = &Card{Name: "Collective Unconscious", Owner: 0, Types: []string{"sorcery"}, ManaCostString: "{4}{G}{G}", CMC: 6,
		AST: varCountAST(t, "Collective Unconscious")}
	before = len(gs.Seats[0].Hand)
	sbCast(t, gs, card, 6)
	if got := len(gs.Seats[0].Hand) - before; got != 0 {
		t.Errorf("drew %d with no creatures, want 0", got)
	}
}

// Malakir Blood-Priest with a full party (Cleric + Rogue + Warrior +
// Wizard, the Priest itself being the Cleric): opponent loses 4, you gain 4.
func TestVarCount_MalakirBloodPriestDrainsParty(t *testing.T) {
	gs := sbGame(t)
	addBattlefield(gs, 0, "Rogue", 1, 1, "creature", "rogue")
	addBattlefield(gs, 0, "Warrior", 1, 1, "creature", "warrior")
	addBattlefield(gs, 0, "Wizard", 1, 1, "creature", "wizard")
	card := &Card{Name: "Malakir Blood-Priest", Owner: 0, Types: []string{"creature", "vampire", "cleric"},
		ManaCostString: "{3}{B}", CMC: 4, BasePower: 2, BaseToughness: 2,
		AST: varCountAST(t, "Malakir Blood-Priest")}
	sbCast(t, gs, card, 4)
	if got := gs.Seats[1].Life; got != 16 {
		t.Errorf("opponent life %d, want 16 (party of 4)", got)
	}
	if got := gs.Seats[0].Life; got != 24 {
		t.Errorf("controller life %d, want 24 (party of 4)", got)
	}
}

// Bedlam Reveler discards the whole hand, not one card, then draws three.
func TestVarCount_BedlamRevelerDiscardsWholeHand(t *testing.T) {
	gs := sbGame(t)
	addHand(gs, 0, "h1", "h2", "h3", "h4")
	card := &Card{Name: "Bedlam Reveler", Owner: 0, Types: []string{"creature", "devil", "horror"},
		ManaCostString: "{6}{R}{R}", CMC: 8, BasePower: 3, BaseToughness: 4,
		AST: varCountAST(t, "Bedlam Reveler")}
	sbCast(t, gs, card, 8)
	for _, c := range gs.Seats[0].Hand {
		if strings.HasPrefix(c.Name, "h") {
			t.Errorf("%s still in hand; the whole hand should be discarded", c.Name)
		}
	}
	if got := len(gs.Seats[0].Graveyard); got != 4 {
		t.Errorf("graveyard %d, want 4 discarded", got)
	}
}
