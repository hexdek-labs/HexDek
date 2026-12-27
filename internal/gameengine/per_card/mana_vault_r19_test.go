package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r19 g1805 (T16 #316, T20 #469, ...): Mana Vault dealt its damage
// in the upkeep ("mana_vault_upkeep damage=1"). Oracle: "At the beginning
// of your draw step, if this artifact is tapped, it deals 1 damage to
// you." 4 seats; verbatim prod row.
func TestManaVaultR19_DamageInDrawStepNotUpkeep(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(manaVaultR19Row))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Mana Vault")
	gs := newGame(t, 4)
	for _, s := range gs.Seats {
		s.Life = 40
	}
	gs.Active, gs.Turn = 1, 16
	vault := addPerm(gs, 1, "Mana Vault", "artifact")
	vault.Card.AST = ast
	vault.Tapped = true

	gs.Phase, gs.Step = "beginning", "upkeep"
	gameengine.FirePhaseTriggers(gs, "beginning", "upkeep")
	gameengine.DrainStack(gs)
	if got := gs.Seats[1].Life; got != 40 {
		t.Fatalf("Mana Vault dealt damage in the upkeep: life %d, want 40", got)
	}
	gs.Phase, gs.Step = "beginning", "draw"
	gameengine.FirePhaseTriggers(gs, "beginning", "draw")
	gameengine.DrainStack(gs)
	if got := gs.Seats[1].Life; got != 39 {
		t.Fatalf("tapped Mana Vault at the beginning of the draw step: life %d, want 39", got)
	}
	// Not on an opponent's draw step.
	gs.Active = 2
	gameengine.FirePhaseTriggers(gs, "beginning", "draw")
	gameengine.DrainStack(gs)
	if got := gs.Seats[1].Life; got != 39 {
		t.Fatalf("Mana Vault dealt damage on an opponent's draw step: life %d", got)
	}
}

const manaVaultR19Row = `{"name": "Mana Vault", "oracle_text": "This artifact doesn't untap during your untap step.\nAt the beginning of your upkeep, you may pay {4}. If you do, untap this artifact.\nAt the beginning of your draw step, if this artifact is tapped, it deals 1 damage to you.\n{T}: Add {C}{C}{C}.", "type_line": "Artifact", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mana Vault", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_untap_conditional", "args": ["this artifact doesn't untap during your untap step"], "layer": null}, "raw": "this artifact doesn't untap during your untap step"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["pay {4}"]}, "body": {"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, you may pay {4}. if you do, untap this artifact"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "draw_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["this artifact is tapped"]}, "body": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "you", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your draw step, if this artifact is tapped, it deals 1 damage to you"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}{c}{c}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
