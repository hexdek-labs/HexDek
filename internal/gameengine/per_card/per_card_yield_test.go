package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// per_card.py placeholder-only stubs yield to a fully typed grammar parse
// (scripts/parser.py _yield_policy). Rows below are what
// scripts/export_ast_dataset.py writes for these cards on this tree.
//
//   - Bulk Up, Agitator Ant (no per_card handler): the <yield:per-card:...>
//     markers (a Static and a Triggered) are dropped and the grammar's
//     abilities are the card. On the 2026-10-16 prod export both were inert.
//   - Pox (a per_card handler implements it): the stub stays with its raw
//     text restored and the grammar's abilities are dropped, so the
//     handler and the AST never both fire.
//   - Deep Analysis: its handler mixes a typed part with a stub, so the
//     exporter never yields it and the row loads exactly as exported.
const perCardYieldRows = `{"name": "Pox", "oracle_text": "Each player loses a third of their life, then discards a third of the cards in their hand, then sacrifices a third of the creatures they control of their choice, then sacrifices a third of the lands they control of their choice. Round up each time.", "type_line": "Sorcery", "mana_cost": "{B}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Pox", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "spell_effect", "args": ["each player loses"], "layer": null}, "raw": "each player loses a third of their life, then discards a third of the cards in their hand, then sacrifices a third of the creatures they control of their choice, then sacrifices a third of the lands they control of their choice"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "round_each_time", "args": ["up"], "layer": null}, "raw": "round up each time"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["pox_thirds_chain"], "layer": null}, "raw": "<yield:per-card:pox_thirds_chain>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Deep Analysis", "oracle_text": "Target player draws two cards.\nFlashback—{1}{U}, Pay 3 life. (You may cast this card from your graveyard for its flashback cost. Then exile it.)", "type_line": "Sorcery", "mana_cost": "{3}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Deep Analysis", "abilities": [{"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["deep_analysis_flashback_1U_pay_3_life"], "layer": null}, "raw": "<per-card:deep_analysis_flashback_1U_pay_3_life>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Agitator Ant", "oracle_text": "At the beginning of your end step, each player may put two +1/+1 counters on a creature they control. Goad each creature that had counters put on it this way. (Until your next turn, those creatures attack each combat if able and attack a player other than you if able.)", "type_line": "Creature — Insect", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Agitator Ant", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 2, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, each player may put two +1/+1 counters on a creature they control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "goad", "args": [{"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}], "layer": null}, "raw": "goad each creature that had counters put on it this way"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "end_step", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "UnknownEffect", "kind": "unknown", "raw_text": "<per-card:agitator_ant_endstep_each_player_2_counters_then_goad>"}, "intervening_if": null, "timing_restriction": null, "raw": "<yield:per-card:agitator_ant_endstep_each_player_2_counters_then_goad>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Bulk Up", "oracle_text": "Double target creature's power until end of turn.\nFlashback {4}{R}{R} (You may cast this card from your graveyard for its flashback cost. Then exile it.)", "type_line": "Instant", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Bulk Up", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "double_power_eot", "args": [], "layer": null}], "layer": null}, "raw": "double target creature's power until end of turn"}, {"__ast_type__": "Keyword", "name": "flashback", "args": ["{4}{r}{r}"], "raw": "flashback {4}{r}{r}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["bulk_up_double_target_power_eot"], "layer": null}, "raw": "<yield:per-card:bulk_up_double_target_power_eot>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["bulk_up_flashback_4RR"], "layer": null}, "raw": "<yield:per-card:bulk_up_flashback_4RR>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestPerCardStubYieldsToTypedGrammar(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(perCardYieldRows))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name              string
		handled           bool
		wantStubs, wantAb int // custom stubs; other non-keyword abilities
	}{
		{"Bulk Up", false, 0, 1},
		{"Agitator Ant", false, 0, 2},
		{"Pox", true, 1, 0},
		{"Deep Analysis", false, 1, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := HasAnyHandler(tc.name); got != tc.handled {
				t.Fatalf("HasAnyHandler = %v, want %v", got, tc.handled)
			}
			ast, ok := c.Get(tc.name)
			if !ok {
				t.Fatal("not loaded")
			}
			stubs, other := 0, 0
			for _, ab := range ast.Abilities {
				if _, kw := ab.(*gameast.Keyword); kw {
					continue
				}
				raw := ""
				switch a := ab.(type) {
				case *gameast.Static:
					raw = a.Raw
				case *gameast.Triggered:
					raw = a.Raw
				case *gameast.Activated:
					raw = a.Raw
				}
				switch {
				case strings.HasPrefix(raw, "<yield:"):
					t.Errorf("a <yield:> marker survived the load: %q", raw)
				case strings.HasPrefix(raw, "<per-card:"):
					stubs++
				default:
					other++
				}
			}
			if stubs != tc.wantStubs || other != tc.wantAb {
				t.Errorf("%d stubs, %d other abilities; want %d, %d", stubs, other, tc.wantStubs, tc.wantAb)
			}
		})
	}
}
