package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// type_change nodes hold a whole clause (type_change_text.go). Verbatim
// live 2026-12-29 rows, 4 seats. Goldspan Dragon's attack trigger makes
// its Treasure, and no clause is ever added to a card's type list as a junk "type" (Master
// of Cruelties appended "and isn't blocked, that player's life total
// becomes 1" to its own types on every attack).
func typeChangeSetup(t *testing.T, name string, types ...string) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(typeChangeRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(23)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	p := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 0, Types: append([]string{}, types...), BasePower: 1, BaseToughness: 1},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	return gs, p
}

func typeChangeEffect(t *testing.T, p *Permanent) gameast.Effect {
	t.Helper()
	for _, ab := range p.Card.AST.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			if me, ok := a.Effect.(*gameast.ModificationEffect); ok && me.ModKind == "type_change" {
				return a.Effect
			}
		case *gameast.Activated:
			if me, ok := a.Effect.(*gameast.ModificationEffect); ok && me.ModKind == "type_change" {
				return a.Effect
			}
		}
	}
	t.Fatalf("%s has no type_change effect", p.Card.Name)
	return nil
}

func TestTypeChangeText_GoldspanMakesATreasure(t *testing.T) {
	gs, dragon := typeChangeSetup(t, "Goldspan Dragon", "creature", "dragon")
	before := len(gs.Seats[0].Battlefield)
	ResolveEffect(gs, dragon, typeChangeEffect(t, dragon))
	if len(gs.Seats[0].Battlefield) != before+1 {
		t.Errorf("Goldspan Dragon's attack trigger made %d permanents, want a Treasure", len(gs.Seats[0].Battlefield)-before)
	}
	for _, typ := range dragon.Card.Types {
		if strings.Contains(typ, " ") {
			t.Errorf("junk type %q added to Goldspan Dragon", typ)
		}
	}
}

func TestTypeChangeText_NoJunkType(t *testing.T) {
	gs, master := typeChangeSetup(t, "Master of Cruelties", "creature", "demon")
	ResolveEffect(gs, master, typeChangeEffect(t, master))
	for _, typ := range master.Card.Types {
		if strings.Contains(typ, " ") {
			t.Errorf("junk type %q added to Master of Cruelties", typ)
		}
	}
}

const typeChangeRows = `{"name": "Warden of the First Tree", "oracle_text": "{1}{W/B}: This creature becomes a Human Warrior with base power and toughness 3/3.\n{2}{W/B}{W/B}: If this creature is a Warrior, it becomes a Human Spirit Warrior with trample and lifelink.\n{3}{W/B}{W/B}{W/B}: If this creature is a Spirit, put five +1/+1 counters on it.", "type_line": "Creature — Human", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Warden of the First Tree", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w/b}", "generic": 0, "color": ["W", "B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "type_change", "args": ["this creature becomes a human warrior with base power and toughness 3/3"], "layer": null}, "timing_restriction": null, "raw": "{1}{w/b}: this creature becomes a human warrior with base power and toughness 3/3"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w/b}", "generic": 0, "color": ["W", "B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w/b}", "generic": 0, "color": ["W", "B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if this creature is a warrior, it becomes a human spirit warrior with trample and lifelink"], "layer": null}, "timing_restriction": null, "raw": "{2}{w/b}{w/b}: if this creature is a warrior, it becomes a human spirit warrior with trample and lifelink"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w/b}", "generic": 0, "color": ["W", "B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w/b}", "generic": 0, "color": ["W", "B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w/b}", "generic": 0, "color": ["W", "B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["this creature is a spirit"]}, "body": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 5, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "timing_restriction": null, "raw": "{3}{w/b}{w/b}{w/b}: if this creature is a spirit, put five +1/+1 counters on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Beorn the Fierce", "oracle_text": "Trample\nOther Bears you control get +2/+2.\nAt the beginning of combat on your turn, put a trample counter on up to one target creature you control. It becomes a Bear in addition to its other types. Then if you control three or more Bears, draw two cards.", "type_line": "Legendary Creature — Bear Shapeshifter Warrior", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Beorn the Fierce", "abilities": [{"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "other_yours_anthem", "args": [2, 2], "layer": null}, "raw": "other bears you control get +2/+2"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "combat_start_yours", "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "trample", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of combat on your turn, put a trample counter on up to one target creature you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "type_change", "args": ["it becomes a bear in addition to its other types"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["you control three or more bears"]}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}]}], "layer": null}, "raw": "it becomes a bear in addition to its other types. then if you control three or more bears, draw two cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Goldspan Dragon", "oracle_text": "Flying, haste\nWhenever this creature attacks or becomes the target of a spell, create a Treasure token.\nTreasures you control have \"{T}, Sacrifice this artifact: Add two mana of any one color.\"", "type_line": "Creature — Dragon", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Goldspan Dragon", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "type_change", "args": ["or becomes the target of a spell, create a treasure token"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks or becomes the target of a spell, create a treasure token"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["treasures you control have \"{t}, sacrifice this artifact: add two mana of any one color.\""], "layer": null}, "raw": "treasures you control have \"{t}, sacrifice this artifact: add two mana of any one color.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Master of Cruelties", "oracle_text": "First strike, deathtouch\nThis creature can only attack alone.\nWhenever this creature attacks a player and isn't blocked, that player's life total becomes 1. This creature assigns no combat damage this combat.", "type_line": "Creature — Demon", "mana_cost": "{3}{B}{R}", "cmc": 5.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Master of Cruelties", "abilities": [{"__ast_type__": "Keyword", "name": "first strike", "args": [], "raw": "first strike"}, {"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "master_cruelties_pair", "args": [], "layer": null}, "raw": "this creature can only attack alone"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "type_change", "args": ["and isn't blocked, that player's life total becomes 1"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks a player and isn't blocked, that player's life total becomes 1"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "master_cruelties_pair", "args": [], "layer": null}, "raw": "this creature assigns no combat damage this combat"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["master_of_cruelties_attack_alone"], "layer": null}, "raw": "<yield:per-card:master_of_cruelties_attack_alone>"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack_player_unblocked", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "UnknownEffect", "kind": "unknown", "raw_text": "<per-card:master_of_cruelties_set_life_to_1>"}, "intervening_if": null, "timing_restriction": null, "raw": "<yield:per-card:master_of_cruelties_set_life_to_1>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["master_of_cruelties_no_combat_damage"], "layer": null}, "raw": "<yield:per-card:master_of_cruelties_no_combat_damage>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
