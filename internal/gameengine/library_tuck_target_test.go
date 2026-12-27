package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Put target creature on top of its owner's library" (Time Ebb, Griptide,
// Repel), "... on the bottom ..." (Condemn, Banishing Stroke) and ~60 more
// exported their target as Filter{base: self}: the spell tucked nothing
// and resolved silently (lane 28 corpus probe). 4 seats; rows are
// verbatim prod ast_dataset.jsonl.

func libraryTuckTargetCast(t *testing.T, name string, types []string, setup func(gs *GameState)) *GameState {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(libraryTuckTargetRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(11)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
	}
	if setup != nil {
		setup(gs)
	}
	card := &Card{Name: name, AST: ast, Owner: 0, Types: types, CMC: 2}
	gs.Seats[0].Hand = []*Card{card}
	AddMana(gs, gs.Seats[0], "any", 5, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	DrainStack(gs)
	return gs
}

func TestLibraryTuckTarget_TimeEbbPutsTheCreatureOnTop(t *testing.T) {
	var bear *Permanent
	gs := libraryTuckTargetCast(t, "Time Ebb", []string{"sorcery"}, func(gs *GameState) {
		bear = addBattlefield(gs, 2, "Grizzly Bears", 2, 2, "creature")
	})
	if permOnBattlefield(gs, bear) {
		t.Fatal("Time Ebb left the creature on the battlefield")
	}
	lib := gs.Seats[2].Library
	if len(lib) == 0 || lib[0] != bear.Card {
		t.Errorf("the creature is not on top of its owner's library")
	}
}

func TestLibraryTuckTarget_BanishingStrokePutsItOnTheBottom(t *testing.T) {
	var relic *Permanent
	gs := libraryTuckTargetCast(t, "Banishing Stroke", []string{"instant"}, func(gs *GameState) {
		relic = addBattlefield(gs, 3, "Opp Relic", 0, 0, "artifact")
	})
	if permOnBattlefield(gs, relic) {
		t.Fatal("Banishing Stroke left the artifact on the battlefield")
	}
	lib := gs.Seats[3].Library
	if len(lib) == 0 || lib[len(lib)-1] != relic.Card {
		t.Errorf("the artifact is not on the bottom of its owner's library")
	}
}

func TestLibraryTuckTarget_CondemnTakesOnlyAnAttackingCreature(t *testing.T) {
	var idle, attacker *Permanent
	gs := libraryTuckTargetCast(t, "Condemn", []string{"instant"}, func(gs *GameState) {
		idle = addBattlefield(gs, 1, "Craw Wurm", 6, 4, "creature")
		attacker = addBattlefield(gs, 2, "Grizzly Bears", 2, 2, "creature")
		setPermFlag(attacker, flagAttacking, true)
		SetAttackerDefender(attacker, 0)
	})
	if !permOnBattlefield(gs, idle) {
		t.Errorf("Condemn took a creature that wasn't attacking")
	}
	if permOnBattlefield(gs, attacker) {
		t.Errorf("Condemn left the attacking creature on the battlefield")
	}
}

const libraryTuckTargetRows = `
{"name": "Time Ebb", "oracle_text": "Put target creature on top of its owner's library.", "type_line": "Sorcery", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Time Ebb", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "top_of_library"}], "layer": null}, "raw": "put target creature on top of its owner's library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Condemn", "oracle_text": "Put target attacking creature on the bottom of its owner's library. Its controller gains life equal to its toughness.", "type_line": "Instant", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Condemn", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "bottom_of_library"}], "layer": null}, "raw": "put target attacking creature on the bottom of its owner's library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "its controller gains life equal to its toughness"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Nightscape Apprentice", "oracle_text": "{U}, {T}: Put target creature you control on top of its owner's library.\n{R}, {T}: Target creature gains first strike until end of turn.", "type_line": "Creature — Zombie Wizard", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Nightscape Apprentice", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "top_of_library"}, "timing_restriction": null, "raw": "{u}, {t}: put target creature you control on top of its owner's library"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "first strike", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{r}, {t}: target creature gains first strike until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Vanishment", "oracle_text": "Put target nonland permanent on top of its owner's library.\nMiracle {U} (You may cast this card for its miracle cost when you draw it if it's the first card you drew this turn.)", "type_line": "Instant", "mana_cost": "{4}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Vanishment", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "top_of_library"}], "layer": null}, "raw": "put target nonland permanent on top of its owner's library"}, {"__ast_type__": "Keyword", "name": "miracle", "args": ["{u}"], "raw": "miracle {u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Banishing Stroke", "oracle_text": "Put target artifact, creature, or enchantment on the bottom of its owner's library.\nMiracle {W} (You may cast this card for its miracle cost when you draw it if it's the first card you drew this turn.)", "type_line": "Instant", "mana_cost": "{5}{W}", "cmc": 6.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Banishing Stroke", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "bottom_of_library"}], "layer": null}, "raw": "put target artifact, creature, or enchantment on the bottom of its owner's library"}, {"__ast_type__": "Keyword", "name": "miracle", "args": ["{w}"], "raw": "miracle {w}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
