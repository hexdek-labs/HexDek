package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1513 / tape r7 g603: Urza's Saga chapter II made a Construct directly
// (no {2}, no tap) instead of granting "{2}, {T}: Create a 0/0 Construct".
// The prod row keeps the granted ability as an Activated node with the {2}
// stuck in Cost.Extra, usable from chapter I for free. Row from the prod
// ast_dataset.jsonl.
const urzasSagaRow = `{"name": "Urza's Saga", "oracle_text": "(As this Saga enters and after your draw step, add a lore counter. Sacrifice after III.)\nI — This Saga gains \"{T}: Add {C}.\"\nII — This Saga gains \"{2}, {T}: Create a 0/0 colorless Construct artifact creature token with 'This token gets +1/+1 for each artifact you control.'\"\nIII — Search your library for an artifact card with mana cost {0} or {1}, put it onto the battlefield, then shuffle.", "type_line": "Enchantment Land — Urza's Saga", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Urza's Saga", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["i - this saga gains \"{t}"]}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "i - this saga gains \"{t}: add {c}.\""}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["ii - this saga gains \"{2}"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [0, 0], "types": ["construct"], "color": ["colorless"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "ii - this saga gains \"{2}, {t}: create a 0/0 colorless construct artifact creature token with 'this token gets +1/+1 for each artifact you control.'\""}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "search your library for an artifact card with mana cost {0} or {1}, put it onto the battlefield, then shuffle"], "layer": null}, "raw": "iii - search your library for an artifact card with mana cost {0} or {1}, put it onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func urzasSagaPerm(t *testing.T, gs *gameengine.GameState) *gameengine.Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(urzasSagaRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Urza's Saga")
	if !ok {
		t.Fatal("no AST row for Urza's Saga")
	}
	p := addPerm(gs, 0, "Urza's Saga", "enchantment", "land", "urza's", "saga")
	p.Card.AST = ast
	gameengine.FirePermanentETBTriggers(gs, p)
	gameengine.DrainStack(gs)
	return p
}

func sagaConstructs(gs *gameengine.GameState) int {
	n := 0
	for _, q := range gs.Seats[0].Battlefield {
		if q.IsToken() && cardHasType(q.Card, "construct") {
			n++
		}
	}
	return n
}

func TestUrzasSagaR7_ChapterTwoGrantsTheAbility(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	saga := urzasSagaPerm(t, gs)
	if gameengine.ActivationLimitAllows(gs, saga, 1) {
		t.Fatal("the chapter II ability is usable at chapter I")
	}
	saga.Counters["lore"] = 2
	urzasSagaLore(gs, saga, map[string]interface{}{})
	gameengine.DrainStack(gs)
	if n := sagaConstructs(gs); n != 0 {
		t.Fatalf("chapter II made %d Construct(s) by itself; it only grants the ability", n)
	}
	if !gameengine.ActivationLimitAllows(gs, saga, 1) {
		t.Fatal("the chapter II ability should be usable at chapter II")
	}
	addPerm(gs, 0, "Sol Ring", "artifact")
	gameengine.AddMana(gs, gs.Seats[0], "C", 2, "probe")
	if err := gameengine.ActivateAbility(gs, 0, saga, 1, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gameengine.DrainStack(gs)
	if n := sagaConstructs(gs); n != 1 {
		t.Fatalf("activation made %d Construct(s), want 1", n)
	}
	if !saga.Tapped {
		t.Fatal("the Saga should be tapped to activate")
	}
	if gs.Seats[0].ManaPool != 0 {
		t.Fatalf("pool after paying {2} is %d, want 0", gs.Seats[0].ManaPool)
	}
}
