package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Whenever a player casts a spell, if it's not their turn, ..."
// (Glademuse, Scytheclaw Raptor). The condition was never evaluated, so
// the active player's own spells triggered too. Rows are the verbatim
// prod ast_dataset.jsonl entries.
const theirTurnRows = `
{"name": "Glademuse", "oracle_text": "Whenever a player casts a spell, if it's not their turn, that player draws a card.", "type_line": "Creature — Beast", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Glademuse", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "any_player_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["it's not their turn"]}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "that_player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player casts a spell, if it's not their turn, that player draws a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Scytheclaw Raptor", "oracle_text": "Whenever a player casts a spell, if it's not their turn, this creature deals 4 damage to them.", "type_line": "Creature — Dinosaur", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Scytheclaw Raptor", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "any_player_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["it's not their turn"]}, "body": {"__ast_type__": "Damage", "kind": "damage", "amount": 4, "target": {"__ast_type__": "Filter", "base": "them", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player casts a spell, if it's not their turn, this creature deals 4 damage to them"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func theirTurnGame(t *testing.T, name string) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(theirTurnRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 1
	gs.Phase, gs.Step = "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Life = 40
		for j := 0; j < 10; j++ {
			addLibrary(gs, i, "Island")
		}
	}
	src := addBattlefield(gs, 3, name, 5, 5, "creature")
	src.Card.AST = ast
	return gs
}

func theirTurnHands(gs *GameState) []int {
	out := make([]int, len(gs.Seats))
	for i, s := range gs.Seats {
		out[i] = len(s.Hand)
	}
	return out
}

func TestTheirTurn4P_GlademuseIgnoresTheActivePlayersSpell(t *testing.T) {
	gs := theirTurnGame(t, "Glademuse")
	before := theirTurnHands(gs)
	FireCastTriggers(gs, 1, &Card{Name: "Shock", Owner: 1, Types: []string{"instant"}, CMC: 1})
	DrainStack(gs)
	for i, s := range gs.Seats {
		if d := len(s.Hand) - before[i]; d != 0 {
			t.Fatalf("seat %d drew %d off the active player's own spell", i, d)
		}
	}
}

func TestTheirTurn4P_GlademuseDrawsForAnOffTurnCaster(t *testing.T) {
	gs := theirTurnGame(t, "Glademuse")
	before := theirTurnHands(gs)
	FireCastTriggers(gs, 2, &Card{Name: "Shock", Owner: 2, Types: []string{"instant"}, CMC: 1})
	DrainStack(gs)
	for i, s := range gs.Seats {
		want := 0
		if i == 2 {
			want = 1
		}
		if d := len(s.Hand) - before[i]; d != want {
			t.Fatalf("seat %d drew %d, want %d", i, d, want)
		}
	}
}

func TestTheirTurn4P_ScytheclawRaptorIgnoresTheActivePlayersSpell(t *testing.T) {
	gs := theirTurnGame(t, "Scytheclaw Raptor")
	raptor := gs.Seats[3].Battlefield[len(gs.Seats[3].Battlefield)-1]
	FireCastTriggers(gs, 1, &Card{Name: "Shock", Owner: 1, Types: []string{"instant"}, CMC: 1})
	DrainStack(gs)
	if raptor.MarkedDamage != 0 {
		t.Fatalf("Scytheclaw Raptor's trigger resolved (%d damage marked on it)", raptor.MarkedDamage)
	}
	for i, s := range gs.Seats {
		if s.Life != 40 {
			t.Fatalf("seat %d at %d life after the active player's own spell", i, s.Life)
		}
	}
}
