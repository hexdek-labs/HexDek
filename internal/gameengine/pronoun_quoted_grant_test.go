package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Create a <token>. It has '<ability>'." (pronoun_quoted_grant.go): the
// second sentence was a static nothing read, so the token came without
// the ability. Verbatim live rows, 4 seats, seat 0.
func pronounGrantGame(t *testing.T) (*GameState, *astload.Corpus) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(pronounGrantRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(19)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "precombat_main", "main"
	for _, s := range gs.Seats {
		s.Life = 40
	}
	return gs, c
}

func newTokens(gs *GameState, before int) []*Permanent {
	return append([]*Permanent(nil), gs.Seats[0].Battlefield[before:]...)
}

func TestPronounGrant_NestInvaderSpawnMana(t *testing.T) {
	gs, c := pronounGrantGame(t)
	ast, _ := c.Get("Nest Invader")
	before := len(gs.Seats[0].Battlefield)
	inv := addBattlefieldWithAST(gs, 0, "Nest Invader", 2, 2, ast, "creature", "eldrazi", "drone")
	FirePermanentETBTriggers(gs, inv)
	DrainStack(gs)
	var spawn *Permanent
	for _, p := range newTokens(gs, before) {
		if p != inv && p.IsToken() {
			spawn = p
		}
	}
	if spawn == nil {
		t.Fatalf("no Spawn token")
	}
	if spawn.Card.AST == nil {
		t.Fatalf("the Spawn token has no abilities")
	}
	idx := -1
	for i, ab := range spawn.Card.AST.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatalf("the Spawn token has no 'Sacrifice this token: Add {C}' ability")
	}
	pool := gs.Seats[0].ManaPool
	if err := ActivateAbility(gs, 0, spawn, idx, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if gs.Seats[0].ManaPool != pool+1 {
		t.Errorf("mana pool %d -> %d, want +1", pool, gs.Seats[0].ManaPool)
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p == spawn {
			t.Errorf("the Spawn token was not sacrificed")
		}
	}
}

func TestPronounGrant_GrowthSpasmSpell(t *testing.T) {
	// A spell: "Search your library for a basic land card, put it onto
	// the battlefield tapped, then shuffle. Create a 0/1 colorless Eldrazi
	// Spawn creature token. It has 'Sacrifice this token: Add {C}.'"
	gs, c := pronounGrantGame(t)
	ast, _ := c.Get("Growth Spasm")
	gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Forest", Owner: 0, Types: []string{"basic", "land", "forest"}})
	src := &Permanent{Card: &Card{Name: "Growth Spasm", AST: ast, Owner: 0, Types: []string{"sorcery"}}, Controller: 0, Owner: 0, Flags: map[string]int{}}
	eff := typedSpellBodyEffect(src.Card)
	if eff == nil {
		t.Fatalf("no spell body")
	}
	before := len(gs.Seats[0].Battlefield)
	gs.Stack = append(gs.Stack, &StackItem{ID: 6, Controller: 0, Card: src.Card, Source: src, Effect: eff, Kind: "spell"})
	DrainStack(gs)
	var spawn *Permanent
	for _, p := range newTokens(gs, before) {
		if p.IsToken() {
			spawn = p
		}
	}
	if spawn == nil {
		t.Fatalf("no Spawn token")
	}
	if spawn.Card.AST == nil {
		t.Fatalf("the spell's Spawn token has no abilities")
	}
	has := false
	for _, ab := range spawn.Card.AST.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && a.Cost.Sacrifice != nil {
			has = true
		}
	}
	if !has {
		t.Errorf("the spell's Spawn token has no sacrifice mana ability")
	}
}

const pronounGrantRows = `{"name": "Growth Spasm", "oracle_text": "Search your library for a basic land card, put it onto the battlefield tapped, then shuffle. Create a 0/1 colorless Eldrazi Spawn creature token. It has \"Sacrifice this token: Add {C}.\"", "type_line": "Sorcery", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Growth Spasm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "basic_land_card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}], "layer": null}, "raw": "search your library for a basic land card, put it onto the battlefield tapped, then shuffle"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [0, 1], "types": ["colorless", "eldrazi", "spawn"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create a 0/1 colorless eldrazi spawn creature token"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_quoted_grant", "args": ["sacrifice this token: add {c}", {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "sacrifice this token: add {c}"}, {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "it has \"sacrifice this token: add {c}.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Llanowar Mentor", "oracle_text": "{G}, {T}, Discard a card: Create a 1/1 green Elf Druid creature token named Llanowar Elves. It has \"{T}: Add {G}.\"", "type_line": "Creature — Elf Spellshaper", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Llanowar Mentor", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": 1, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create a 1/1 green elf druid creature token named llanowar elves"], "layer": null}, "timing_restriction": null, "raw": "{g}, {t}, discard a card: create a 1/1 green elf druid creature token named llanowar elves"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_quoted_grant", "args": ["{t}: add {g}", {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}"}, {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "it has \"{t}: add {g}.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Make Mischief", "oracle_text": "Make Mischief deals 1 damage to any target. Create a 1/1 red Devil creature token. It has \"When this token dies, it deals 1 damage to any target.\"", "type_line": "Sorcery", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Make Mischief", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 1 damage to any target"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["red", "devil"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create a 1/1 red devil creature token"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_quoted_grant", "args": ["when this token dies, it deals 1 damage to any target", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this token dies, it deals 1 damage to any target"}, {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "it has \"when this token dies, it deals 1 damage to any target.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Nest Invader", "oracle_text": "When this creature enters, create a 0/1 colorless Eldrazi Spawn creature token. It has \"Sacrifice this token: Add {C}.\"", "type_line": "Creature — Eldrazi Drone", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Nest Invader", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [0, 1], "types": ["colorless", "eldrazi", "spawn"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, create a 0/1 colorless eldrazi spawn creature token"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_quoted_grant", "args": ["sacrifice this token: add {c}", {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "sacrifice this token: add {c}"}, {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "it has \"sacrifice this token: add {c}.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
