package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Whenever you tap this land/creature for mana, <effect>": a trigger of
// the permanent itself, put on the stack when it is tapped for mana. Rows
// from a candidate export (per-card placeholders removed); 4 seats.
const selfTapRows = `
{"name": "Zhur-Taa Druid", "oracle_text": "{T}: Add {G}.\nWhenever you tap this creature for mana, it deals 1 damage to each opponent.", "type_line": "Creature — Human Druid", "mana_cost": "{R}{G}", "cmc": 2.0, "colors": ["G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Zhur-Taa Druid", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_tapped_for_mana", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you tap this creature for mana, it deals 1 damage to each opponent"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Forbidden Orchard", "oracle_text": "{T}: Add one mana of any color.\nWhenever you tap this land for mana, target opponent creates a 1/1 colorless Spirit creature token.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Forbidden Orchard", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_tapped_for_mana", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target opponent creates a 1/1 colorless spirit creature token"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you tap this land for mana, target opponent creates a 1/1 colorless spirit creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func selfTapAST(t *testing.T, name string) *Card {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(selfTapRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &Card{Name: name, AST: ast}
}

func selfTapGame() *GameState {
	gs := NewGameState(4, rand.New(rand.NewSource(404)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for s := 0; s < 4; s++ {
		gs.Seats[s].Life = 40
	}
	return gs
}

// Forbidden Orchard: tapped for mana, an opponent gets a 1/1 Spirit.
func TestSelfTappedForMana_ForbiddenOrchard(t *testing.T) {
	gs := selfTapGame()
	orchard := addBattlefield(gs, 0, "Forbidden Orchard", 0, 0, "land")
	orchard.Card.AST = selfTapAST(t, "Forbidden Orchard").AST
	if !TapLandForColor(gs, gs.Seats[0], orchard, "U") {
		t.Fatal("Forbidden Orchard taps for {U}")
	}
	DrainStack(gs)
	spirits := 0
	for s := 0; s < 4; s++ {
		for _, p := range gs.Seats[s].Battlefield {
			if p.IsToken() && gs.IsCreatureOf(p) {
				if s == 0 {
					t.Fatal("the Spirit goes to an opponent")
				}
				spirits++
			}
		}
	}
	if spirits != 1 {
		t.Fatalf("one Spirit for one tap, got %d", spirits)
	}
}

// Zhur-Taa Druid (sibling, a creature): tapped for {G}, 1 damage to each
// opponent.
func TestSelfTappedForMana_ZhurTaaDruid(t *testing.T) {
	gs := selfTapGame()
	druid := addBattlefield(gs, 0, "Zhur-Taa Druid", 1, 1, "creature")
	druid.Card.AST = selfTapAST(t, "Zhur-Taa Druid").AST
	if err := ActivateAbility(gs, 0, druid, 0, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	for s := 1; s < 4; s++ {
		if gs.Seats[s].Life != 39 {
			t.Fatalf("seat %d life %d, want 39", s, gs.Seats[s].Life)
		}
	}
	if gs.Seats[0].Life != 40 {
		t.Fatalf("the Druid's controller takes none: %d", gs.Seats[0].Life)
	}
}
