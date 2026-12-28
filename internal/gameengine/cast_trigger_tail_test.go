package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Whenever you cast <object>, <effect>" whose effect the exporter left
// as a cast_trigger_tail (astload cast_trigger_tail.go): the trigger
// fired and did nothing. Verbatim 2026-10-16 prod rows; 4 seats, the
// observer on seat 1. The object phrase still gates the trigger (read
// from the raw wording): an opponent's spell is not "you cast".
const castTailRows = `{"name": "Moderation", "oracle_text": "You can't cast more than one spell each turn.\nWhenever you cast a spell, draw a card.", "type_line": "Enchantment", "mana_cost": "{1}{W}{U}", "cmc": 3.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Moderation", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "cast_limit_one_per_turn", "args": ["you"], "layer": null}, "raw": "you can't cast more than one spell each turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["a spell, draw a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a spell, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func castTailSetup(t *testing.T, name, typ string) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(castTailRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(11)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Life = 40
		for j := 0; j < 5; j++ {
			s.Library = append(s.Library, &Card{Name: "Library Card", Owner: i, Types: []string{"land"}})
		}
	}
	p := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 1, Types: []string{typ}}, Controller: 1, Owner: 1,
		Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, p)
	return gs, p
}

func castTailCast(t *testing.T, gs *GameState, seat int, types ...string) {
	t.Helper()
	gs.Active = seat
	card := addHandCardWithEffect(gs, seat, "Test Spell", 1, &gameast.GainLife{Amount: *gameast.NumInt(1), Target: gameast.Filter{Base: "self", Quantifier: "one"}}, append(types, "cost:1")...)
	gs.Seats[seat].ManaPool = 5
	if err := CastSpell(gs, seat, card, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
}

func TestCastTriggerTail_ModerationDraws(t *testing.T) {
	gs, _ := castTailSetup(t, "Moderation", "enchantment")
	hand := len(gs.Seats[1].Hand)
	castTailCast(t, gs, 1, "sorcery")
	if got := len(gs.Seats[1].Hand); got != hand+1 {
		t.Errorf("Moderation's controller has %d cards in hand after casting a spell, want %d (draw a card)", got, hand+1)
	}
	// An opponent's spell is not "you cast".
	hand = len(gs.Seats[1].Hand)
	castTailCast(t, gs, 2, "sorcery")
	if got := len(gs.Seats[1].Hand); got != hand {
		t.Errorf("an opponent's spell drew Moderation's controller a card")
	}
}
