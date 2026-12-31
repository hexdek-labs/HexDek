package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Whenever a creature you control with power 4 or greater enters, draw a
// card." The enters-subject parser marked "with power N or greater" as an
// unreadable rider, so the trigger never fired. Rows are verbatim.
const statEntersRows = `{"name": "Garruk's Uprising", "oracle_text": "When this enchantment enters, if you control a creature with power 4 or greater, draw a card.\nCreatures you control have trample. (Each of those creatures can deal excess combat damage to the player or planeswalker it's attacking.)\nWhenever a creature you control with power 4 or greater enters, draw a card.", "type_line": "Enchantment", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Garruk's Uprising", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "you_control_creature_power_ge", "args": [4]}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment enters, if you control a creature with power 4 or greater, draw a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "keyword_grant", "args": ["trample"], "layer": null}, "raw": "creatures you control have trample"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ally_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature you control with power 4 or greater enters, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Elemental Bond", "oracle_text": "Whenever a creature you control with power 3 or greater enters, draw a card.", "type_line": "Enchantment", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Elemental Bond", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ally_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "raw": "whenever a creature you control with power 3 or greater enters, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func statEntersGame(t *testing.T, observer string) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(statEntersRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(observer)
	if !ok {
		t.Fatalf("fixture missing %q", observer)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(613)), nil)
	gs.Active, gs.Phase, gs.Step = 3, "main", "precombat_main"
	for i := 0; i < 5; i++ {
		gs.Seats[3].Library = append(gs.Seats[3].Library, &Card{Name: "Forest", Owner: 3, Types: []string{"land"}})
	}
	p := addBattlefieldWithAST(gs, 3, observer, 0, 0, ast, "enchantment")
	_ = p
	return gs
}

func castVanillaCreature(t *testing.T, gs *GameState, name string, pow, tough int) {
	t.Helper()
	c := &Card{Name: name, Owner: 3, Types: []string{"creature"}, BasePower: pow, BaseToughness: tough, ManaCostString: "{G}", CMC: 1}
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, c)
	AddMana(gs, gs.Seats[3], "G", 1, "probe")
	if err := CastSpell(gs, 3, c, nil); err != nil {
		t.Fatalf("CastSpell %s: %v", name, err)
	}
	DrainStack(gs)
}

func handNamed(gs *GameState, seat int, name string) int {
	n := 0
	for _, c := range gs.Seats[seat].Hand {
		if c.Name == name {
			n++
		}
	}
	return n
}

func TestStatEnters_GarruksUprisingPowerFourOrGreater(t *testing.T) {
	gs := statEntersGame(t, "Garruk's Uprising")
	castVanillaCreature(t, gs, "Llanowar Elves", 1, 1)
	if n := handNamed(gs, 3, "Forest"); n != 0 {
		t.Fatalf("a 1-power creature must not draw; drew %d", n)
	}
	castVanillaCreature(t, gs, "Craw Wurm", 6, 4)
	if n := handNamed(gs, 3, "Forest"); n != 1 {
		t.Fatalf("Craw Wurm (power 6) should draw a card; drew %d", n)
	}
}

// Sibling (not on the benchmark): Elemental Bond, power 3 or greater.
func TestStatEnters_ElementalBondPowerThreeOrGreater(t *testing.T) {
	gs := statEntersGame(t, "Elemental Bond")
	castVanillaCreature(t, gs, "Grizzly Bears", 2, 2)
	castVanillaCreature(t, gs, "Hill Giant", 3, 3)
	if n := handNamed(gs, 3, "Forest"); n != 1 {
		t.Fatalf("only Hill Giant (power 3) should draw; drew %d", n)
	}
}

// The same subject parser feeds the source trigger doublers: Delney's
// "a creature you control with power 2 or less" now doubles a 2-power
// creature's trigger and not a 3-power one's.
func TestStatEnters_DelneyDoublerReadsPowerBound(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(613)), nil)
	delney := addBattlefield(gs, 0, "Delney, Streetwise Lookout", 2, 2, "creature")
	delney.Card.AST = &gameast.CardAST{Name: "Delney, Streetwise Lookout", Abilities: []gameast.Ability{
		&gameast.Static{Raw: "if a triggered ability of a creature you control with power 2 or less triggers, that ability triggers an additional time",
			Modification: &gameast.Modification{ModKind: "if_intervening_tail"}},
	}}
	small := addBattlefield(gs, 0, "Small", 2, 2, "creature")
	big := addBattlefield(gs, 0, "Big", 3, 3, "creature")
	if got := sourceTriggerExtra(gs, small); got != 1 {
		t.Fatalf("a 2-power creature's trigger should be doubled once, got %d", got)
	}
	if got := sourceTriggerExtra(gs, big); got != 0 {
		t.Fatalf("a 3-power creature's trigger should not be doubled, got %d", got)
	}
}
