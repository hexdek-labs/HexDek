package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1574 made "at the beginning of each player's <step>" triggers fire, but
// in a 4-player game "that player" still resolved to the controller's
// first opponent instead of the player whose step it is: Copper Tablet
// hit seat 1 in every upkeep, Woebringer Demon made every opponent
// sacrifice in every upkeep, Kami of the Crescent Moon always drew for
// seat 1, Gibbering Descent drained its controller, and The Abyss
// destroyed seat 1's creature in everyone's upkeep. #1574's own tests
// used two players, where the first opponent IS the active player.
// Rows are the verbatim prod ast_dataset.jsonl entries.
const thatPlayerActiveRows = `
{"name": "Copper Tablet", "oracle_text": "At the beginning of each player's upkeep, this artifact deals 1 damage to that player.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Copper Tablet", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "that_player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's upkeep, this artifact deals 1 damage to that player"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Woebringer Demon", "oracle_text": "Flying\nAt the beginning of each player's upkeep, that player sacrifices a creature of their choice. If the player can't, sacrifice this creature.", "type_line": "Creature — Demon", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Woebringer Demon", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "that_player_choice"}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's upkeep, that player sacrifices a creature of their choice"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["the_player", "deny"], "layer": null}, "sacrifice this creature"], "layer": null}, "raw": "if the player can't, sacrifice this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kami of the Crescent Moon", "oracle_text": "At the beginning of each player's draw step, that player draws an additional card.", "type_line": "Legendary Creature — Spirit", "mana_cost": "{U}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Kami of the Crescent Moon", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "that_player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's draw step, that player draws an additional card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "The Abyss", "oracle_text": "At the beginning of each player's upkeep, destroy target nonartifact creature that player controls of their choice. It can't be regenerated.", "type_line": "World Enchantment", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "The Abyss", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "trigger_fragment_upkeep", "args": [], "layer": null}, {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-artifact"]}}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's upkeep, destroy target nonartifact creature that player controls of their choice"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_regen_tail_it", "args": [], "layer": null}, "raw": "it can't be regenerated"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gibbering Descent", "oracle_text": "At the beginning of each player's upkeep, that player loses 1 life and discards a card.\nHellbent — Skip your upkeep step if you have no cards in hand.\nMadness {2}{B}{B} (If you discard this card, discard it into exile. When you do, cast it for its madness cost or put it into your graveyard.)", "type_line": "Enchantment", "mana_cost": "{4}{B}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Gibbering Descent", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "trigger_fragment_upkeep", "args": [], "layer": null}, {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["that"]}}, {"__ast_type__": "Discard", "kind": "discard", "count": 1, "target": {"__ast_type__": "Filter", "base": "that_player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "discarder"}]}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's upkeep, that player loses 1 life and discards a card"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "hellbent", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["hellbent", "condition_only", "skip your upkeep step if you have no cards in hand"], "layer": null}, "raw": "hellbent - skip your upkeep step if you have no cards in hand"}, {"__ast_type__": "Keyword", "name": "madness", "args": ["{2}{b}{b}"], "raw": "madness {2}{b}{b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func thatPlayerActiveGame(t *testing.T, name string, active int, types ...string) (*GameState, []*Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(thatPlayerActiveRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, active
	var bears []*Permanent
	for i, s := range gs.Seats {
		s.Life = 40
		bears = append(bears, addBattlefield(gs, i, "Grizzly Bears", 2, 2, "creature"))
		addLibrary(gs, i, "L1", "L2", "L3")
		addHand(gs, i, "H1", "H2")
	}
	p := addBattlefield(gs, 0, name, 4, 4, types...)
	p.Card.AST = ast
	return gs, bears
}

func thatPlayerOnBF(gs *GameState, p *Permanent) bool {
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

func TestEachPlayersUpkeep4P_CopperTabletHitsOnlyTheActivePlayer(t *testing.T) {
	for active := 0; active < 4; active++ {
		gs, _ := thatPlayerActiveGame(t, "Copper Tablet", active, "artifact")
		gs.Phase, gs.Step = "beginning", "upkeep"
		FirePhaseTriggers(gs, "beginning", "upkeep")
		DrainStack(gs)
		for i, s := range gs.Seats {
			want := 40
			if i == active {
				want = 39
			}
			if s.Life != want {
				t.Fatalf("seat %d's upkeep: seat %d is at %d life, want %d", active, i, s.Life, want)
			}
		}
	}
}

func TestEachPlayersUpkeep4P_WoebringerDemonOnlyTheActivePlayerSacrifices(t *testing.T) {
	for active := 1; active < 4; active++ {
		gs, bears := thatPlayerActiveGame(t, "Woebringer Demon", active, "creature")
		gs.Phase, gs.Step = "beginning", "upkeep"
		FirePhaseTriggers(gs, "beginning", "upkeep")
		DrainStack(gs)
		for i, b := range bears {
			if gone := !thatPlayerOnBF(gs, b); gone != (i == active) {
				t.Fatalf("seat %d's upkeep: seat %d's creature sacrificed=%v", active, i, gone)
			}
		}
	}
}

func TestEachPlayersDrawStep4P_KamiDrawsOnlyForTheActivePlayer(t *testing.T) {
	gs, _ := thatPlayerActiveGame(t, "Kami of the Crescent Moon", 3, "creature")
	gs.Phase, gs.Step = "beginning", "draw"
	FirePhaseTriggers(gs, "beginning", "draw")
	DrainStack(gs)
	for i, s := range gs.Seats {
		want := 2
		if i == 3 {
			want = 3
		}
		if len(s.Hand) != want {
			t.Fatalf("seat %d has %d cards, want %d", i, len(s.Hand), want)
		}
	}
}

func TestEachPlayersUpkeep4P_GibberingDescentDrainsTheActivePlayer(t *testing.T) {
	gs, _ := thatPlayerActiveGame(t, "Gibbering Descent", 2, "enchantment")
	gs.Phase, gs.Step = "beginning", "upkeep"
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if gs.Seats[2].Life != 39 || len(gs.Seats[2].Hand) != 1 {
		t.Fatalf("active seat 2: life %d hand %d, want 39 and 1", gs.Seats[2].Life, len(gs.Seats[2].Hand))
	}
	if gs.Seats[0].Life != 40 {
		t.Fatalf("Gibbering Descent's controller lost life in seat 2's upkeep")
	}
}

func TestEachPlayersUpkeep4P_TheAbyssDestroysTheActivePlayersCreature(t *testing.T) {
	for active := 1; active < 4; active++ {
		gs, bears := thatPlayerActiveGame(t, "The Abyss", active, "enchantment")
		gs.Phase, gs.Step = "beginning", "upkeep"
		FirePhaseTriggers(gs, "beginning", "upkeep")
		DrainStack(gs)
		for i, b := range bears {
			if gone := !thatPlayerOnBF(gs, b); gone != (i == active) {
				t.Fatalf("seat %d's upkeep: seat %d's creature destroyed=%v", active, i, gone)
			}
		}
	}
}
