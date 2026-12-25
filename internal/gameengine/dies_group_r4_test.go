package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Whenever one or more [other] creatures die" triggers once for creatures
// dying together (CR 603.2c). The per-creature observer walk fired them
// once per creature (Great Fierce Bee scried once per dying creature); the
// once-each-turn ones (Morbid Opportunist, Homicide Investigator) must
// still fire once a turn. Rows are verbatim prod ast_dataset.jsonl entries.
const diesGroupRows = `
{"name": "Morbid Opportunist", "oracle_text": "Whenever one or more other creatures die, draw a card. This ability triggers only once each turn.", "type_line": "Creature — Human Rogue", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Morbid Opportunist", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "one_or_more_other_creatures", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": "once_per_turn", "raw": "whenever one or more other creatures die, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Great Fierce Bee", "oracle_text": "Flying\nWhenever one or more other creatures die, scry 1. (Look at the top card of your library. You may put that card on the bottom.)", "type_line": "Creature — Insect", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Great Fierce Bee", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "one_or_more_other_creatures", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Scry", "kind": "scry", "count": 1}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more other creatures die, scry 1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Homicide Investigator", "oracle_text": "Whenever one or more nontoken creatures you control die, investigate. This ability triggers only once each turn. (Create a Clue token. It's an artifact with \"{2}, Sacrifice this token: Draw a card.\")", "type_line": "Creature — Human Detective", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Homicide Investigator", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "one_or_more_typed_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["clue"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": "once_per_turn", "raw": "whenever one or more nontoken creatures you control die, investigate"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func diesGroupAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(diesGroupRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func diesGroupGame(t *testing.T) *GameState {
	t.Helper()
	gs := newFixtureGame(t)
	gs.Turn, gs.Active = 3, 0
	for s := range gs.Seats {
		for i := 0; i < 5; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Swamp", Owner: s, Types: []string{"land"}})
		}
	}
	return gs
}

func TestDiesGroup_MorbidOpportunistOncePerGroupAndTurn(t *testing.T) {
	gs := diesGroupGame(t)
	addBattlefieldWithAST(gs, 0, "Morbid Opportunist", 1, 3, diesGroupAST(t, "Morbid Opportunist"), "creature", "human", "rogue")
	a := addCreature(gs, 1, "Bear A", 2, 2)
	b := addCreature(gs, 1, "Bear B", 2, 2)
	hand := len(gs.Seats[0].Hand)
	DestroyPermanents(gs, []*Permanent{a, b}, nil, true)
	settle(gs)
	if got := len(gs.Seats[0].Hand) - hand; got != 1 {
		t.Fatalf("two creatures died together: drew %d, want 1", got)
	}
	c := addCreature(gs, 1, "Bear C", 2, 2)
	DestroyPermanent(gs, c, nil)
	settle(gs)
	if got := len(gs.Seats[0].Hand) - hand; got != 1 {
		t.Fatalf("a second death the same turn: drew %d in total, want 1 (once each turn)", got)
	}
}

func TestDiesGroup_HomicideInvestigatorNontokenYours(t *testing.T) {
	gs := diesGroupGame(t)
	addBattlefieldWithAST(gs, 0, "Homicide Investigator", 2, 2, diesGroupAST(t, "Homicide Investigator"), "creature", "human", "detective")
	clues := func() int {
		n := 0
		for _, p := range gs.Seats[0].Battlefield {
			if p.IsToken() && cardHasType(p.Card, "clue") {
				n++
			}
		}
		return n
	}
	tok := addCreature(gs, 0, "Spirit", 1, 1)
	tok.Card.Types = append(tok.Card.Types, "token")
	DestroyPermanent(gs, tok, nil)
	settle(gs)
	if clues() != 0 {
		t.Fatal("a token dying investigated")
	}
	theirs := addCreature(gs, 1, "Opp Bear", 2, 2)
	DestroyPermanent(gs, theirs, nil)
	settle(gs)
	if clues() != 0 {
		t.Fatal("an opponent's creature dying investigated")
	}
	mine := addCreature(gs, 0, "Bear", 2, 2)
	DestroyPermanent(gs, mine, nil)
	settle(gs)
	if clues() != 1 {
		t.Fatalf("%d Clues after a nontoken creature you control died, want 1", clues())
	}
}

func TestDiesGroup_GreatFierceBeeOncePerGroup(t *testing.T) {
	gs := diesGroupGame(t)
	addBattlefieldWithAST(gs, 0, "Great Fierce Bee", 2, 2, diesGroupAST(t, "Great Fierce Bee"), "creature", "insect")
	a := addCreature(gs, 1, "Bear A", 2, 2)
	b := addCreature(gs, 1, "Bear B", 2, 2)
	c := addCreature(gs, 1, "Bear C", 2, 2)
	scries := func() int {
		n := 0
		for _, ev := range gs.EventLog {
			if ev.Kind == "scry" && ev.Source == "Great Fierce Bee" {
				n++
			}
		}
		return n
	}
	DestroyPermanents(gs, []*Permanent{a, b, c}, nil, true)
	settle(gs)
	if got := scries(); got != 1 {
		t.Fatalf("three creatures died together: Great Fierce Bee scried %d times, want 1", got)
	}
	d := addCreature(gs, 1, "Bear D", 2, 2)
	DestroyPermanent(gs, d, nil)
	settle(gs)
	if got := scries(); got != 2 {
		t.Fatalf("a later death: %d scries in total, want 2", got)
	}
}
