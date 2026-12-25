package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1465 (tape r4): "At the beginning of ..., if <condition>, <effect>"
// abilities went on the stack every step and resolved doing nothing when
// the condition was false (Inventors' Fair, Ragost, werewolf transforms).
// CR 603.4: an intervening "if" is checked when the trigger event occurs;
// a false condition means the ability does not trigger at all. Rows are
// the verbatim prod ast_dataset.jsonl entries.
const interveningIfRows = `
{"name": "Hermit of the Natterknolls // Lone Wolf of the Natterknolls", "oracle_text": "Whenever an opponent casts a spell during your turn, draw a card.\nAt the beginning of each upkeep, if no spells were cast last turn, transform this creature.\nWhenever an opponent casts a spell during your turn, draw two cards.\nAt the beginning of each upkeep, if a player cast two or more spells last turn, transform this creature.", "type_line": "Creature — Human Werewolf // Creature — Werewolf", "mana_cost": "", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Hermit of the Natterknolls // Lone Wolf of the Natterknolls", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["during your turn, draw a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts a spell during your turn, draw a card"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "no_spells_cast_last_turn", "args": []}, "body": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each upkeep, if no spells were cast last turn, transform this creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["during your turn, draw two cards"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts a spell during your turn, draw two cards"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "two_plus_spells_cast_last_turn", "args": []}, "body": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each upkeep, if a player cast two or more spells last turn, transform this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ragost, Deft Gastronaut", "oracle_text": "Artifacts you control are Foods in addition to their other types and have \"{2}, {T}, Sacrifice this artifact: You gain 3 life.\"\n{1}, {T}, Sacrifice a Food: Ragost deals 3 damage to each opponent.\nAt the beginning of each end step, if you gained life this turn, untap Ragost.", "type_line": "Legendary Creature — Lobster Citizen", "mana_cost": "{R}{W}", "cmc": 2.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Ragost, Deft Gastronaut", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["artifacts you control are foods in addition to their other types and have \"{2}"]}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 3, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "artifacts you control are foods in addition to their other types and have \"{2}, {t}, sacrifice this artifact: you gain 3 life.\""}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "food", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{1}, {t}, sacrifice a food: ~ deals 3 damage to each opponent"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["you gained life this turn"]}, "body": {"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each end step, if you gained life this turn, untap ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Inventors' Fair", "oracle_text": "At the beginning of your upkeep, if you control three or more artifacts, you gain 1 life.\n{T}: Add {C}.\n{4}, {T}, Sacrifice Inventors' Fair: Search your library for an artifact card, reveal it, put it into your hand, then shuffle. Activate only if you control three or more artifacts.", "type_line": "Legendary Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Inventors' Fair", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["you control three or more artifacts"]}, "body": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, if you control three or more artifacts, you gain 1 life"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{4}", "generic": 4, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": true, "reveal": true, "rest": null}, "timing_restriction": null, "raw": "{4}, {t}, sacrifice ~: search your library for an artifact card, reveal it, put it into your hand, then shuffle"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "activation_restriction", "args": ["activate only if you control three or more artifacts"], "layer": null}, "raw": "activate only if you control three or more artifacts"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func interveningIfGame(t *testing.T, name string, typ ...string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(interveningIfRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %s", name)
	}
	gs := NewGameState(2, rand.New(rand.NewSource(5)), nil)
	gs.Turn, gs.Active = 4, 0
	p := addCreature(gs, 0, name, 2, 2)
	p.Card.Types = typ
	p.Card.AST = ast
	return gs, p
}

// stackPushesFrom counts the abilities src put on the stack.
func stackPushesFrom(gs *GameState, src string) int {
	n := 0
	for _, ev := range gs.EventLog {
		if ev.Kind == "stack_push" && ev.Source == src {
			n++
		}
	}
	return n
}

func addArtifactNamed(gs *GameState, seat int, name string) {
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, &Permanent{
		Card:       &Card{Name: name, Owner: seat, Types: []string{"artifact"}},
		Controller: seat, Timestamp: gs.NextTimestamp(),
		Counters: map[string]int{}, Flags: map[string]int{},
	})
}

func TestInterveningIf_InventorsFair_NoTriggerBelowThreeArtifacts(t *testing.T) {
	gs, _ := interveningIfGame(t, "Inventors' Fair", "land")
	addArtifactNamed(gs, 0, "Sol Ring")
	life := gs.Seats[0].Life
	gs.Phase, gs.Step = "beginning", "upkeep"
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if n := stackPushesFrom(gs, "Inventors' Fair"); n != 0 {
		t.Fatalf("Inventors' Fair put %d abilities on the stack with 1 artifact; the intervening if is false, want 0", n)
	}
	if gs.Seats[0].Life != life {
		t.Fatalf("life %d, want %d", gs.Seats[0].Life, life)
	}
}

func TestInterveningIf_InventorsFair_TriggersWithThreeArtifacts(t *testing.T) {
	gs, _ := interveningIfGame(t, "Inventors' Fair", "land")
	for _, n := range []string{"Sol Ring", "Mind Stone", "Arcane Signet"} {
		addArtifactNamed(gs, 0, n)
	}
	life := gs.Seats[0].Life
	gs.Phase, gs.Step = "beginning", "upkeep"
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if n := stackPushesFrom(gs, "Inventors' Fair"); n != 1 {
		t.Fatalf("Inventors' Fair put %d abilities on the stack with 3 artifacts, want 1", n)
	}
	if gs.Seats[0].Life != life+1 {
		t.Fatalf("life %d, want %d", gs.Seats[0].Life, life+1)
	}
}

func TestInterveningIf_Ragost_EndStepNeedsLifeGained(t *testing.T) {
	gs, ragost := interveningIfGame(t, "Ragost, Deft Gastronaut", "creature")
	ragost.Tapped = true
	gs.Phase, gs.Step = "ending", "end"
	FirePhaseTriggers(gs, "ending", "end")
	DrainStack(gs)
	if n := stackPushesFrom(gs, "Ragost, Deft Gastronaut"); n != 0 {
		t.Fatalf("Ragost put %d end-step abilities on the stack with no life gained, want 0", n)
	}
	if !ragost.Tapped {
		t.Fatal("Ragost untapped with no life gained")
	}

	GainLife(gs, 0, 3, "Food")
	FirePhaseTriggers(gs, "ending", "end")
	DrainStack(gs)
	if n := stackPushesFrom(gs, "Ragost, Deft Gastronaut"); n != 1 {
		t.Fatalf("Ragost put %d end-step abilities on the stack after gaining life, want 1", n)
	}
	if ragost.Tapped {
		t.Fatal("Ragost stayed tapped after its controller gained life")
	}
}

func TestInterveningIf_Werewolf_NoTransformTriggerAfterASpell(t *testing.T) {
	const name = "Hermit of the Natterknolls // Lone Wolf of the Natterknolls"
	gs, _ := interveningIfGame(t, name, "creature")
	gs.LastTurnSpells.HasLastTurn = true
	gs.LastTurnSpells.Total = 1
	gs.LastTurnSpells.MaxBySeat = 1
	gs.Phase, gs.Step = "beginning", "upkeep"
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if n := stackPushesFrom(gs, name); n != 0 {
		t.Fatalf("werewolf put %d upkeep transform abilities on the stack after one spell last turn, want 0", n)
	}
}

// headInterveningIf must not treat a trailing "if" as intervening.
func TestHeadInterveningIf_TrailingIfIsNotIntervening(t *testing.T) {
	_, fair := interveningIfGame(t, "Inventors' Fair", "land")
	for _, ab := range fair.Card.AST.Abilities {
		trig, ok := ab.(*gameast.Triggered)
		if !ok {
			continue
		}
		if headInterveningIf(trig) == nil {
			t.Fatal("Inventors' Fair upkeep clause not recognised as an intervening if")
		}
		c := *trig
		c.Raw = "at the beginning of your upkeep, you gain 1 life if you control three or more artifacts"
		if headInterveningIf(&c) != nil {
			t.Fatal("a trailing if was treated as an intervening if")
		}
		return
	}
	t.Fatal("no triggered ability")
}
