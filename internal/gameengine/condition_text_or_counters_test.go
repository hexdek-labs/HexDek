package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r12: two raw "if" gates came back condition_unrecognized and the
// gated effect never happened. Packsong Pup ("if you control another Wolf
// or Werewolf, put a +1/+1 counter on this creature"; g1105 #1026) and
// Ordeal of Thassa ("Then if it has three or more +1/+1 counters on it,
// sacrifice this Aura", then draw two; g1101 #878). Verbatim prod rows.
const condTextRows = `{"name": "Ordeal of Thassa", "oracle_text": "Enchant creature\nWhenever enchanted creature attacks, put a +1/+1 counter on it. Then if it has three or more +1/+1 counters on it, sacrifice this Aura.\nWhen you sacrifice this Aura, draw two cards.", "type_line": "Enchantment — Aura", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Ordeal of Thassa", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["it has three or more +1/+1 counters on it"]}, "body": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever enchanted creature attacks, put a +1/+1 counter on it. then if it has three or more +1/+1 counters on it, sacrifice this aura"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_sacrifice_type", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when you sacrifice this aura, draw two cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Packsong Pup", "oracle_text": "At the beginning of combat on your turn, if you control another Wolf or Werewolf, put a +1/+1 counter on this creature.\nWhen this creature dies, you gain life equal to its power.", "type_line": "Creature — Wolf", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Packsong Pup", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "combat_start_yours", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["you control another wolf or werewolf"]}, "body": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of combat on your turn, if you control another wolf or werewolf, put a +1/+1 counter on this creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, you gain life equal to its power"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func condTextAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(condTextRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return ast
}

func firstTriggerEffect(t *testing.T, ast *gameast.CardAST) gameast.Effect {
	t.Helper()
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			return tr.Effect
		}
	}
	t.Fatal("no triggered ability")
	return nil
}

func TestConditionText_PacksongPupAnotherWolfOrWerewolf(t *testing.T) {
	ast := condTextAST(t, "Packsong Pup")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 35, 1
	pup := addBattlefield(gs, 1, "Packsong Pup", 1, 1, "creature", "wolf")
	pup.Card.AST = ast
	ResolveEffect(gs, pup, firstTriggerEffect(t, ast))
	if pup.Counters["+1/+1"] != 0 {
		t.Fatal("Packsong Pup got a counter with no other Wolf or Werewolf (it does not count itself)")
	}
	addBattlefield(gs, 1, "Hinterland Logger", 2, 1, "creature", "human", "werewolf")
	ResolveEffect(gs, pup, firstTriggerEffect(t, ast))
	if pup.Counters["+1/+1"] != 1 {
		t.Fatalf("Packsong Pup has %d counters with a Werewolf in play, want 1", pup.Counters["+1/+1"])
	}
}

func TestConditionText_OrdealSacrificedAtThirdCounter(t *testing.T) {
	ast := condTextAST(t, "Ordeal of Thassa")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 28, 1
	rafiq := addBattlefield(gs, 1, "Rafiq of the Many", 3, 3, "creature")
	rafiq.Counters["+1/+1"] = 2
	ordeal := addBattlefield(gs, 1, "Ordeal of Thassa", 0, 0, "enchantment", "aura")
	ordeal.Card.AST = ast
	ordeal.Owner = 1
	ordeal.Card.Owner = 1
	ordeal.AttachedTo = rafiq
	for i := 0; i < 5; i++ {
		gs.Seats[1].Library = append(gs.Seats[1].Library, &Card{Name: "Island", Owner: 1, Types: []string{"basic", "land"}})
	}
	gs.Phase, gs.Step = "combat", "declare_attackers"
	rafiq.Flags["attacking"] = 1
	SetAttackerDefender(rafiq, 2)
	fireAttackTriggers(gs, 1, []*Permanent{rafiq})
	DrainStack(gs)
	if rafiq.Counters["+1/+1"] != 3 {
		t.Fatalf("Rafiq has %d counters, want 3", rafiq.Counters["+1/+1"])
	}
	if permanentOnBattlefield(gs, ordeal) {
		t.Fatal("Ordeal of Thassa was not sacrificed at the third counter")
	}
	if len(gs.Seats[1].Hand) != 2 {
		t.Fatalf("hand %d after sacrificing the Ordeal, want 2", len(gs.Seats[1].Hand))
	}
}
