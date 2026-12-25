package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1468: a creature's own "can't attack [or block] unless <game-state
// condition>", "can't block creatures with <X>" and "creatures with power
// less than this creature's power can't block it" were read by nothing.
// Rows are verbatim prod ast_dataset.jsonl entries.
const combatGateRows = `
{"name": "Spitfire Handler", "oracle_text": "This creature can't block creatures with power greater than this creature's power.\n{R}: This creature gets +1/+0 until end of turn.", "type_line": "Creature — Goblin", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Spitfire Handler", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["cant_block"], "layer": null}, "raw": "this creature can't block creatures with power greater than this creature's power"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{r}: this creature gets +1/+0 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wandering Wolf", "oracle_text": "Creatures with power less than this creature's power can't block it.", "type_line": "Creature — Wolf", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Wandering Wolf", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["creatures with power less than"], "layer": null}, "raw": "creatures with power less than this creature's power can't block it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Cyclops Tyrant", "oracle_text": "Intimidate (This creature can't be blocked except by artifact creatures and/or creatures that share a color with it.)\nThis creature can't block creatures with power 2 or less.", "type_line": "Creature — Cyclops", "mana_cost": "{5}{R}", "cmc": 6.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Cyclops Tyrant", "abilities": [{"__ast_type__": "Keyword", "name": "intimidate", "args": [], "raw": "intimidate"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["cant_block"], "layer": null}, "raw": "this creature can't block creatures with power 2 or less"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Zurgo Bellstriker", "oracle_text": "Zurgo can't block creatures with power 2 or greater.\nDash {1}{R} (You may cast this spell for its dash cost. If you do, it gains haste, and it's returned from the battlefield to its owner's hand at the beginning of the next end step.)", "type_line": "Legendary Creature — Orc Warrior", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Zurgo Bellstriker", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["zurgo can't block creatures with power 2 or greater"], "layer": null}], "layer": null}, "raw": "zurgo can't block creatures with power 2 or greater"}, {"__ast_type__": "Keyword", "name": "dash", "args": ["{1}{r}"], "raw": "dash {1}{r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rhonas the Indomitable", "oracle_text": "Deathtouch, indestructible\nRhonas can't attack or block unless you control another creature with power 4 or greater.\n{2}{G}: Another target creature gets +2/+0 and gains trample until end of turn.", "type_line": "Legendary Creature — God", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Rhonas the Indomitable", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Keyword", "name": "indestructible", "args": [], "raw": "indestructible"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["rhonas can't attack or block unless you control another creature with power 4 or greater"], "layer": null}], "layer": null}, "raw": "rhonas can't attack or block unless you control another creature with power 4 or greater"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["another target creature gets +2/+0 and gains trample until end of turn"], "layer": null}, "timing_restriction": null, "raw": "{2}{g}: another target creature gets +2/+0 and gains trample until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Steelclad Serpent", "oracle_text": "This creature can't attack unless you control another artifact.", "type_line": "Artifact Creature — Serpent", "mana_cost": "{5}{U}", "cmc": 6.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Steelclad Serpent", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["conditional_attack", "this creature can't attack unless"], "layer": null}, "raw": "this creature can't attack unless you control another artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mogg Toady", "oracle_text": "This creature can't attack unless you control more creatures than defending player.\nThis creature can't block unless you control more creatures than attacking player.", "type_line": "Creature — Goblin", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Mogg Toady", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["conditional_attack", "this creature can't attack unless"], "layer": null}, "raw": "this creature can't attack unless you control more creatures than defending player"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["cant_block"], "layer": null}, "raw": "this creature can't block unless you control more creatures than attacking player"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Goblin Cohort", "oracle_text": "This creature can't attack unless you've cast a creature spell this turn.", "type_line": "Creature — Goblin Warrior", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Goblin Cohort", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["conditional_attack", "this creature can't attack unless"], "layer": null}, "raw": "this creature can't attack unless you've cast a creature spell this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Bontu the Glorified", "oracle_text": "Menace, indestructible\nBontu can't attack or block unless a creature died under your control this turn.\n{1}{B}, Sacrifice another creature: Scry 1. Each opponent loses 1 life and you gain 1 life.", "type_line": "Legendary Creature — God", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Bontu the Glorified", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Keyword", "name": "indestructible", "args": [], "raw": "indestructible"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["bontu can't attack or block unless a creature died under your control this turn"], "layer": null}], "layer": null}, "raw": "bontu can't attack or block unless a creature died under your control this turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "another", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Scry", "kind": "scry", "count": 1}, "timing_restriction": null, "raw": "{1}{b}, sacrifice another creature: scry 1"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}], "layer": null}, "raw": "each opponent loses 1 life and you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kefnet the Mindful", "oracle_text": "Flying, indestructible\nKefnet can't attack or block unless you have seven or more cards in hand.\n{3}{U}: Draw a card, then you may return a land you control to its owner's hand.", "type_line": "Legendary Creature — God", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Kefnet the Mindful", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "indestructible", "args": [], "raw": "indestructible"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["kefnet can't attack or block unless you have seven or more cards in hand"], "layer": null}], "layer": null}, "raw": "kefnet can't attack or block unless you have seven or more cards in hand"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["draw a card, then you may return a land you control to its owner's hand"], "layer": null}, "timing_restriction": null, "raw": "{3}{u}: draw a card, then you may return a land you control to its owner's hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Bast, Panther Goddess", "oracle_text": "Reach, trample, indestructible\nBast can't attack or block unless you control three or more creatures.\nWhenever you attack, target attacking creature gets +X/+X until end of turn, where X is the number of creatures you control.", "type_line": "Legendary Creature — Cat God", "mana_cost": "{2}{G}{W}", "cmc": 4.0, "colors": ["G", "W"], "ast": {"__ast_type__": "CardAST", "name": "Bast, Panther Goddess", "abilities": [{"__ast_type__": "Keyword", "name": "reach", "args": [], "raw": "reach"}, {"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Keyword", "name": "indestructible", "args": [], "raw": "indestructible"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["~ can't attack or block unless you control three or more creatures"], "layer": null}, "raw": "~ can't attack or block unless you control three or more creatures"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target attacking creature gets +x/+x until end of turn, where x is the number of creatures you control"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you attack, target attacking creature gets +x/+x until end of turn, where x is the number of creatures you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Okk", "oracle_text": "This creature can't attack unless a creature with greater power also attacks.\nThis creature can't block unless a creature with greater power also blocks.", "type_line": "Creature — Goblin", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Okk", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["conditional_attack", "this creature can't attack unless"], "layer": null}, "raw": "this creature can't attack unless a creature with greater power also attacks"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["cant_block"], "layer": null}, "raw": "this creature can't block unless a creature with greater power also blocks"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Chained Throatseeker", "oracle_text": "Infect (This creature deals damage to creatures in the form of -1/-1 counters and to players in the form of poison counters.)\nThis creature can't attack unless defending player is poisoned.", "type_line": "Creature — Phyrexian Horror", "mana_cost": "{5}{U}", "cmc": 6.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Chained Throatseeker", "abilities": [{"__ast_type__": "Keyword", "name": "infect", "args": [], "raw": "infect"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["conditional_attack", "this creature can't attack unless"], "layer": null}, "raw": "this creature can't attack unless defending player is poisoned"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Crown-Hunter Hireling", "oracle_text": "When this creature enters, you become the monarch.\nThis creature can't attack unless defending player is the monarch.", "type_line": "Creature — Ogre Mercenary", "mana_cost": "{4}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Crown-Hunter Hireling", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "become_monarch_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you become the monarch"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["conditional_attack", "this creature can't attack unless"], "layer": null}, "raw": "this creature can't attack unless defending player is the monarch"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func combatGateAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(combatGateRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func combatGateGame(t *testing.T, seats int) *GameState {
	t.Helper()
	gs := NewGameState(seats, rand.New(rand.NewSource(31)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "combat", "declare_attackers"
	return gs
}

func TestCombatGate_RhonasNeedsAnotherPower4(t *testing.T) {
	gs := combatGateGame(t, 2)
	rh := addBattlefieldWithAST(gs, 0, "Rhonas the Indomitable", 5, 5, combatGateAST(t, "Rhonas the Indomitable"), "creature", "god", "legendary")
	atk := addBattlefield(gs, 1, "Their Bear", 2, 2, "creature", "bear")
	if canAttackGS(gs, rh) {
		t.Fatal("Rhonas can attack with no other creature with power 4 or greater")
	}
	if CanBlockGS(gs, atk, rh) {
		t.Fatal("Rhonas can block with no other creature with power 4 or greater")
	}
	addBattlefield(gs, 0, "Small Elf", 1, 1, "creature", "elf")
	if canAttackGS(gs, rh) {
		t.Fatal("a 1/1 enabled Rhonas")
	}
	addBattlefield(gs, 0, "Big Beast", 4, 4, "creature", "beast")
	if !canAttackGS(gs, rh) || !CanBlockGS(gs, atk, rh) {
		t.Fatal("Rhonas still can't attack/block with another 4-power creature")
	}
}

func TestCombatGate_SteelcladSerpentAnotherArtifact(t *testing.T) {
	gs := combatGateGame(t, 2)
	s := addBattlefieldWithAST(gs, 0, "Steelclad Serpent", 4, 5, combatGateAST(t, "Steelclad Serpent"), "artifact", "creature", "serpent")
	if canAttackGS(gs, s) {
		t.Fatal("Steelclad Serpent can attack without another artifact (it is one itself)")
	}
	addBattlefield(gs, 0, "Sol Ring", 0, 0, "artifact")
	if !canAttackGS(gs, s) {
		t.Fatal("Steelclad Serpent can't attack with another artifact")
	}
}

func TestCombatGate_MoggToadyMoreCreaturesThanDefender(t *testing.T) {
	gs := combatGateGame(t, 3)
	toady := addBattlefieldWithAST(gs, 0, "Mogg Toady", 2, 2, combatGateAST(t, "Mogg Toady"), "creature", "goblin")
	addBattlefield(gs, 0, "Goblin A", 1, 1, "creature", "goblin")
	// Seat 1 has 3 creatures (more than our 2), seat 2 has 1.
	for i := 0; i < 3; i++ {
		addBattlefield(gs, 1, "Wall", 0, 4, "creature", "wall")
	}
	addBattlefield(gs, 2, "Lonely Bear", 2, 2, "creature", "bear")
	got := filterAttackUnlessDefenders(gs, toady, []int{1, 2})
	if len(got) != 1 || got[0] != 2 {
		t.Fatalf("Mogg Toady may attack %v, want only seat 2", got)
	}
}

func TestCombatGate_GoblinCohortCreatureSpellThisTurn(t *testing.T) {
	gs := combatGateGame(t, 2)
	gc := addBattlefieldWithAST(gs, 0, "Goblin Cohort", 2, 2, combatGateAST(t, "Goblin Cohort"), "creature", "goblin")
	gs.Seats[0].Turn.Casts = append(gs.Seats[0].Turn.Casts, CastRecord{CardName: "Opt", Types: []string{"instant"}})
	if canAttackGS(gs, gc) {
		t.Fatal("Goblin Cohort can attack after only an instant")
	}
	gs.Seats[0].Turn.Casts = append(gs.Seats[0].Turn.Casts, CastRecord{CardName: "Bear", Types: []string{"creature"}})
	if !canAttackGS(gs, gc) {
		t.Fatal("Goblin Cohort can't attack after a creature spell")
	}
}

func TestCombatGate_DefendingPlayerStates(t *testing.T) {
	gs := combatGateGame(t, 3)
	ct := addBattlefieldWithAST(gs, 0, "Chained Throatseeker", 5, 5, combatGateAST(t, "Chained Throatseeker"), "creature", "horror")
	ch := addBattlefieldWithAST(gs, 0, "Crown-Hunter Hireling", 4, 4, combatGateAST(t, "Crown-Hunter Hireling"), "creature", "ogre")
	gs.Seats[2].PoisonCounters = 1
	if got := filterAttackUnlessDefenders(gs, ct, []int{1, 2}); len(got) != 1 || got[0] != 2 {
		t.Fatalf("Chained Throatseeker may attack %v, want only the poisoned seat 2", got)
	}
	if canAttackGS(gs, ch) {
		t.Fatal("Crown-Hunter Hireling can attack with no monarch")
	}
}

func TestCombatGate_KefnetBontuBastHandDeathsCount(t *testing.T) {
	gs := combatGateGame(t, 2)
	kef := addBattlefieldWithAST(gs, 0, "Kefnet the Mindful", 5, 5, combatGateAST(t, "Kefnet the Mindful"), "creature", "god", "legendary")
	bon := addBattlefieldWithAST(gs, 0, "Bontu the Glorified", 4, 6, combatGateAST(t, "Bontu the Glorified"), "creature", "god", "legendary")
	bast := addBattlefieldWithAST(gs, 0, "Bast, Panther Goddess", 4, 4, combatGateAST(t, "Bast, Panther Goddess"), "creature", "god", "legendary")
	if canAttackGS(gs, kef) || canAttackGS(gs, bon) {
		t.Fatal("Kefnet / Bontu attack with their conditions unmet")
	}
	// Bast + Kefnet + Bontu = three creatures.
	if !canAttackGS(gs, bast) {
		t.Fatal("Bast can't attack while you control three creatures")
	}
	for i := 0; i < 7; i++ {
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, &Card{Name: "Card", Owner: 0})
	}
	gs.Seats[0].Turn.CreaturesDied = 1
	if !canAttackGS(gs, kef) || !canAttackGS(gs, bon) {
		t.Fatal("Kefnet (7 cards) / Bontu (a creature died) still can't attack")
	}
}

func TestCombatGate_CantBlockCreaturesWithPower(t *testing.T) {
	gs := combatGateGame(t, 2)
	zurgo := addBattlefieldWithAST(gs, 1, "Zurgo Bellstriker", 2, 2, combatGateAST(t, "Zurgo Bellstriker"), "creature", "orc", "legendary")
	cyc := addBattlefieldWithAST(gs, 1, "Cyclops Tyrant", 3, 4, combatGateAST(t, "Cyclops Tyrant"), "creature", "cyclops")
	sh := addBattlefieldWithAST(gs, 1, "Spitfire Handler", 1, 1, combatGateAST(t, "Spitfire Handler"), "creature", "goblin")
	big := addBattlefield(gs, 0, "Big", 3, 3, "creature", "beast")
	small := addBattlefield(gs, 0, "Small", 1, 1, "creature", "elf")
	if CanBlockGS(gs, big, zurgo) || !CanBlockGS(gs, small, zurgo) {
		t.Fatal("Zurgo: can't block power 2 or greater, can block a 1/1")
	}
	if CanBlockGS(gs, small, cyc) || !CanBlockGS(gs, big, cyc) {
		t.Fatal("Cyclops Tyrant: can't block power 2 or less, can block a 3/3")
	}
	if CanBlockGS(gs, big, sh) || !CanBlockGS(gs, small, sh) {
		t.Fatal("Spitfire Handler: can't block greater power, can block equal power")
	}
}

func TestCombatGate_WanderingWolfSmallerCreaturesCantBlock(t *testing.T) {
	gs := combatGateGame(t, 2)
	wolf := addBattlefieldWithAST(gs, 0, "Wandering Wolf", 2, 1, combatGateAST(t, "Wandering Wolf"), "creature", "wolf")
	if CanBlockGS(gs, wolf, addBattlefield(gs, 1, "Tiny", 1, 1, "creature", "elf")) {
		t.Fatal("a 1-power creature blocked Wandering Wolf (power 2)")
	}
	if !CanBlockGS(gs, wolf, addBattlefield(gs, 1, "Peer", 2, 2, "creature", "elf")) {
		t.Fatal("an equal-power creature can't block Wandering Wolf")
	}
}

func TestCombatGate_UnparsedCompanionGateStaysOff(t *testing.T) {
	gs := combatGateGame(t, 2)
	okk := addBattlefieldWithAST(gs, 0, "Okk", 4, 4, combatGateAST(t, "Okk"), "creature", "goblin")
	if !canAttackGS(gs, okk) {
		t.Fatal("Okk's companion gate isn't modelled; it must stay off rather than lock Okk out")
	}
}
