package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "At the beginning of each opponent's / each other player's / enchanted
// player's <step>" triggers export with the owner word as Trigger.Phase
// and matched no step, so they never fired. Rows are verbatim prod
// ast_dataset.jsonl entries.
const playerOwnedStepRows = `
{"name": "Well of Ideas", "oracle_text": "When this enchantment enters, draw two cards.\nAt the beginning of each other player's draw step, that player draws an additional card.\nAt the beginning of your draw step, draw two additional cards.", "type_line": "Enchantment", "mana_cost": "{5}{U}", "cmc": 6.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Well of Ideas", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment enters, draw two cards"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "other_player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "that_player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each other player's draw step, that player draws an additional card"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "draw_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["draw two additional cards"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your draw step, draw two additional cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Curse of the Bloody Tome", "oracle_text": "Enchant player\nAt the beginning of enchanted player's upkeep, that player mills two cards.", "type_line": "Enchantment — Aura Curse", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Curse of the Bloody Tome", "abilities": [{"__ast_type__": "Keyword", "name": "enchant player", "args": [], "raw": "enchant player"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "enchanted_player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "trigger_fragment_upkeep", "args": [], "layer": null}, {"__ast_type__": "Mill", "kind": "mill", "count": 2, "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of enchanted player's upkeep, that player mills two cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sheoldred, Whispering One", "oracle_text": "Swampwalk (This creature can't be blocked as long as defending player controls a Swamp.)\nAt the beginning of your upkeep, return target creature card from your graveyard to the battlefield.\nAt the beginning of each opponent's upkeep, that player sacrifices a creature of their choice.", "type_line": "Legendary Creature — Phyrexian Praetor", "mana_cost": "{5}{B}{B}", "cmc": 7.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Sheoldred, Whispering One", "abilities": [{"__ast_type__": "Keyword", "name": "swampwalk", "args": [], "raw": "swampwalk"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, return target creature card from your graveyard to the battlefield"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "opponent", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "that_player_choice"}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each opponent's upkeep, that player sacrifices a creature of their choice"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func playerOwnedStepGame(t *testing.T, name string, active int) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(playerOwnedStepRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(11)), nil)
	gs.Turn, gs.Active = 6, active
	for s := 0; s < 4; s++ {
		fillLibrary(gs, s, 10)
	}
	p := addCreature(gs, 0, name, 4, 4)
	p.Card.AST = ast
	return gs, p
}

func TestPlayerOwnedStep_SheoldredOpponentUpkeepSacrifice(t *testing.T) {
	gs, _ := playerOwnedStepGame(t, "Sheoldred, Whispering One", 2)
	for s := 1; s < 4; s++ {
		addCreature(gs, s, "Bear", 2, 2)
	}
	gs.Phase, gs.Step = "beginning", "upkeep"
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	for s, want := range []int{1, 1, 0, 1} {
		if got := len(gs.Seats[s].Battlefield); got != want {
			t.Fatalf("seat %d has %d permanents after seat 2's upkeep, want %d (only the active opponent sacrifices)", s, got, want)
		}
	}
}

func TestPlayerOwnedStep_SheoldredNotOnControllersUpkeep(t *testing.T) {
	gs, _ := playerOwnedStepGame(t, "Sheoldred, Whispering One", 0)
	for s := 1; s < 4; s++ {
		addCreature(gs, s, "Bear", 2, 2)
	}
	gs.Phase, gs.Step = "beginning", "upkeep"
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	for s := 1; s < 4; s++ {
		if got := len(gs.Seats[s].Battlefield); got != 1 {
			t.Fatalf("seat %d sacrificed on its controller's upkeep", s)
		}
	}
}

func TestPlayerOwnedStep_CurseOfTheBloodyTomeEnchantedPlayer(t *testing.T) {
	for _, active := range []int{3, 1} {
		gs, curse := playerOwnedStepGame(t, "Curse of the Bloody Tome", active)
		curse.Card.Types = []string{"enchantment", "aura", "curse"}
		attachAuraToPlayer(gs, curse, 3)
		gs.Phase, gs.Step = "beginning", "upkeep"
		FirePhaseTriggers(gs, "beginning", "upkeep")
		DrainStack(gs)
		for s := 0; s < 4; s++ {
			want := 0
			if active == 3 && s == 3 {
				want = 2
			}
			if got := len(gs.Seats[s].Graveyard); got != want {
				t.Fatalf("active %d: seat %d graveyard %d, want %d (curse on seat 3)", active, s, got, want)
			}
		}
	}
}

func TestPlayerOwnedStep_WellOfIdeasEachOtherPlayersDraw(t *testing.T) {
	for _, active := range []int{1, 0} {
		gs, _ := playerOwnedStepGame(t, "Well of Ideas", active)
		gs.Phase, gs.Step = "beginning", "draw"
		FirePhaseTriggers(gs, "beginning", "draw")
		DrainStack(gs)
		for s := 1; s < 4; s++ {
			want := 0
			if s == active {
				want = 1
			}
			if got := len(gs.Seats[s].Hand); got != want {
				t.Fatalf("active %d: seat %d hand %d, want %d", active, s, got, want)
			}
		}
	}
}
