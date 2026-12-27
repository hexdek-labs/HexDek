package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "At the beginning of each end step, each opponent loses life equal to
// the life that player lost this turn" (Archfiend of Despair, Wound
// Reflection, Warlock Class). Each opponent's own loss this turn is the
// amount. 4 seats; verbatim prod rows; seats 1-3 lost 3, 0 and 5.

func TestLifeLostThisTurn_EachOpponentLosesItsOwnLossAgain(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(lifeLostThisTurnRows)))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Archfiend of Despair", "Wound Reflection", "Warlock Class"} {
		t.Run(name, func(t *testing.T) {
			ast, _ := c.Get(name)
			gs := NewGameState(4, rand.New(rand.NewSource(23)), nil)
			gs.Turn, gs.Active = 5, 0
			gs.Phase, gs.Step = "ending", "end"
			src := addBattlefieldWithAST(gs, 0, name, 6, 6, ast, "enchantment")
			lost := []int{0, 3, 0, 5}
			for i, n := range lost {
				gs.Seats[i].Life = 40 - n
				gs.Seats[i].Turn.LifeLost = n
			}
			fired := false
			for _, ab := range ast.Abilities {
				if tr, ok := ab.(*gameast.Triggered); ok && strings.Contains(tr.Raw, "lost this turn") {
					PushTriggeredAbilityNode(gs, src, tr)
					fired = true
				}
			}
			if !fired {
				t.Fatal("no end-step trigger found")
			}
			DrainStack(gs)
			for i := 1; i <= 3; i++ {
				want := 40 - 2*lost[i]
				if gs.Seats[i].Life != want {
					t.Errorf("seat %d (lost %d this turn) at %d life, want %d", i, lost[i], gs.Seats[i].Life, want)
				}
			}
			if gs.Seats[0].Life != 40 {
				t.Errorf("the controller lost life")
			}
		})
	}
}

const lifeLostThisTurnRows = `
{"name": "Archfiend of Despair", "oracle_text": "Flying\nYour opponents can't gain life.\nAt the beginning of each end step, each opponent loses life equal to the life that player lost this turn. (Damage causes loss of life.)", "type_line": "Creature — Demon", "mana_cost": "{6}{B}{B}", "cmc": 8.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Archfiend of Despair", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": [{"__ast_type__": "Replacement", "kind": "replacement", "trigger_event": "opponents_gain_life", "replacement": {"__ast_type__": "Modification", "kind": "no_life_gained", "args": [], "layer": null}}, "your opponents can't gain life"], "layer": null}, "raw": "your opponents can't gain life"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "each_player_effect", "args": ["each opponent loses life equal to the life that player lost this turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each end step, each opponent loses life equal to the life that player lost this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wound Reflection", "oracle_text": "At the beginning of each end step, each opponent loses life equal to the life they lost this turn. (Damage causes loss of life.)", "type_line": "Enchantment", "mana_cost": "{5}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Wound Reflection", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "each_player_effect", "args": ["each opponent loses life equal to the life they lost this turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each end step, each opponent loses life equal to the life they lost this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Warlock Class", "oracle_text": "(Gain the next level as a sorcery to add its ability.)\nAt the beginning of your end step, if a creature died this turn, each opponent loses 1 life.\n{1}{B}: Level 2\nWhen this Class becomes level 2, look at the top three cards of your library. Put one of them into your hand and the rest into your graveyard.\n{6}{B}: Level 3\nAt the beginning of your end step, each opponent loses life equal to the life they lost this turn. (Damage causes loss of life.)", "type_line": "Enchantment — Class", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Warlock Class", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["a creature died this turn"]}, "body": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, if a creature died this turn, each opponent loses 1 life"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "level_marker", "args": [2], "layer": null}, "timing_restriction": null, "raw": "{1}{b}: level 2"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "class_becomes_level", "actor": null, "target_filter": null, "phase": "2", "controller": null, "condition": null}, "effect": {"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "library_top_n", "count": 1}, "intervening_if": null, "timing_restriction": null, "raw": "when this class becomes level 2, look at the top three cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card_from_revealed", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": false, "reveal": true, "rest": "graveyard"}], "layer": null}, "raw": "put one of them into your hand and the rest into your graveyard"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{6}", "generic": 6, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "level_marker", "args": [3], "layer": null}, "timing_restriction": null, "raw": "{6}{b}: level 3"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "each_player_effect", "args": ["each opponent loses life equal to the life they lost this turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, each opponent loses life equal to the life they lost this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
