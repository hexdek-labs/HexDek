package gameengine

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Prod hang 2026-12-27 (build 25b5ffd7, 59 minutes, GOMAXPROCS=1 so the
// HTTP server starved). Ondu Spiritdancer: "Whenever an enchantment you
// control enters, you may create a token that's a copy of it. Do this only
// once each turn." The once-each-turn sentence was not bound to the
// trigger, so every token copy of Glorious Anthem copied itself again;
// each step re-ran the layer-6 dependency sort per permanent over a
// growing pile of anthems. 4 seats; rows are verbatim prod
// ast_dataset.jsonl.

func ondoLoopGame(t *testing.T) (*GameState, *Card) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(ondoLoopRows)))
	if err != nil {
		t.Fatal(err)
	}
	ondu, _ := c.Get("Ondu Spiritdancer")
	anthem, _ := c.Get("Glorious Anthem")
	if ondu == nil || anthem == nil {
		t.Fatal("missing rows")
	}
	gs := NewGameState(4, rand.New(rand.NewSource(1)), nil)
	gs.Turn, gs.Active = 6, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := 1; i < 4; i++ {
		addBattlefield(gs, i, "Grizzly Bears", 2, 2, "creature")
	}
	addBattlefieldWithAST(gs, 0, "Ondu Spiritdancer", 3, 3, ondu, "creature", "elf", "druid")
	card := &Card{Name: "Glorious Anthem", AST: anthem, Owner: 0, Types: []string{"enchantment"}, CMC: 3}
	gs.Seats[0].Hand = []*Card{card}
	AddMana(gs, gs.Seats[0], "any", 5, "test")
	return gs, card
}

func runawayCountNamed(gs *GameState, seat int, name string) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Card != nil && p.Card.DisplayName() == name {
			n++
		}
	}
	return n
}

func runBounded(t *testing.T, d time.Duration, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("still running after %v: runaway loop", d)
	}
}

func TestRunawayCopy_OnduSpiritdancerCopiesOnceEachTurn(t *testing.T) {
	gs, card := ondoLoopGame(t)
	runBounded(t, 10*time.Second, func() {
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Errorf("cast: %v", err)
		}
		DrainStack(gs)
	})
	if got := runawayCountNamed(gs, 0, "Glorious Anthem"); got != 2 {
		t.Errorf("%d Glorious Anthems, want 2 (the card and one token copy: once each turn)", got)
	}
}

func TestRunawayCopy_UnlimitedCopyLoopIsCapped(t *testing.T) {
	gs, card := ondoLoopGame(t)
	// Strip the once-each-turn limit to make the loop unbounded: the
	// engine's copy-loop cap must end the game quickly.
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card != nil && p.Card.AST != nil {
			for _, ab := range p.Card.AST.Abilities {
				if tr, ok := ab.(*gameast.Triggered); ok {
					tr.TimingRestriction = ""
				}
			}
		}
	}
	runBounded(t, 20*time.Second, func() {
		_ = CastSpell(gs, 0, card, nil)
		DrainStack(gs)
	})
	if gs.Flags["ended"] != 1 {
		t.Errorf("an unbounded token-copy loop did not end the game")
	}
	if got := runawayCountNamed(gs, 0, "Glorious Anthem"); got > 202 {
		t.Errorf("%d Glorious Anthems: the copy loop ran past its cap", got)
	}
}

const ondoLoopRows = `
{"name": "Ondu Spiritdancer", "oracle_text": "Whenever an enchantment you control enters, you may create a token that's a copy of it. Do this only once each turn.", "type_line": "Creature — Kor Cleric", "mana_cost": "{4}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Ondu Spiritdancer", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enchantment_you_control_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "CopyPermanent", "kind": "copy_permanent", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "as_token": true}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an enchantment you control enters, you may create a token that's a copy of it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "once_per_turn", "args": [], "layer": null}, "raw": "do this only once each turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Glorious Anthem", "oracle_text": "Creatures you control get +1/+1.", "type_line": "Enchantment", "mana_cost": "{1}{W}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Glorious Anthem", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
