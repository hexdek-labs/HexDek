package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Printed "whenever <X> becomes the target of a spell or ability ..."
// triggers go on the stack (targeted_ast_triggers.go). Before, the
// "targeted" event reached per_card handlers only, so Frost Titan's "pay
// {2}" was never asked in play. 4 seats; verbatim live rows.

func targetedTriggerGame(t *testing.T, defender string, defenderTypes []string, casterHat Hat) (*GameState, *Permanent, *Card) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(targetedTriggerRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 3, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	if casterHat != nil {
		gs.Seats[3].Hat = casterHat
	}
	d := addBattlefield(gs, 1, defender, 3, 3, defenderTypes...)
	if ast, ok := c.Get(defender); ok {
		d.Card.AST = ast
	}
	sleepAST, _ := c.Get("Sleep of the Dead")
	sleep := &Card{Name: "Sleep of the Dead", Owner: 3, AST: sleepAST, Types: []string{"sorcery"}, CMC: 1, Colors: []string{"U"}, ManaCostString: "{U}"}
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, sleep)
	return gs, d, sleep
}

func castSleep(t *testing.T, gs *GameState, sleep *Card, extra int) {
	t.Helper()
	AddMana(gs, gs.Seats[3], "U", 1+extra, "probe")
	if err := CastSpell(gs, 3, sleep, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
}

func TestTargetedTrigger_FrostTitan(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs, ft, sleep := targetedTriggerGame(t, "Frost Titan", []string{"creature"}, h)
		castSleep(t, gs, sleep, 2)
		if len(h.offers) != 1 || h.offers[0].Amount != 2 || h.offers[0].Source != "Frost Titan" {
			t.Fatalf("pay=%v: offers %+v, want one {2} from Frost Titan", pay, h.offers)
		}
		if ft.Tapped != pay {
			t.Errorf("pay=%v: Frost Titan tapped = %v (the spell should resolve only when paid)", pay, ft.Tapped)
		}
	}
}

// Diffusion Sliver (not on the benchmark): any Sliver creature you control.
func TestTargetedTrigger_DiffusionSliver(t *testing.T) {
	h := &unlessHat{pay: false}
	gs, _, sleep := targetedTriggerGame(t, "Diffusion Sliver", []string{"creature", "sliver"}, h)
	castSleep(t, gs, sleep, 2)
	if len(h.offers) != 1 || h.offers[0].Amount != 2 {
		t.Fatalf("offers %+v, want one {2}", h.offers)
	}
	for _, p := range gs.Seats[1].Battlefield {
		if p.Tapped {
			t.Errorf("%s was tapped by a countered spell", p.Card.DisplayName())
		}
	}
}

// Unsettled Mariner: "you or a permanent you control" — another permanent
// of its controller is targeted.
func TestTargetedTrigger_UnsettledMarinerGuardsItsController(t *testing.T) {
	h := &unlessHat{pay: false}
	gs, _, sleep := targetedTriggerGame(t, "Unsettled Mariner", []string{"creature"}, h)
	// Only the bear is a legal harmful target the policy prefers? Make the
	// Mariner untargetable-looking by tapping nothing: the caster picks one
	// of seat 1's creatures either way, and both are guarded.
	addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature")
	castSleep(t, gs, sleep, 2)
	if len(h.offers) != 1 || h.offers[0].Amount != 1 || h.offers[0].Source != "Unsettled Mariner" {
		t.Fatalf("offers %+v, want one {1} from Unsettled Mariner", h.offers)
	}
}

// Tar Pit Warrior (not on the benchmark): "When this creature becomes the
// target of a spell or ability, sacrifice it."
func TestTargetedTrigger_TarPitWarriorSacrificed(t *testing.T) {
	gs, tp, sleep := targetedTriggerGame(t, "Tar Pit Warrior", []string{"creature"}, nil)
	castSleep(t, gs, sleep, 0)
	for _, p := range gs.Seats[1].Battlefield {
		if p == tp {
			t.Fatalf("Tar Pit Warrior is still on the battlefield")
		}
	}
}

// The caster's own spell targeting its own Frost Titan asks nothing
// ("an opponent controls").
func TestTargetedTrigger_OwnSpellDoesNotTrigger(t *testing.T) {
	h := &unlessHat{pay: true}
	gs, ft, sleep := targetedTriggerGame(t, "Frost Titan", []string{"creature"}, h)
	gs.Seats[1].Battlefield = nil
	ft.Controller = 3
	gs.Seats[3].Battlefield = append(gs.Seats[3].Battlefield, ft)
	castSleep(t, gs, sleep, 2)
	if len(h.offers) != 0 {
		t.Errorf("own spell offered %+v", h.offers)
	}
}

const targetedTriggerRows = `
{"name": "Frost Titan", "oracle_text": "Whenever this creature becomes the target of a spell or ability an opponent controls, counter that spell or ability unless its controller pays {2}.\nWhenever this creature enters or attacks, tap target permanent. It doesn't untap during its controller's next untap step.", "type_line": "Creature — Giant", "mana_cost": "{4}{U}{U}", "cmc": 6.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Frost Titan", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ally_targeted_by_opp", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "counter_that_spell_unless_pay", "args": [2], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature becomes the target of a spell or ability an opponent controls, counter that spell or ability unless its controller pays {2}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature enters or attacks, tap target permanent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_stun", "args": [], "layer": null}, "raw": "it doesn't untap during its controller's next untap step"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Amulet of Safekeeping", "oracle_text": "Whenever you become the target of a spell or ability an opponent controls, counter that spell or ability unless its controller pays {1}.\nCreature tokens get -1/-0.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Amulet of Safekeeping", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "becomes_target", "actor": {"__ast_type__": "Filter", "base": "you", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "counter_that_spell_unless_pay", "args": [1], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you become the target of a spell or ability an opponent controls, counter that spell or ability unless its controller pays {1}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "token_anthem", "args": [-1, 0], "layer": null}, "raw": "creature tokens get -1/-0"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tar Pit Warrior", "oracle_text": "When this creature becomes the target of a spell or ability, sacrifice it.", "type_line": "Creature — Cyclops Warrior", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Tar Pit Warrior", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "becomes_target", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature becomes the target of a spell or ability, sacrifice it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sleep of the Dead", "oracle_text": "Tap target creature. It doesn't untap during its controller's next untap step.\nEscape—{2}{U}, Exile three other cards from your graveyard. (You may cast this card from your graveyard for its escape cost.)", "type_line": "Sorcery", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Sleep of the Dead", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "tap target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_stun", "args": [], "layer": null}, "raw": "it doesn't untap during its controller's next untap step"}, {"__ast_type__": "Keyword", "name": "escape", "args": ["{2}{u}"], "raw": "escape-{2}{u}, exile three other cards from your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Diffusion Sliver", "oracle_text": "Whenever a Sliver creature you control becomes the target of a spell or ability an opponent controls, counter that spell or ability unless its controller pays {2}.", "type_line": "Creature — Sliver", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Diffusion Sliver", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ally_targeted_by_opp", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "counter_that_spell_unless_pay", "args": [2], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a sliver creature you control becomes the target of a spell or ability an opponent controls, counter that spell or ability unless its controller pays {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Unsettled Mariner", "oracle_text": "Changeling (This card is every creature type.)\nWhenever you or a permanent you control becomes the target of a spell or ability an opponent controls, counter that spell or ability unless its controller pays {1}.", "type_line": "Creature — Shapeshifter", "mana_cost": "{W}{U}", "cmc": 2.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Unsettled Mariner", "abilities": [{"__ast_type__": "Keyword", "name": "changeling", "args": [], "raw": "changeling"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ally_targeted_by_opp", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "counter_that_spell_unless_pay", "args": [1], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you or a permanent you control becomes the target of a spell or ability an opponent controls, counter that spell or ability unless its controller pays {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
