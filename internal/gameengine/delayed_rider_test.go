package gameengine

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Create a 3/1 Vampire token … Sacrifice it at the beginning of the next
// end step." The exporter splits the sentence into the action ("sacrifice
// it") and a separate delayed_trigger marker ("at the beginning of the next
// end step"). The action ran at once and the marker registered an empty
// delayed trigger: the token died on arrival. 4 seats; verbatim prod rows.

func delayedRiderCast(t *testing.T, name string) *GameState {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(delayedRiderRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(17)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	card := &Card{Name: name, AST: ast, Owner: 0, Types: []string{"sorcery"}, CMC: 4}
	gs.Seats[0].Hand = []*Card{card}
	AddMana(gs, gs.Seats[0], "any", 4, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	DrainStack(gs)
	return gs
}

func delayedRiderTokens(gs *GameState) int {
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			n++
		}
	}
	return n
}

func TestDelayedRider_TokenLeavesAtTheNextEndStep(t *testing.T) {
	for _, name := range []string{"Hungry for More", "Elemental Appeal", "Tidal Wave"} {
		t.Run(name, func(t *testing.T) {
			gs := delayedRiderCast(t, name)
			if n := delayedRiderTokens(gs); n != 1 {
				t.Fatalf("%s: %d tokens after it resolved, want 1 (it must stay until the end step)", name, n)
			}
			FireDelayedTriggers(gs, "ending", "end")
			DrainStack(gs)
			if n := delayedRiderTokens(gs); n != 0 {
				t.Errorf("%s: %d tokens after the end step, want 0", name, n)
			}
		})
	}
}

// Activated abilities: the first sentence is the ability's effect and the
// action is its continuation. Chandra's two tokens are exiled together;
// Balduvian Dead's token is sacrificed; Rocket Launcher and Wine of Blood
// and Iron go at the end step, not on activation.
func TestDelayedRider_ActivatedAbilities(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(delayedRiderRows)))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name       string
		types      []string
		mana       int
		tokens     int  // tokens right after activation
		selfLeaves bool // the source leaves at the end step
	}{
		{"Chandra, Flamecaller", []string{"legendary", "planeswalker"}, 0, 2, false},
		{"Balduvian Dead", []string{"creature", "zombie"}, 3, 1, false},
		{"Rocket Launcher", []string{"artifact"}, 2, 0, true},
		{"Wine of Blood and Iron", []string{"artifact"}, 4, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ast, _ := c.Get(tc.name)
			gs := NewGameState(4, rand.New(rand.NewSource(19)), nil)
			gs.Turn, gs.Active = 5, 0
			gs.Phase, gs.Step = "main", "precombat_main"
			src := addBattlefieldWithAST(gs, 0, tc.name, 2, 2, ast, tc.types...)
			src.Counters["loyalty"] = 4
			addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
			gs.Seats[0].Graveyard = []*Card{{Name: "Dead Bear", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2}}
			gs.Seats[0].ManaPool = tc.mana
			done := make(chan struct{})
			go func() {
				defer close(done)
				if err := ActivateAbility(gs, 0, src, 0, nil); err != nil {
					t.Errorf("activate: %v", err)
					return
				}
				DrainStack(gs)
			}()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				t.Fatal("activation did not finish in 10s")
			}
			if n := delayedRiderTokens(gs); n != tc.tokens {
				t.Fatalf("%d tokens after activation, want %d", n, tc.tokens)
			}
			if !permOnBattlefield(gs, src) {
				t.Fatalf("%s left the battlefield on activation, want at the end step", tc.name)
			}
			FireDelayedTriggers(gs, "ending", "end")
			DrainStack(gs)
			if n := delayedRiderTokens(gs); n != 0 {
				t.Errorf("%d tokens after the end step, want 0", n)
			}
			if got := permOnBattlefield(gs, src); got == tc.selfLeaves {
				t.Errorf("%s on the battlefield after the end step = %v, want %v", tc.name, got, !tc.selfLeaves)
			}
		})
	}
}

const delayedRiderRows = `
{"name": "Hungry for More", "oracle_text": "Create a 3/1 black and red Vampire creature token with trample, lifelink, and haste. Sacrifice it at the beginning of the next end step.\nFlashback {1}{B}{R} (You may cast this card from your graveyard for its flashback cost. Then exile it.)", "type_line": "Sorcery", "mana_cost": "{B}{R}", "cmc": 2.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Hungry for More", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [3, 1], "types": ["vampire"], "color": ["B", "R"], "keywords": ["trample"], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create a 3/1 black and red vampire creature token with trample, lifelink, and haste"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}], "layer": null}, "raw": "sacrifice it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}, {"__ast_type__": "Keyword", "name": "flashback", "args": ["{1}{b}{r}"], "raw": "flashback {1}{b}{r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Elemental Appeal", "oracle_text": "Kicker {5} (You may pay an additional {5} as you cast this spell.)\nCreate a 7/1 red Elemental creature token with trample and haste. Exile it at the beginning of the next end step. If this spell was kicked, that creature gets +7/+0 until end of turn.", "type_line": "Sorcery", "mana_cost": "{R}{R}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Elemental Appeal", "abilities": [{"__ast_type__": "Keyword", "name": "kicker", "args": ["{5}"], "raw": "kicker {5}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [7, 1], "types": ["elemental"], "color": ["R"], "keywords": ["trample"], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create a 7/1 red elemental creature token with trample and haste"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_mode_check", "args": ["kicked"], "layer": null}, "that creature gets +7/+0 until end of turn"], "layer": null}, "raw": "if this spell was kicked, that creature gets +7/+0 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tidal Wave", "oracle_text": "Create a 5/5 blue Wall creature token with defender. Sacrifice it at the beginning of the next end step.", "type_line": "Instant", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Tidal Wave", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [5, 5], "types": ["wall"], "color": ["U"], "keywords": ["defender"], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create a 5/5 blue wall creature token with defender"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}], "layer": null}, "raw": "sacrifice it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Chandra, Flamecaller", "oracle_text": "+1: Create two 3/1 red Elemental creature tokens with haste. Exile them at the beginning of the next end step.\n0: Discard all the cards in your hand, then draw that many cards plus one.\n−X: Chandra deals X damage to each creature.", "type_line": "Legendary Planeswalker — Chandra", "mana_cost": "{4}{R}{R}", "cmc": 6.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Chandra, Flamecaller", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 2, "pt": [3, 1], "types": ["elemental"], "color": ["R"], "keywords": ["haste"], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "+1: create two 3/1 red elemental creature tokens with haste"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile them"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["0"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["discard all the cards in your hand, then draw that many cards plus one"], "layer": null}, "timing_restriction": null, "raw": "0: discard all the cards in your hand, then draw that many cards plus one"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−x"]}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": "x", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "−x: ~ deals x damage to each creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Balduvian Dead", "oracle_text": "{2}{R}, Exile a creature card from your graveyard: Create a 3/1 black and red Graveborn creature token with haste. Sacrifice it at the beginning of the next end step.", "type_line": "Creature — Zombie", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Balduvian Dead", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["exile a creature card from your graveyard"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [3, 1], "types": ["graveborn"], "color": ["B", "R"], "keywords": ["haste"], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{2}{r}, exile a creature card from your graveyard: create a 3/1 black and red graveborn creature token with haste"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}], "layer": null}, "raw": "sacrifice it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rocket Launcher", "oracle_text": "{2}: This artifact deals 1 damage to any target. Destroy this artifact at the beginning of the next end step. Activate only if you've controlled this artifact continuously since the beginning of your most recent turn.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Rocket Launcher", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{2}: this artifact deals 1 damage to any target"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy this artifact"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "activation_restriction", "args": ["activate only if you've controlled this artifact continuously since the beginning of your most recent turn"], "layer": null}, "raw": "activate only if you've controlled this artifact continuously since the beginning of your most recent turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wine of Blood and Iron", "oracle_text": "{4}: Target creature gets +X/+0 until end of turn, where X is its power. Sacrifice this artifact at the beginning of the next end step.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Wine of Blood and Iron", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{4}", "generic": 4, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 0, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{4}: target creature gets +x/+0 until end of turn, where x is its power"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}], "layer": null}, "raw": "sacrifice this artifact"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
