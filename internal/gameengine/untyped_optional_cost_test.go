package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "<trigger remnant>, you may pay <cost>. If you do, ..." where the first
// sentence is an untyped_effect (untyped_optional_cost.go). Verbatim prod
// ast_dataset.jsonl rows; 4 seats, the source on seat 0.

func untypedMayPayTrigger(t *testing.T, ast *gameast.CardAST) *gameast.Triggered {
	t.Helper()
	for _, ab := range ast.Abilities {
		tr, ok := ab.(*gameast.Triggered)
		if !ok {
			continue
		}
		seq, ok := tr.Effect.(*gameast.Sequence)
		if !ok {
			continue
		}
		for i, it := range seq.Items {
			if c, ok := it.(*gameast.Conditional); ok && i > 0 && c.Condition != nil && c.Condition.Kind == "did_prior_action" {
				if m, ok := seq.Items[i-1].(*gameast.ModificationEffect); ok && m.ModKind == "untyped_effect" {
					return tr
				}
			}
		}
	}
	t.Fatalf("%s: no untyped 'you may pay' trigger", ast.Name)
	return nil
}

type untypedMayPayRun struct {
	gs   *GameState
	pool int
}

func runUntypedMayPay(t *testing.T, name string, afford bool) untypedMayPayRun {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(untypedMayPayRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(36)), nil)
	gs.Turn, gs.Active = 5, 0
	for s := 0; s < 4; s++ {
		for i := 0; i < 10; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Filler", Owner: s})
		}
	}
	gs.Seats[0].Hand = []*Card{{Name: "Hand A", Owner: 0}, {Name: "Hand B", Owner: 0}}
	pool := EnsureTypedPool(gs.Seats[0])
	if afford {
		pool.W, pool.U, pool.B, pool.R, pool.G = 1, 1, 1, 1, 1
		gs.Seats[0].ManaPool = 5
	} else {
		// No mana, no hand: every cost below is unaffordable.
		gs.Seats[0].ManaPool = 0
		gs.Seats[0].Hand = nil
	}
	p := addBattlefieldWithAST(gs, 0, name, 2, 2, ast, "creature")
	PushTriggeredAbilityNode(gs, p, untypedMayPayTrigger(t, ast))
	DrainStack(gs)
	return untypedMayPayRun{gs: gs, pool: gs.Seats[0].ManaPool}
}

func TestUntypedMayPay_IfYouDo(t *testing.T) {
	for _, tc := range []struct {
		name string
		// did reports whether the "if you do" sentence happened.
		did func(r untypedMayPayRun) bool
		// paid is the pool left after paying from a 5-mana pool, or -1
		// for a non-mana cost.
		paid int
	}{
		{"Kalastria Highborn", func(r untypedMayPayRun) bool { return r.gs.Seats[0].Life == 22 }, 4},
		{"Circle of Affliction", func(r untypedMayPayRun) bool { return r.gs.Seats[0].Life == 21 }, 4},
		{"Jeweled Torque", func(r untypedMayPayRun) bool { return r.gs.Seats[0].Life == 22 }, 3},
		{"Ohabi Caleria", func(r untypedMayPayRun) bool { return len(r.gs.Seats[0].Library) == 9 }, 3},
		{"Proft, Consulting Detective", func(r untypedMayPayRun) bool { return len(r.gs.Seats[0].Library) == 9 }, 3},
		{"Phyrexian Dragon Engine", func(r untypedMayPayRun) bool { return len(r.gs.Seats[0].Library) == 7 }, -1},
		{"Ashling, Rekindled // Ashling, Rimebound", func(r untypedMayPayRun) bool { return len(r.gs.Seats[0].Library) == 9 }, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := runUntypedMayPay(t, tc.name, true)
			if !tc.did(r) {
				t.Errorf("paid (pool 5 -> %d, hand %d) but the 'if you do' sentence did not happen (life %d, library %d)",
					r.pool, len(r.gs.Seats[0].Hand), r.gs.Seats[0].Life, len(r.gs.Seats[0].Library))
			}
			if tc.paid >= 0 && r.pool != tc.paid {
				t.Errorf("pool after paying = %d, want %d", r.pool, tc.paid)
			}
			r = runUntypedMayPay(t, tc.name, false)
			if tc.did(r) {
				t.Errorf("could not pay, yet the 'if you do' sentence happened")
			}
			if r.pool != 0 || r.gs.Seats[0].Life != 20 {
				t.Errorf("an unaffordable cost changed pool 0 -> %d / life 20 -> %d (the rest of the 'if you do' sentence ran)", r.pool, r.gs.Seats[0].Life)
			}
		})
	}
}

// The clause splitter takes only a bare trigger remnant in front of the
// cost: a gate or a preceding action is not this shape.
func TestUntypedMayPay_ClauseShape(t *testing.T) {
	for raw, want := range map[string]string{
		"vampire you control dies, you may pay {b}":                                                               "pay {b}",
		"to an opponent, you may pay {2}":                                                                         "pay {2}",
		"creature, you may pay 2 life":                                                                            "pay 2 life",
		"from your graveyard, you may discard your hand":                                                          "discard your hand",
		"an ability, if it isn't a mana ability, you may pay {2}":                                                 "",
		"create a food token, then you may exile three cards from your graveyard":                                 "",
		"you get {e}, then you may pay one or more {e}":                                                           "",
		"dies, you may pay x life, where x is its power":                                                          "",
		"an ability that isn't a mana ability, if life was paid to activate it, you may pay that much life again": "",
	} {
		got, ok := untypedOptionalCostClause(raw)
		if !ok {
			got = ""
		}
		if got != want {
			t.Errorf("untypedOptionalCostClause(%q) = %q, want %q", raw, got, want)
		}
	}
}

const untypedMayPayRows = `
{"name": "Kalastria Highborn", "oracle_text": "Whenever this creature or another Vampire you control dies, you may pay {B}. If you do, target player loses 2 life and you gain 2 life.", "type_line": "Creature — Vampire Shaman", "mana_cost": "{B}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Kalastria Highborn", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and_another", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["vampire you control dies, you may pay {b}"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature or another vampire you control dies, you may pay {b}. if you do, target player loses 2 life and you gain 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Circle of Affliction", "oracle_text": "As this enchantment enters, choose a color.\nWhenever a source of the chosen color deals damage to you, you may pay {1}. If you do, target player loses 1 life and you gain 1 life.", "type_line": "Enchantment", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Circle of Affliction", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_color_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this enchantment enters, choose a color"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "deals_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["to you, you may pay {1}"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a source of the chosen color deals damage to you, you may pay {1}. if you do, target player loses 1 life and you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Jeweled Torque", "oracle_text": "As this artifact enters, choose a color.\nWhenever a player casts a spell of the chosen color, you may pay {2}. If you do, you gain 2 life.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Jeweled Torque", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_color_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this artifact enters, choose a color"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "any_player_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["of the chosen color, you may pay {2}"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player casts a spell of the chosen color, you may pay {2}. if you do, you gain 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ohabi Caleria", "oracle_text": "Reach\nUntap all Archers you control during each other player's untap step.\nWhenever an Archer you control deals damage to a creature, you may pay {2}. If you do, draw a card.", "type_line": "Legendary Creature — Elf Archer", "mana_cost": "{1}{G}{W}", "cmc": 3.0, "colors": ["G", "W"], "ast": {"__ast_type__": "CardAST", "name": "Ohabi Caleria", "abilities": [{"__ast_type__": "Keyword", "name": "reach", "args": [], "raw": "reach"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "archers", "quantifier": "all", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "untap all archers you control during each other player's untap step"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "deals_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["to a creature, you may pay {2}"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an archer you control deals damage to a creature, you may pay {2}. if you do, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Proft, Consulting Detective", "oracle_text": "Whenever you scry or surveil, you may pay {2}. If you do, put a +1/+1 counter on Proft and draw a card. (Draw after you scry or surveil.)", "type_line": "Legendary Creature — Human Detective", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Proft, Consulting Detective", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_scry", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["or surveil, you may pay {2}"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you scry or surveil, you may pay {2}. if you do, put a +1/+1 counter on ~ and draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Phyrexian Dragon Engine", "oracle_text": "Double strike\nWhen this creature enters from your graveyard, you may discard your hand. If you do, draw three cards.\nUnearth {3}{R}{R}\n(Melds with Mishra, Claimed by Gix.)", "type_line": "Artifact Creature — Phyrexian Dragon", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Phyrexian Dragon Engine", "abilities": [{"__ast_type__": "Keyword", "name": "double strike", "args": [], "raw": "double strike"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["from your graveyard, you may discard your hand"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 3, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters from your graveyard, you may discard your hand. if you do, draw three cards"}, {"__ast_type__": "Keyword", "name": "unearth", "args": ["{3}{r}{r}"], "raw": "unearth {3}{r}{r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ashling, Rekindled // Ashling, Rimebound", "oracle_text": "Whenever this creature enters or transforms into Ashling, Rekindled, you may discard a card. If you do, draw a card.\nAt the beginning of your first main phase, you may pay {U}. If you do, transform Ashling.\nWhenever this creature transforms into Ashling, Rimebound and at the beginning of your first main phase, add two mana of any one color. Spend this mana only to cast spells with mana value 4 or greater.\nAt the beginning of your first main phase, you may pay {R}. If you do, transform Ashling.", "type_line": "Legendary Creature — Elemental Sorcerer // Legendary Creature — Elemental Wizard", "mana_cost": "", "cmc": 2.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Ashling, Rekindled // Ashling, Rimebound", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "transforms", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["into ~, you may discard a card"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature enters or transforms into ~, you may discard a card. if you do, draw a card"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "beginning_of_ordinal_step", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["pay {u}"]}, "body": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "else_body": null}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your first main phase, you may pay {u}. if you do, transform ~"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "transforms", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["into ~ and"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature transforms into ~ and"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "beginning_of_ordinal_step", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 2}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your first main phase, add two mana of any one color"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "mana_restriction", "args": [], "layer": null}, "raw": "spend this mana only to cast spells with mana value 4 or greater"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "beginning_of_ordinal_step", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["pay {r}"]}, "body": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "else_body": null}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your first main phase, you may pay {r}. if you do, transform ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
