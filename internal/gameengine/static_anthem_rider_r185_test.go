package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1220 follow-up — #1223 opened the layer gate for anthem statics, but an
// anthem whose raw carries a rider the args don't ("for each experience
// counter you have", "as long as you control an Equipment") then applied
// flat and unconditionally. Those must stay off until the rider is modelled.
const condAnthemRows = `
{"name": "Call for Unity", "oracle_text": "Revolt \u2014 At the beginning of your end step, if a permanent left the battlefield under your control this turn, put a unity counter on this enchantment.\nCreatures you control get +1/+1 for each unity counter on this enchantment.", "type_line": "Enchantment", "mana_cost": "{3}{W}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Call for Unity", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["revolt", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["a permanent left the battlefield under your control this turn"]}, "body": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "unity", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, if a permanent left the battlefield under your control this turn, put a unity counter on this enchantment"}], "layer": null}, "raw": "revolt - at the beginning of your end step, if a permanent left the battlefield under your control this turn, put a unity counter on this enchantment"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1 for each unity counter on this enchantment"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Weapons Trainer", "oracle_text": "Other creatures you control get +1/+0 as long as you control an Equipment.", "type_line": "Creature \u2014 Human Soldier Ally", "mana_cost": "{R}{W}", "cmc": 2.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Weapons Trainer", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 0, "other"], "layer": null}, "raw": "other creatures you control get +1/+0 as long as you control an equipment"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Glorious Anthem", "oracle_text": "Creatures you control get +1/+1.", "type_line": "Enchantment", "mana_cost": "{1}{W}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Glorious Anthem", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Minthara, Merciless Soul", "oracle_text": "Minthara has ward {X}, where X is the number of experience counters you have.\nAt the beginning of your end step, if a permanent you controlled left the battlefield this turn, you get an experience counter.\nCreatures you control get +1/+0 for each experience counter you have.", "type_line": "Legendary Creature \u2014 Elf Cleric", "mana_cost": "{2}{W}{B}", "cmc": 4.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Minthara, Merciless Soul", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["~ has ward {x}, where x is the number of experience counters you have"], "layer": null}, "raw": "~ has ward {x}, where x is the number of experience counters you have"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if a permanent you controlled left the battlefield this turn, you get an experience counter"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, if a permanent you controlled left the battlefield this turn, you get an experience counter"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 0], "layer": null}, "raw": "creatures you control get +1/+0 for each experience counter you have"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestStaticAnthem_RiderAnthemsStayOff(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(condAnthemRows)))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		types []string
	}{
		{"Call for Unity", []string{"enchantment"}},
		{"Weapons Trainer", []string{"creature"}},
		{"Minthara, Merciless Soul", []string{"creature", "legendary"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := newFixtureGame(t)
			bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
			castPermanentFrom(t, gs, c, tc.name, tc.types)
			if got := [2]int{gs.PowerOf(bear), gs.ToughnessOf(bear)}; got != [2]int{2, 2} {
				t.Fatalf("%s pumped the bear to %v with its rider unmet / unmodelled", tc.name, got)
			}
		})
	}
	// Control: a plain anthem still applies.
	gs := newFixtureGame(t)
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	castPermanentFrom(t, gs, c, "Glorious Anthem", []string{"enchantment"})
	if gs.PowerOf(bear) != 3 {
		t.Fatalf("Glorious Anthem stopped working: bear power %d", gs.PowerOf(bear))
	}
}

func castPermanentFrom(t *testing.T, gs *GameState, c *astload.Corpus, name string, types []string) {
	t.Helper()
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("%s missing from fixture", name)
	}
	card := &Card{Name: name, AST: ast, Owner: 0, Types: types, BasePower: 2, BaseToughness: 2}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	gs.Seats[0].ManaPool = 20
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	DrainStack(gs)
	gs.InvalidateCharacteristicsCache()
}
