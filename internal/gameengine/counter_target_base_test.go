package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// CounterMod filters exported with the whole noun phrase in the base
// ("target creature you control"), which no picker recognises: the
// counter was put on, moved to or removed from nothing (Decimator Beetle,
// Woeleecher, Costume Closet, Simic Fluxmage + ~15). astload
// counter_target_base.go splits the phrase into a filter. 4 seats;
// verbatim prod ast_dataset.jsonl rows.

func counterTargetAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(counterTargetRows)))
	if err != nil {
		t.Fatal(err)
	}
	a, _ := c.Get(name)
	if a == nil {
		t.Fatalf("no AST for %s", name)
	}
	return a
}

func counterTargetGame() *GameState {
	gs := NewGameState(4, rand.New(rand.NewSource(97)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
	}
	return gs
}

func activateFirst(t *testing.T, gs *GameState, src *Permanent) {
	t.Helper()
	for i, ab := range src.Card.AST.Abilities {
		if a, ok := ab.(*gameast.Activated); ok {
			if _, ok := a.Effect.(*gameast.AddMana); ok {
				continue
			}
			gs.Seats[0].ManaPool = 5
			if err := ActivateAbility(gs, 0, src, i, nil); err != nil {
				t.Fatalf("activate: %v", err)
			}
			DrainStack(gs)
			return
		}
	}
	t.Fatal("no activated ability")
}

func TestCounterTargetBase_DecimatorBeetleAttack(t *testing.T) {
	gs := counterTargetGame()
	gs.Phase, gs.Step = "combat", "declare_attackers"
	beetle := addBattlefieldWithAST(gs, 0, "Decimator Beetle", 4, 5, counterTargetAST(t, "Decimator Beetle"), "creature")
	mine := addBattlefield(gs, 0, "Weakened Bear", 3, 3, "creature")
	mine.Counters["-1/-1"] = 1
	opp := addBattlefield(gs, 2, "Opponent Bear", 3, 3, "creature")
	opp.Owner, opp.Card.Owner = 2, 2
	beetle.Flags["attacking"] = 1
	SetAttackerDefender(beetle, 2)
	fireAttackTriggers(gs, 0, []*Permanent{beetle})
	DrainStack(gs)
	if mine.Counters["-1/-1"] != 0 {
		t.Errorf("the -1/-1 counter was not removed from the caster's creature (%d left)", mine.Counters["-1/-1"])
	}
	if opp.Counters["-1/-1"] != 1 {
		t.Errorf("defending player's creature has %d -1/-1 counters, want 1", opp.Counters["-1/-1"])
	}
}

func TestCounterTargetBase_RemoveAndMove(t *testing.T) {
	t.Run("Woeleecher", func(t *testing.T) {
		gs := counterTargetGame()
		src := addBattlefieldWithAST(gs, 0, "Woeleecher", 1, 1, counterTargetAST(t, "Woeleecher"), "creature")
		src.SummoningSick = false
		mine := addBattlefield(gs, 0, "Weakened Bear", 3, 3, "creature")
		mine.Counters["-1/-1"] = 2
		activateFirst(t, gs, src)
		if mine.Counters["-1/-1"] != 1 {
			t.Errorf("-1/-1 counters %d, want 1 (one removed)", mine.Counters["-1/-1"])
		}
	})
	t.Run("Costume Closet", func(t *testing.T) {
		gs := counterTargetGame()
		src := addBattlefieldWithAST(gs, 0, "Costume Closet", 0, 0, counterTargetAST(t, "Costume Closet"), "artifact")
		src.Counters["+1/+1"] = 2
		bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature")
		opp := addBattlefield(gs, 1, "Opponent Bear", 2, 2, "creature")
		opp.Owner, opp.Card.Owner = 1, 1
		activateFirst(t, gs, src)
		if bear.Counters["+1/+1"] != 1 || src.Counters["+1/+1"] != 1 {
			t.Errorf("Closet %d / Bear %d +1/+1 counters, want 1 / 1 (one moved)", src.Counters["+1/+1"], bear.Counters["+1/+1"])
		}
		if opp.Counters["+1/+1"] != 0 {
			t.Errorf("moved onto an opponent's creature")
		}
	})
	t.Run("Simic Fluxmage", func(t *testing.T) {
		gs := counterTargetGame()
		src := addBattlefieldWithAST(gs, 0, "Simic Fluxmage", 1, 2, counterTargetAST(t, "Simic Fluxmage"), "creature")
		src.SummoningSick = false
		src.Counters["+1/+1"] = 2
		bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature")
		activateFirst(t, gs, src)
		if bear.Counters["+1/+1"] != 1 || src.Counters["+1/+1"] != 1 {
			t.Errorf("Fluxmage %d / Bear %d +1/+1 counters, want 1 / 1 (one moved)", src.Counters["+1/+1"], bear.Counters["+1/+1"])
		}
	})
}

const counterTargetRows = `
{"name": "Decimator Beetle", "oracle_text": "When this creature enters, put a -1/-1 counter on target creature you control.\nWhenever this creature attacks, remove a -1/-1 counter from target creature you control and put a -1/-1 counter on up to one target creature defending player controls.", "type_line": "Creature — Insect", "mana_cost": "{3}{B}{G}", "cmc": 5.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Decimator Beetle", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "-1/-1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, put a -1/-1 counter on target creature you control"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "remove", "count": 1, "counter_kind": "-1/-1", "target": {"__ast_type__": "Filter", "base": "target creature you control", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "-1/-1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, remove a -1/-1 counter from target creature you control and put a -1/-1 counter on up to one target creature defending player controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Woeleecher", "oracle_text": "{W}, {T}: Remove a -1/-1 counter from target creature. If you do, you gain 2 life.", "type_line": "Creature — Elemental", "mana_cost": "{5}{W}", "cmc": 6.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Woeleecher", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "remove", "count": 1, "counter_kind": "-1/-1", "target": {"__ast_type__": "Filter", "base": "target creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}]}, "timing_restriction": null, "raw": "{w}, {t}: remove a -1/-1 counter from target creature. if you do, you gain 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Costume Closet", "oracle_text": "This artifact enters with two +1/+1 counters on it.\n{T}: Move a +1/+1 counter from this artifact onto target creature you control. Activate only as a sorcery.\nWhenever a modified creature you control leaves the battlefield, put a +1/+1 counter on this artifact. (Equipment, Auras you control, and counters are modifications.)", "type_line": "Artifact", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Costume Closet", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": [2, "+1/+1"], "layer": null}, "raw": "this artifact enters with two +1/+1 counters on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "move", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "target creature you control", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": "sorcery", "raw": "{t}: move a +1/+1 counter from this artifact onto target creature you control"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "modified_creature_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a modified creature you control leaves the battlefield, put a +1/+1 counter on this artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Simic Fluxmage", "oracle_text": "Evolve (Whenever a creature you control enters, if that creature has greater power or toughness than this creature, put a +1/+1 counter on this creature.)\n{1}{U}, {T}: Move a +1/+1 counter from this creature onto target creature.", "type_line": "Creature — Merfolk Wizard", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Simic Fluxmage", "abilities": [{"__ast_type__": "Keyword", "name": "evolve", "args": [], "raw": "evolve"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "move", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "target creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}{u}, {t}: move a +1/+1 counter from this creature onto target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
