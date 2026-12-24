package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1227 — ability-word conditions on activated abilities, and mis-parsed
// "as long as" statics exported as Activated nodes. Rows are the 2026-10
// export's lines verbatim.
const condRows = `
{"name": "Possessed Aven", "oracle_text": "Flying\nThreshold \u2014 As long as there are seven or more cards in your graveyard, this creature gets +1/+1, is black, and has \"{2}{B}, {T}: Destroy target blue creature.\"", "type_line": "Creature \u2014 Bird Soldier Horror", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Possessed Aven", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["threshold - as long as there are seven or more cards in your graveyard", "this creature gets +1/+1", "is black", "and has \"{2}{b}"]}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "blue", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "threshold - as long as there are seven or more cards in your graveyard, this creature gets +1/+1, is black, and has \"{2}{b}, {t}: destroy target blue creature.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thought Shucker", "oracle_text": "Threshold \u2014 {1}{U}: Put a +1/+1 counter on this creature and draw a card. Activate only if there are seven or more cards in your graveyard and only once.", "type_line": "Creature \u2014 Rat Rogue", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Thought Shucker", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["threshold - {1}{u}"]}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "timing_restriction": null, "raw": "threshold - {1}{u}: put a +1/+1 counter on this creature and draw a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "activation_restriction", "args": ["activate only if there are seven or more cards in your graveyard and only once"], "layer": null}, "raw": "activate only if there are seven or more cards in your graveyard and only once"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Argent Sphinx", "oracle_text": "Flying\nMetalcraft \u2014 {U}: Exile this creature. Return it to the battlefield under your control at the beginning of the next end step. Activate only if you control three or more artifacts.", "type_line": "Creature \u2014 Sphinx", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Argent Sphinx", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["metalcraft - {u}"]}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "metalcraft - {u}: exile this creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "reanimate_it_tail", "args": [], "layer": null}, "raw": "return it to the battlefield under your control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "activation_restriction", "args": ["activate only if you control three or more artifacts"], "layer": null}, "raw": "activate only if you control three or more artifacts"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func condSetup(t *testing.T, name string) (*GameState, *Permanent, int) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(condRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("%s missing from fixture", name)
	}
	gs := NewGameState(2, rand.New(rand.NewSource(1227)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "precombat_main", ""
	for j := 0; j < 10; j++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Filler", Owner: 0})
	}
	p := addCreature(gs, 0, name, 3, 3)
	p.Card.AST = ast
	idx := -1
	for i, a := range ast.Abilities {
		if _, ok := a.(*gameast.Activated); ok {
			idx = i
			break
		}
	}
	return gs, p, idx
}

func payBlue(gs *GameState, n int) {
	s := gs.Seats[0]
	EnsureTypedPool(s)
	s.ManaPool = n
	s.Mana.U = n
}

func TestAbilityWordCondition_Threshold(t *testing.T) {
	gs, p, idx := condSetup(t, "Thought Shucker")
	payBlue(gs, 2)
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("Threshold ability activated with an empty graveyard")
	}
	for i := 0; i < 7; i++ {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Dead", Owner: 0, Types: []string{"sorcery"}})
	}
	payBlue(gs, 2)
	if err := ActivateAbility(gs, 0, p, idx, nil); err != nil {
		t.Fatalf("Threshold ability refused with seven cards in the graveyard: %v", err)
	}
}

func TestAbilityWordCondition_Metalcraft(t *testing.T) {
	gs, p, idx := condSetup(t, "Argent Sphinx")
	payBlue(gs, 1)
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("Metalcraft ability activated with no artifacts")
	}
	for i := 0; i < 3; i++ {
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &Permanent{
			Card: &Card{Name: "Ornithopter", Owner: 0, Types: []string{"artifact"}}, Controller: 0, Owner: 0,
			Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{},
		})
	}
	payBlue(gs, 1)
	if err := ActivateAbility(gs, 0, p, idx, nil); err != nil {
		t.Fatalf("Metalcraft ability refused with three artifacts: %v", err)
	}
}

// Possessed Aven's threshold static ("as long as there are seven or more
// cards in your graveyard, this creature ... has '{2}{B}, {T}: Destroy
// target blue creature.'") was exported as a free Activated destroy.
func TestAbilityWordCondition_MisparsedStaticNotActivatable(t *testing.T) {
	gs, p, idx := condSetup(t, "Possessed Aven")
	victim := addCreature(gs, 1, "Blue Guy", 2, 2)
	victim.Card.Colors = []string{"U"}
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("mis-parsed 'as long as' static was activated")
	}
	DrainStack(gs)
	for _, q := range gs.Seats[1].Battlefield {
		if q == victim {
			return
		}
	}
	t.Fatalf("the opponent's blue creature was destroyed")
}
