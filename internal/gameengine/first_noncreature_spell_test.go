package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Whenever an opponent casts their first noncreature spell each turn"
// (Esper Sentinel, The Frightful Four, The Queen of Dale): the cast
// observer counts the caster's noncreature spells this turn
// (observer_raw_dispatch.go). Before, the wording matched no cast filter
// and the trigger never fired without a per_card handler. 4 seats.

func firstNoncreatureGame(t *testing.T, card string, payerHat Hat) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(firstNoncreatureRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(card)
	if !ok {
		t.Fatalf("no row for %s", card)
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 4, 2
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		for j := 0; j < 5; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Library Card", Owner: i})
		}
	}
	if payerHat != nil {
		gs.Seats[2].Hat = payerHat
	}
	p := addBattlefield(gs, 0, card, 2, 2, "artifact", "creature")
	p.Card.AST = ast
	return gs, p
}

// The Frightful Four (not on the benchmark): a creature spell, then the
// first noncreature spell (triggers), then a second one (does not). Its
// "loses life equal to that spell's mana value" text is a separate gap, so
// this counts the trigger.
func TestFirstNoncreatureSpell_FrightfulFourTriggersOnce(t *testing.T) {
	gs, _ := firstNoncreatureGame(t, "The Frightful Four", nil)
	fired := func() int {
		n := 0
		for _, e := range gs.EventLog {
			if e.Kind == "trigger_fires" && e.Source == "The Frightful Four" {
				n++
			}
		}
		return n
	}
	want := []int{0, 1, 1}
	for i, typ := range []string{"creature", "sorcery", "instant"} {
		castBy(t, gs, 2, typ, 0)
		if got := fired(); got != want[i] {
			t.Fatalf("after spell %d (%s): triggered %d times, want %d", i+1, typ, got, want[i])
		}
	}
}

// Esper Sentinel: {X} = its power, asked of the caster; unpaid, its
// controller draws.
func TestFirstNoncreatureSpell_EsperSentinelAsksForPower(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs, _ := firstNoncreatureGame(t, "Esper Sentinel", h)
		hand := len(gs.Seats[0].Hand)
		castBy(t, gs, 2, "sorcery", 2)
		if len(h.offers) != 1 || h.offers[0].Amount != 2 || h.offers[0].Source != "Esper Sentinel" {
			t.Fatalf("pay=%v: offers %+v, want one {2}", pay, h.offers)
		}
		if drew := len(gs.Seats[0].Hand) - hand; drew != map[bool]int{true: 0, false: 1}[pay] {
			t.Errorf("pay=%v: Sentinel's controller drew %d", pay, drew)
		}
	}
}

const firstNoncreatureRows = `
{"name": "Esper Sentinel", "oracle_text": "Whenever an opponent casts their first noncreature spell each turn, draw a card unless that player pays {X}, where X is this creature's power.", "type_line": "Artifact Creature — Human Soldier", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Esper Sentinel", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["each turn, draw a card unless that player pays {x}, where x is this creature's power"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts their first noncreature spell each turn, draw a card unless that player pays {x}, where x is this creature's power"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "The Frightful Four", "oracle_text": "Menace\nWhenever an opponent casts their first noncreature spell each turn, that player loses life equal to that spell's mana value.", "type_line": "Legendary Creature — Villain", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "The Frightful Four", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["each turn, that player loses life equal to that spell's mana value"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts their first noncreature spell each turn, that player loses life equal to that spell's mana value"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
