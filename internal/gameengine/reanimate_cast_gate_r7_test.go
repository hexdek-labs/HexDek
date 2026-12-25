package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r7 g601/g603/g606: Reanimate and Unearth were cast with no legal
// target card in a graveyard and resolved doing nothing (CR 601.2c). Rows
// are the prod ast_dataset.jsonl entries.
const reanimateRows = `{"name": "Reanimate", "oracle_text": "Put target creature card from a graveyard onto the battlefield under your control. You lose life equal to that card's mana value.", "type_line": "Sorcery", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Reanimate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}], "layer": null}, "raw": "put target creature card from a graveyard onto the battlefield under your control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you lose life equal to that card's mana value"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Unearth", "oracle_text": "Return target creature card with mana value 3 or less from your graveyard to the battlefield.\nCycling {2} ({2}, Discard this card: Draw a card.)", "type_line": "Sorcery", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Unearth", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}], "layer": null}, "raw": "return target creature card with mana value 3 or less from your graveyard to the battlefield"}, {"__ast_type__": "Keyword", "name": "cycling", "args": ["{2}"], "raw": "cycling {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func reanimateCastGame(t *testing.T, name, mana string, cmc int) (*GameState, *Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(reanimateRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %s", name)
	}
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	c := &Card{Name: name, Owner: 0, Types: []string{"sorcery"}, CMC: cmc, ManaCostString: mana, AST: ast}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
	AddMana(gs, gs.Seats[0], "B", 3, "probe")
	AddMana(gs, gs.Seats[0], "W", 3, "probe")
	return gs, c
}

func gyCard(name string, owner, cmc int, types ...string) *Card {
	return &Card{Name: name, Owner: owner, Types: types, CMC: cmc, ManaCostString: "{X}"}
}

func TestReanimateCastGate_NeedsACreatureCardInAnyGraveyard(t *testing.T) {
	gs, c := reanimateCastGame(t, "Reanimate", "{B}", 1)
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, gyCard("Enter the Enigma", 0, 1, "sorcery"))
	if err := CastSpell(gs, 0, c, nil); err == nil {
		t.Fatal("Reanimate was cast with no creature card in any graveyard")
	}
	gs2, c2 := reanimateCastGame(t, "Reanimate", "{B}", 1)
	gs2.Seats[1].Graveyard = append(gs2.Seats[1].Graveyard, gyCard("Dead Bear", 1, 2, "creature"))
	if err := CastSpell(gs2, 0, c2, nil); err != nil {
		t.Fatalf("Reanimate not castable with a creature card in an opponent's graveyard: %v", err)
	}
}

func TestReanimateCastGate_UnearthYourGraveyardManaValue3(t *testing.T) {
	gs, c := reanimateCastGame(t, "Unearth", "{B}", 1)
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, gyCard("Their Bear", 1, 2, "creature"))
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, gyCard("Big", 0, 5, "creature"))
	if err := CastSpell(gs, 0, c, nil); err == nil {
		t.Fatal("Unearth was cast with no creature card of mana value 3 or less in its caster's graveyard")
	}
	gs2, c2 := reanimateCastGame(t, "Unearth", "{B}", 1)
	gs2.Seats[0].Graveyard = append(gs2.Seats[0].Graveyard, gyCard("Small", 0, 3, "creature"))
	if err := CastSpell(gs2, 0, c2, nil); err != nil {
		t.Fatalf("Unearth not castable with a mana value 3 creature card in your graveyard: %v", err)
	}
}
