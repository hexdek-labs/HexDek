package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1187 boast and exhaust use limits. Rows are the 2026-10 export's lines,
// verbatim: the label sits in Cost.Extra ("boast - {4}{r}") with a null
// timing restriction.
const boastExhaustRows = `
{"name": "Dragonkin Berserker", "oracle_text": "First strike\nBoast abilities you activate cost {1} less to activate for each Dragon you control.\nBoast \u2014 {4}{R}: Create a 5/5 red Dragon creature token with flying. (Activate only if this creature attacked this turn and only once each turn.)", "type_line": "Creature \u2014 Human Berserker", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Dragonkin Berserker", "abilities": [{"__ast_type__": "Keyword", "name": "first strike", "args": [], "raw": "first strike"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "named_ability_cost_reduce", "args": ["boast", "", "{1}", "dragon you control"], "layer": null}, "raw": "boast abilities you activate cost {1} less to activate for each dragon you control"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["boast - {4}{r}"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [5, 5], "types": ["dragon"], "color": ["R"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "boast - {4}{r}: create a 5/5 red dragon creature token with flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Pacesetter Paragon", "oracle_text": "Exhaust \u2014 {2}{R}: Put a +1/+1 counter on this creature. It gains double strike until end of turn. (Activate each exhaust ability only once.)", "type_line": "Creature \u2014 Human Pilot", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Pacesetter Paragon", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["exhaust - {2}{r}"]}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "exhaust - {2}{r}: put a +1/+1 counter on this creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_grant_multi", "args": ["double strike"], "layer": null}, "raw": "it gains double strike until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func boastCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(boastExhaustRows)))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func firstActivatedIdx(ast *gameast.CardAST) int {
	for i, a := range ast.Abilities {
		if _, ok := a.(*gameast.Activated); ok {
			return i
		}
	}
	return -1
}

func newBoastGame(t *testing.T, turn int) *GameState {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(1187)), nil)
	gs.Turn, gs.Active = turn, 0
	gs.Phase, gs.Step = "precombat_main", ""
	return gs
}

func fundSeat(gs *GameState, seat, red, generic int) {
	s := gs.Seats[seat]
	EnsureTypedPool(s)
	s.ManaPool = red + generic
	s.Mana.R = red
	s.Mana.Any = generic
}

func dragonCount(gs *GameState) int {
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card != nil && strings.Contains(strings.ToLower(p.Card.DisplayName()), "dragon") && p.IsToken() {
			n++
		}
	}
	return n
}

// CR 702.142a: activate only if this creature attacked this turn and only
// once each turn.
func TestBoast_OnlyAfterAttackingOncePerTurn(t *testing.T) {
	c := boastCorpus(t)
	ast, ok := c.Get("Dragonkin Berserker")
	if !ok {
		t.Fatal("Dragonkin Berserker missing from fixture")
	}
	idx := firstActivatedIdx(ast)
	gs := newBoastGame(t, 3)
	p := addCreature(gs, 0, "Dragonkin Berserker", 2, 2)
	p.Card.AST = ast

	fundSeat(gs, 0, 1, 4)
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("boast activated before the creature attacked")
	}

	gs.Phase, gs.Step = "combat", "declare_attackers"
	if got := DeclareAttackers(gs, 0); len(got) != 1 {
		t.Fatalf("setup: Berserker did not attack (%d attackers)", len(got))
	}

	fundSeat(gs, 0, 0, 0)
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("boast activated with no mana ({4}{R} must be paid)")
	}
	fundSeat(gs, 0, 1, 4)
	if err := ActivateAbility(gs, 0, p, idx, nil); err != nil {
		t.Fatalf("boast after attacking, with {4}{R}, refused: %v", err)
	}
	DrainStack(gs)
	fundSeat(gs, 0, 1, 4)
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("boast activated twice in one turn")
	}
	DrainStack(gs)
	if n := dragonCount(gs); n != 1 {
		t.Fatalf("Dragon tokens = %d, want 1", n)
	}

	// Next turn, no attack yet: not allowed.
	gs.Turn = 4
	gs.Phase, gs.Step = "precombat_main", ""
	fundSeat(gs, 0, 1, 4)
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("boast activated on a later turn without attacking that turn")
	}
}

// CR 702.177a: exhaust — activate only once (per object, for the game).
func TestExhaust_LabelledCostOnlyOnce(t *testing.T) {
	c := boastCorpus(t)
	ast, ok := c.Get("Pacesetter Paragon")
	if !ok {
		t.Fatal("Pacesetter Paragon missing from fixture")
	}
	idx := firstActivatedIdx(ast)
	gs := newBoastGame(t, 1)
	p := addCreature(gs, 0, "Pacesetter Paragon", 2, 2)
	p.Card.AST = ast
	if !IsExhaustAbility(p, idx) {
		t.Fatalf("exhaust - {2}{r} not recognised as an exhaust ability")
	}
	fundSeat(gs, 0, 1, 2)
	if err := ActivateAbility(gs, 0, p, idx, nil); err != nil {
		t.Fatalf("first exhaust activation refused: %v", err)
	}
	DrainStack(gs)
	gs.Turn = 5
	fundSeat(gs, 0, 1, 2)
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("exhaust ability activated a second time")
	}
	if got := p.Counters["+1/+1"]; got != 1 {
		t.Fatalf("+1/+1 counters = %d, want 1", got)
	}
}
