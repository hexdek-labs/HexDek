package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1570 woke up "whenever a creature an opponent controls dies" triggers.
// In a 4-player game their references to the dead creature went wrong:
// Massacre Wurm's "that player" and Archfiend of the Dross's "its
// controller" hit the controller or its first opponent instead of the
// dead creature's controller, Gimli's "that creature's controller" dealt
// the damage to Gimli, and Patron of the Vein's "exile it" exiled Patron
// itself. Rows are the verbatim prod ast_dataset.jsonl entries.
const oppDiesRefRows = `
{"name": "Patron of the Vein", "oracle_text": "Flying\nWhen this creature enters, destroy target creature an opponent controls.\nWhenever a creature an opponent controls dies, exile it and put a +1/+1 counter on each Vampire you control.", "type_line": "Creature — Vampire Shaman", "mana_cost": "{4}{B}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Patron of the Vein", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": true, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, destroy target creature an opponent controls"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_creature_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "vampire", "quantifier": "each", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature an opponent controls dies, exile it and put a +1/+1 counter on each vampire you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Archfiend of the Dross", "oracle_text": "Flying\nThis creature enters with four oil counters on it.\nAt the beginning of your upkeep, remove an oil counter from this creature. Then if it has no oil counters on it, you lose the game.\nWhenever a creature an opponent controls dies, its controller loses 2 life.", "type_line": "Creature — Phyrexian Demon", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Archfiend of the Dross", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": [4, "oil"], "layer": null}, "raw": "this creature enters with four oil counters on it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "remove", "count": 1, "counter_kind": "oil", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["it has no oil counters on it"]}, "body": {"__ast_type__": "LoseGame", "kind": "lose_game", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, remove an oil counter from this creature. then if it has no oil counters on it, you lose the game"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_creature_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "its_controller", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature an opponent controls dies, its controller loses 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Massacre Wurm", "oracle_text": "When this creature enters, creatures your opponents control get -2/-2 until end of turn.\nWhenever a creature an opponent controls dies, that player loses 2 life.", "type_line": "Creature — Phyrexian Wurm", "mana_cost": "{3}{B}{B}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Massacre Wurm", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": -2, "toughness": -2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": false, "opponent_controls": true, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, creatures your opponents control get -2/-2 until end of turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_creature_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["that"]}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature an opponent controls dies, that player loses 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gimli, Counter of Kills", "oracle_text": "Trample\nWhenever a creature an opponent controls dies, Gimli deals 1 damage to that creature's controller.", "type_line": "Legendary Creature — Dwarf Warrior", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Gimli, Counter of Kills", "abilities": [{"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_creature_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature an opponent controls dies, ~ deals 1 damage to that creature's controller"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func oppDiesRefGame(t *testing.T, name string) (*GameState, *Permanent, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(oppDiesRefRows)))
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
	for _, s := range gs.Seats {
		s.Life = 40
	}
	src := addBattlefield(gs, 0, name, 6, 6, "creature", "vampire")
	src.Card.AST = ast
	victim := addBattlefield(gs, 2, "Grizzly Bears", 2, 2, "creature")
	return gs, src, victim
}

func TestOppCreatureDies4P_MassacreWurmDrainsTheDeadCreaturesController(t *testing.T) {
	gs, _, victim := oppDiesRefGame(t, "Massacre Wurm")
	DestroyPermanent(gs, victim, nil)
	DrainStack(gs)
	for i, s := range gs.Seats {
		want := 40
		if i == 2 {
			want = 38
		}
		if s.Life != want {
			t.Fatalf("seat %d at %d life, want %d (seat 2's creature died)", i, s.Life, want)
		}
	}
}

func TestOppCreatureDies4P_ArchfiendDrainsItsController(t *testing.T) {
	gs, _, victim := oppDiesRefGame(t, "Archfiend of the Dross")
	DestroyPermanent(gs, victim, nil)
	DrainStack(gs)
	for i, s := range gs.Seats {
		want := 40
		if i == 2 {
			want = 38
		}
		if s.Life != want {
			t.Fatalf("seat %d at %d life, want %d (seat 2's creature died)", i, s.Life, want)
		}
	}
}

func TestOppCreatureDies4P_GimliDamagesTheDeadCreaturesController(t *testing.T) {
	gs, gimli, victim := oppDiesRefGame(t, "Gimli, Counter of Kills")
	DestroyPermanent(gs, victim, nil)
	DrainStack(gs)
	if gimli.MarkedDamage != 0 {
		t.Fatalf("Gimli dealt %d damage to itself", gimli.MarkedDamage)
	}
	if gs.Seats[2].Life != 39 {
		t.Fatalf("seat 2 at %d life, want 39", gs.Seats[2].Life)
	}
}

func TestOppCreatureDies4P_PatronExilesTheDeadCreatureNotItself(t *testing.T) {
	gs, patron, victim := oppDiesRefGame(t, "Patron of the Vein")
	DestroyPermanent(gs, victim, nil)
	DrainStack(gs)
	if !thatPlayerOnBF(gs, patron) {
		t.Fatal("Patron of the Vein exiled itself")
	}
	if len(gs.Seats[2].Exile) != 1 || len(gs.Seats[2].Graveyard) != 0 {
		t.Fatalf("seat 2 exile %d graveyard %d, want the dead creature exiled", len(gs.Seats[2].Exile), len(gs.Seats[2].Graveyard))
	}
	if patron.Counters["+1/+1"] != 1 {
		t.Fatalf("Patron (a Vampire) has %d +1/+1 counters, want 1", patron.Counters["+1/+1"])
	}
}
