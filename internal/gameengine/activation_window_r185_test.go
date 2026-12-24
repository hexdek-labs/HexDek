package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1188 part 2 — activation windows ("only during your turn", "before
// attackers are declared"), "only if an opponent lost life this turn",
// "no more than twice each turn" and "activate only once". Rows are the
// 2026-10 export's lines verbatim.
const windowRows = `
{"name": "Stern Marshal", "oracle_text": "{T}: Target creature gets +2/+2 until end of turn. Activate only during your turn, before attackers are declared.", "type_line": "Creature \u2014 Human Soldier", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Stern Marshal", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 2, "toughness": 2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": "activate only during your turn, before attackers are declared", "raw": "{t}: target creature gets +2/+2 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hired Claw", "oracle_text": "Whenever you attack with one or more Lizards, this creature deals 1 damage to target opponent.\n{1}{R}: Put a +1/+1 counter on this creature. Activate only if an opponent lost life this turn and only once each turn.", "type_line": "Creature \u2014 Lizard Mercenary", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Hired Claw", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "with_modifier", "args": ["with one or more lizards, this creature deals 1 damage to target opponent"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you attack with one or more lizards, this creature deals 1 damage to target opponent"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}{r}: put a +1/+1 counter on this creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "activation_restriction", "args": ["activate only if an opponent lost life this turn and only once each turn"], "layer": null}, "raw": "activate only if an opponent lost life this turn and only once each turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Humble Defector", "oracle_text": "{T}: Draw two cards. Target opponent gains control of this creature. Activate only during your turn.", "type_line": "Creature \u2014 Human Rogue", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Humble Defector", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": "activate only during your turn", "raw": "{t}: draw two cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target opponent gains control of this creature"], "layer": null}], "layer": null}, "raw": "target opponent gains control of this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Pit Imp", "oracle_text": "Flying\n{B}: This creature gets +1/+0 until end of turn. Activate no more than twice each turn.", "type_line": "Creature \u2014 Imp", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Pit Imp", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": "activate no more than twice each turn", "raw": "{b}: this creature gets +1/+0 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Haunted Screen", "oracle_text": "{T}: Add {W} or {B}.\n{T}, Pay 1 life: Add {G}, {U}, or {R}.\n{7}: Put seven +1/+1 counters on this artifact. It becomes a 0/0 Spirit creature in addition to its other types. Activate only once.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Haunted Screen", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{W}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{B}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "pick": 1, "or_more": false}, "timing_restriction": null, "raw": "{t}: add {w} or {b}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": 1, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{G}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{U}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{R}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "pick": 1, "or_more": false}, "timing_restriction": null, "raw": "{t}, pay 1 life: add {g}, {u}, or {r}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{7}", "generic": 7, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 7, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": "activate only once", "raw": "{7}: put seven +1/+1 counters on this artifact"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_becomes", "args": ["it becomes a 0/0 spirit creature in addition to its other types"], "layer": null}, "raw": "it becomes a 0/0 spirit creature in addition to its other types"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func windowSetup(t *testing.T, name string, actIdx int) (*GameState, *Permanent, int) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(windowRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("%s missing from fixture", name)
	}
	gs := NewGameState(2, rand.New(rand.NewSource(1188)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		for j := 0; j < 10; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Filler", Owner: i})
		}
	}
	p := addCreature(gs, 0, name, 2, 2)
	p.Card.AST = ast
	n := -1
	for i, a := range ast.Abilities {
		if _, ok := a.(*gameast.Activated); ok {
			n++
			if n == actIdx {
				return gs, p, i
			}
		}
	}
	t.Fatalf("%s: activated ability %d not found", name, actIdx)
	return nil, nil, 0
}

func fund(gs *GameState, generic int, colors string) {
	s := gs.Seats[0]
	EnsureTypedPool(s)
	s.ManaPool = generic + len(colors)
	s.Mana.Any = generic
	for _, c := range colors {
		switch c {
		case 'R':
			s.Mana.R++
		case 'B':
			s.Mana.B++
		}
	}
}

// Hired Claw: "{1}{R}: Put a +1/+1 counter on this creature. Activate only
// if an opponent lost life this turn and only once each turn."
func TestActivationWindow_HiredClawNeedsOpponentLifeLoss(t *testing.T) {
	gs, p, idx := windowSetup(t, "Hired Claw", 0)
	fund(gs, 1, "R")
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("activated with no opponent having lost life this turn")
	}
	LoseLife(gs, 1, 1, "test")
	fund(gs, 1, "R")
	if err := ActivateAbility(gs, 0, p, idx, nil); err != nil {
		t.Fatalf("refused after an opponent lost life: %v", err)
	}
	DrainStack(gs)
	fund(gs, 1, "R")
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("activated twice in one turn")
	}
}

// Humble Defector: "{T}: Draw two cards. ... Activate only during your turn."
func TestActivationWindow_OnlyDuringYourTurn(t *testing.T) {
	gs, p, idx := windowSetup(t, "Humble Defector", 0)
	gs.Active = 1
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("activated during an opponent's turn")
	}
	gs.Active = 0
	if err := ActivateAbility(gs, 0, p, idx, nil); err != nil {
		t.Fatalf("refused during its controller's turn: %v", err)
	}
}

// Stern Marshal: "{T}: ... Activate only during your turn, before attackers
// are declared."
func TestActivationWindow_BeforeAttackers(t *testing.T) {
	gs, p, idx := windowSetup(t, "Stern Marshal", 0)
	addCreature(gs, 0, "Grizzly Bears", 2, 2)
	gs.Seats[0].Turn.Attacked = true
	gs.Phase, gs.Step = "main", "postcombat_main"
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("activated after attackers were declared")
	}
	gs.Seats[0].Turn.Attacked = false
	gs.Phase, gs.Step = "main", "precombat_main"
	if err := ActivateAbility(gs, 0, p, idx, nil); err != nil {
		t.Fatalf("refused in the precombat main phase: %v", err)
	}
}

// Pit Imp: "{B}: +1/+0 until end of turn. Activate no more than twice each
// turn."
func TestActivationWindow_NoMoreThanTwice(t *testing.T) {
	gs, p, idx := windowSetup(t, "Pit Imp", 0)
	for i := 0; i < 2; i++ {
		fund(gs, 0, "B")
		if err := ActivateAbility(gs, 0, p, idx, nil); err != nil {
			t.Fatalf("activation %d refused: %v", i+1, err)
		}
		DrainStack(gs)
	}
	fund(gs, 0, "B")
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("third activation in one turn allowed")
	}
	gs.Turn++
	fund(gs, 0, "B")
	if err := ActivateAbility(gs, 0, p, idx, nil); err != nil {
		t.Fatalf("refused on the next turn: %v", err)
	}
}

// Haunted Screen: "{7}: Put seven +1/+1 counters on this artifact. ...
// Activate only once."
func TestActivationWindow_ActivateOnlyOnce(t *testing.T) {
	gs, p, idx := windowSetup(t, "Haunted Screen", 2)
	fund(gs, 7, "")
	if err := ActivateAbility(gs, 0, p, idx, nil); err != nil {
		t.Fatalf("first activation refused: %v", err)
	}
	DrainStack(gs)
	gs.Turn += 2
	fund(gs, 7, "")
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("'activate only once' ability activated again on a later turn")
	}
}
