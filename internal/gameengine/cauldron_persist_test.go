package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r11 #2382: Cauldron Haze ("Choose any number of target creatures.
// Each of those creatures gains persist until end of turn.") resolved as
// parsed_effect_residual and granted nothing. Cauldron of Souls' {T}
// ability has the same two-piece export. Verbatim prod rows.
const cauldronRows = `{"name": "Cauldron Haze", "oracle_text": "Choose any number of target creatures. Each of those creatures gains persist until end of turn. (When it dies, if it had no -1/-1 counters on it, return it to the battlefield under its owner's control with a -1/-1 counter on it.)", "type_line": "Instant", "mana_cost": "{1}{W/B}", "cmc": 2.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Cauldron Haze", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["choose any number of target creatures"], "layer": null}], "layer": null}, "raw": "choose any number of target creatures"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each of those creatures gains persist until end of turn"], "layer": null}, "raw": "each of those creatures gains persist until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Cauldron of Souls", "oracle_text": "{T}: Choose any number of target creatures. Each of those creatures gains persist until end of turn. (When it dies, if it had no -1/-1 counters on it, return it to the battlefield under its owner's control with a -1/-1 counter on it.)", "type_line": "Artifact", "mana_cost": "{5}", "cmc": 5.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Cauldron of Souls", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["choose any number of target creatures"], "layer": null}, "timing_restriction": null, "raw": "{t}: choose any number of target creatures"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each of those creatures gains persist until end of turn"], "layer": null}, "raw": "each of those creatures gains persist until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func cauldronAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(cauldronRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return ast
}

func persistReturned(t *testing.T, gs *GameState, seat int, name string) {
	t.Helper()
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Card.Name == name {
			if p.Counters["-1/-1"] != 1 {
				t.Fatalf("%s returned without a -1/-1 counter (%v)", name, p.Counters)
			}
			return
		}
	}
	t.Fatalf("%s did not return: persist was not granted", name)
}

func TestCauldronHaze_GrantsPersistUntilEndOfTurn(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 49, 2, "main", "precombat_main"
	bear := addBattlefield(gs, 2, "Bear", 2, 2, "creature")
	bear.Owner = 2
	card := &Card{Name: "Cauldron Haze", Owner: 2, Types: []string{"instant"}, AST: cauldronAST(t, "Cauldron Haze"),
		ManaCostString: "{1}{W/B}", CMC: 2, Colors: []string{"W", "B"}}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, card)
	AddMana(gs, gs.Seats[2], "W", 1, "test")
	AddMana(gs, gs.Seats[2], "C", 1, "test")
	if err := CastSpell(gs, 2, card, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	DestroyPermanent(gs, bear, nil)
	DrainStack(gs)
	persistReturned(t, gs, 2, "Bear")
}

func TestCauldronOfSouls_TapGrantsPersist(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 12, 1, "main", "precombat_main"
	cauldron := addBattlefield(gs, 1, "Cauldron of Souls", 0, 0, "artifact")
	cauldron.Card.AST = cauldronAST(t, "Cauldron of Souls")
	bear := addBattlefield(gs, 1, "Bear", 2, 2, "creature")
	bear.Owner = 1
	if err := ActivateAbility(gs, 1, cauldron, 0, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	DestroyPermanent(gs, bear, nil)
	DrainStack(gs)
	persistReturned(t, gs, 1, "Bear")
}
