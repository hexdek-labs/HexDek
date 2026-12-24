package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1227 parser fix — the exporter now writes an ability-word static that
// grants its own permanent a quoted activated ability (the Odyssey
// "Possessed" cycle, Repentant Vampire, Fledgling Dragon, Vigilant Sentry,
// Gobhobbler Rats) as the quoted Activated itself, at its real cost, with
// the ability word in Cost.Extra. These rows are scripts/export_ast_dataset.py
// card_row output for the current oracle text, produced with the fixed parser.
// The engine must charge the real cost and enforce the ability word.
const selfGrantRows = `
{"name": "Possessed Aven", "oracle_text": "Flying\nThreshold — As long as there are seven or more cards in your graveyard, this creature gets +1/+1, is black, and has \"{2}{B}, {T}: Destroy target blue creature.\"", "type_line": "Creature — Bird Soldier Horror", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "abilities": [{"__ast_type__": "Keyword", "args": [], "name": "flying", "raw": "flying"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "args": [], "kind": "threshold"}, "modification": {"__ast_type__": "Modification", "args": ["threshold", "condition_only", "as long as there are seven or more cards in your graveyard, this creature gets +1/+1 and is black"], "kind": "ability_word", "layer": null}, "raw": "threshold - as long as there are seven or more cards in your graveyard, this creature gets +1/+1 and is black"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "discard": null, "exile_self": false, "extra": ["threshold - {2}{b}, {t}"], "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "color": [], "generic": 2, "is_phyrexian": false, "is_snow": false, "is_x": false, "raw": "{2}"}, {"__ast_type__": "ManaSymbol", "color": ["B"], "generic": 0, "is_phyrexian": false, "is_snow": false, "is_x": false, "raw": "{b}"}]}, "pay_life": null, "remove_counters": null, "return_self_to_hand": false, "sacrifice": null, "tap": true, "untap": false}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "blue", "color_exclude": [], "color_filter": [], "count": null, "creature_types": [], "extra": [], "mana_value": null, "mana_value_op": null, "nontoken": false, "opponent_controls": false, "quantifier": "one", "targeted": true, "you_control": false}}, "raw": "threshold - {2}{b}, {t}: destroy target blue creature", "timing_restriction": null}], "disguise_cost": null, "faces": [], "fully_parsed": true, "has_disguise": false, "has_megamorph": false, "has_morph": false, "manifest_token": false, "morph_cost": null, "name": "Possessed Aven", "parse_errors": []}}
{"name": "Repentant Vampire", "oracle_text": "Flying\nWhenever a creature dealt damage by this creature this turn dies, put a +1/+1 counter on this creature.\nThreshold — As long as there are seven or more cards in your graveyard, this creature is white and has \"{T}: Destroy target black creature.\"", "type_line": "Creature — Vampire", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "abilities": [{"__ast_type__": "Keyword", "args": [], "name": "flying", "raw": "flying"}, {"__ast_type__": "Triggered", "effect": {"__ast_type__": "CounterMod", "count": 1, "counter_kind": "+1/+1", "kind": "counter_mod", "op": "put", "target": {"__ast_type__": "Filter", "base": "this", "color_exclude": [], "color_filter": [], "count": null, "creature_types": [], "extra": [], "mana_value": null, "mana_value_op": null, "nontoken": false, "opponent_controls": false, "quantifier": "one", "targeted": false, "you_control": false}}, "intervening_if": null, "raw": "whenever a creature dealt damage by this creature this turn dies, put a +1/+1 counter on this creature", "timing_restriction": null, "trigger": {"__ast_type__": "Trigger", "actor": null, "condition": null, "controller": null, "event": "creature_dies", "phase": null, "target_filter": null}}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "args": [], "kind": "threshold"}, "modification": {"__ast_type__": "Modification", "args": ["threshold", "condition_only", "as long as there are seven or more cards in your graveyard, this creature is white"], "kind": "ability_word", "layer": null}, "raw": "threshold - as long as there are seven or more cards in your graveyard, this creature is white"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "discard": null, "exile_self": false, "extra": ["threshold - {t}"], "mana": null, "pay_life": null, "remove_counters": null, "return_self_to_hand": false, "sacrifice": null, "tap": true, "untap": false}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "black", "color_exclude": [], "color_filter": [], "count": null, "creature_types": [], "extra": [], "mana_value": null, "mana_value_op": null, "nontoken": false, "opponent_controls": false, "quantifier": "one", "targeted": true, "you_control": false}}, "raw": "threshold - {t}: destroy target black creature", "timing_restriction": null}], "disguise_cost": null, "faces": [], "fully_parsed": true, "has_disguise": false, "has_megamorph": false, "has_morph": false, "manifest_token": false, "morph_cost": null, "name": "Repentant Vampire", "parse_errors": []}}
`

func selfGrantSetup(t *testing.T, name string) (*GameState, *Permanent, int) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(selfGrantRows)))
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
			if idx != -1 {
				t.Fatalf("%s: more than one Activated ability exported", name)
			}
			idx = i
		}
	}
	if idx == -1 {
		t.Fatalf("%s: no Activated ability exported", name)
	}
	return gs, p, idx
}

func selfGrantFillGraveyard(gs *GameState, n int) {
	for i := 0; i < n; i++ {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Dead", Owner: 0, Types: []string{"sorcery"}})
	}
}

func selfGrantPayBlack(gs *GameState, n int) {
	s := gs.Seats[0]
	EnsureTypedPool(s)
	s.ManaPool = n
	s.Mana.B = n
}

func selfGrantOnBattlefield(gs *GameState, seat int, p *Permanent) bool {
	for _, q := range gs.Seats[seat].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

func TestSelfGrant_PossessedAven_NeedsThreshold(t *testing.T) {
	gs, p, idx := selfGrantSetup(t, "Possessed Aven")
	victim := addCreature(gs, 1, "Blue Guy", 2, 2)
	victim.Card.Colors = []string{"U"}
	selfGrantPayBlack(gs, 3)
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("granted ability activated without threshold")
	}
	DrainStack(gs)
	if !selfGrantOnBattlefield(gs, 1, victim) {
		t.Fatalf("blue creature destroyed without threshold")
	}
}

func TestSelfGrant_PossessedAven_NeedsItsMana(t *testing.T) {
	gs, p, idx := selfGrantSetup(t, "Possessed Aven")
	victim := addCreature(gs, 1, "Blue Guy", 2, 2)
	victim.Card.Colors = []string{"U"}
	selfGrantFillGraveyard(gs, 7)
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("granted {2}{B} ability activated with no mana")
	}
	DrainStack(gs)
	if !selfGrantOnBattlefield(gs, 1, victim) {
		t.Fatalf("blue creature destroyed for free")
	}
}

func TestSelfGrant_PossessedAven_WorksWithThresholdAndMana(t *testing.T) {
	gs, p, idx := selfGrantSetup(t, "Possessed Aven")
	victim := addCreature(gs, 1, "Blue Guy", 2, 2)
	victim.Card.Colors = []string{"U"}
	selfGrantFillGraveyard(gs, 7)
	selfGrantPayBlack(gs, 3)
	if err := ActivateAbility(gs, 0, p, idx, nil); err != nil {
		t.Fatalf("granted ability refused with threshold and {2}{B}: %v", err)
	}
	DrainStack(gs)
	if selfGrantOnBattlefield(gs, 1, victim) {
		t.Fatalf("blue creature survived the granted destroy")
	}
	if !p.Tapped {
		t.Fatalf("{T} cost not paid")
	}
	if got := gs.Seats[0].ManaPool; got != 0 {
		t.Fatalf("mana left in pool = %d, want 0 ({2}{B} charged)", got)
	}
}

func TestSelfGrant_RepentantVampire_TapOnly(t *testing.T) {
	gs, p, idx := selfGrantSetup(t, "Repentant Vampire")
	victim := addCreature(gs, 1, "Black Guy", 2, 2)
	victim.Card.Colors = []string{"B"}
	if err := ActivateAbility(gs, 0, p, idx, nil); err == nil {
		t.Fatalf("granted ability activated without threshold")
	}
	selfGrantFillGraveyard(gs, 7)
	if err := ActivateAbility(gs, 0, p, idx, nil); err != nil {
		t.Fatalf("granted {T} ability refused with threshold: %v", err)
	}
	DrainStack(gs)
	if selfGrantOnBattlefield(gs, 1, victim) {
		t.Fatalf("black creature survived the granted destroy")
	}
}
