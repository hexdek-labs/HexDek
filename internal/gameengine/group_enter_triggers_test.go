package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Whenever one or more <things> you control enter" fires once for
// permanents entering together and counts them for "that much" (#1399:
// Ingenious Artillerist dealt no damage). Rows are verbatim prod
// ast_dataset.jsonl entries (2026-10-16 export).
const groupEnterRows = `
{"name": "Woodland Champion", "oracle_text": "Whenever one or more tokens you control enter, put that many +1/+1 counters on this creature.", "type_line": "Creature — Elf Scout", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Woodland Champion", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "one_or_more_typed_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "counters_var_on_this", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more tokens you control enter, put that many +1/+1 counters on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ingenious Artillerist", "oracle_text": "Whenever one or more artifacts you control enter, this creature deals that much damage to each opponent.", "type_line": "Creature — Human Artificer", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Ingenious Artillerist", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "one_or_more_typed_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": "var", "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more artifacts you control enter, this creature deals that much damage to each opponent"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func groupEnterAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(groupEnterRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func groupEnterSettle(gs *GameState) {
	PriorityRound(gs)
	DrainStack(gs)
}

// Three Treasures made by one effect: Artillerist deals 3 to each
// opponent, as one trigger. A later single Treasure deals 1 more.
func TestGroupEnter_ArtilleristDealsThatMuch(t *testing.T) {
	gs := newFixtureGame(t)
	gs.Turn, gs.Active = 3, 0
	addBattlefieldWithAST(gs, 0, "Ingenious Artillerist", 3, 1, groupEnterAST(t, "Ingenious Artillerist"), "creature", "human", "artificer")
	life := gs.Seats[1].Life
	func() {
		defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
		for i := 0; i < 3; i++ {
			CreateTreasureToken(gs, 0)
		}
	}()
	groupEnterSettle(gs)
	if got := life - gs.Seats[1].Life; got != 3 {
		t.Fatalf("three artifacts entered together: opponent lost %d, want 3", got)
	}
	CreateTreasureToken(gs, 0)
	groupEnterSettle(gs)
	if got := life - gs.Seats[1].Life; got != 4 {
		t.Fatalf("one more artifact entered: opponent lost %d in total, want 4", got)
	}
}

// Woodland Champion: three tokens entering together are one trigger that
// puts "that many" (3) +1/+1 counters on it.
func TestGroupEnter_ThatManyCounters(t *testing.T) {
	gs := newFixtureGame(t)
	gs.Turn, gs.Active = 3, 0
	wc := addBattlefieldWithAST(gs, 0, "Woodland Champion", 2, 2, groupEnterAST(t, "Woodland Champion"), "creature", "elf", "scout")
	func() {
		defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
		for i := 0; i < 3; i++ {
			CreateTreasureToken(gs, 0)
		}
	}()
	groupEnterSettle(gs)
	if got := wc.Counters["+1/+1"]; got != 3 {
		t.Fatalf("three tokens entered together: %d counters, want 3", got)
	}
}
