package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Great Hall of the Biblioplex (live gap list: 32,059 observations). The
// handler keyed its {5} animation on ability index 2, which is the
// "spend this mana only ..." Static; the real activation is index 3, so
// it hit the default arm, the AST conditional_effect flagged a parser
// gap, and the land never became a creature. Row is the prod
// ast_dataset.jsonl line verbatim (export 2026-10-16).
const greatHallRow = `{"name": "Great Hall of the Biblioplex", "oracle_text": "{T}: Add {C}.\n{T}, Pay 1 life: Add one mana of any color. Spend this mana only to cast an instant or sorcery spell.\n{5}: If this land isn't a creature, it becomes a 2/4 Wizard creature with \"Whenever you cast an instant or sorcery spell, this creature gets +1/+0 until end of turn.\" It's still a land.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Great Hall of the Biblioplex", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": 1, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}, pay 1 life: add one mana of any color"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "mana_restriction", "args": [], "layer": null}, "raw": "spend this mana only to cast an instant or sorcery spell"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{5}", "generic": 5, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if this land isn't a creature, it becomes a 2/4 wizard creature with \"whenever you cast an instant or sorcery spell, this creature gets +1/+0 until end of turn.\""], "layer": null}, "timing_restriction": null, "raw": "{5}: if this land isn't a creature, it becomes a 2/4 wizard creature with \"whenever you cast an instant or sorcery spell, this creature gets +1/+0 until end of turn.\""}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "type_add_still", "args": ["land"], "layer": null}, "raw": "it's still a land"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestGreatHall_ActivationAnimatesViaRealIndex(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(greatHallRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get("Great Hall of the Biblioplex")
	if !ok {
		t.Fatal("fixture missing")
	}
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "precombat_main", ""
	hall := addPerm(gs, 0, "Great Hall of the Biblioplex", "land")
	hall.Card.AST = ast
	idx := -1
	for i, ab := range ast.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && strings.HasPrefix(a.Raw, "{5}") {
			idx = i
		}
	}
	if idx != 3 {
		t.Fatalf("the {5} ability is at index %d, want 3", idx)
	}
	gs.Seats[0].ManaPool = 5
	if err := gameengine.ActivateAbility(gs, 0, hall, idx, nil); err != nil {
		t.Fatalf("activate {5}: %v", err)
	}
	gameengine.DrainStack(gs)

	if !gs.HasTypeOf(hall, "creature") || !gs.HasTypeOf(hall, "land") {
		t.Fatalf("Great Hall did not become a land creature")
	}
	chars := gameengine.GetEffectiveCharacteristics(gs, hall)
	if chars.Power != 2 || chars.Toughness != 4 {
		t.Fatalf("animated P/T = %d/%d, want 2/4", chars.Power, chars.Toughness)
	}
	if n := hall.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0 (the handler owns the ability)", n)
	}
	if gs.Seats[0].ManaPool != 0 {
		t.Errorf("mana pool after activation = %d, want 0", gs.Seats[0].ManaPool)
	}

	gameengine.FireCardTrigger(gs, "instant_or_sorcery_cast", map[string]interface{}{"caster_seat": 0})
	if p := gs.PowerOf(hall); p != 3 {
		t.Errorf("power after casting an instant = %d, want 3 (granted +1/+0 trigger)", p)
	}
	gameengine.FireCardTrigger(gs, "instant_or_sorcery_cast", map[string]interface{}{"caster_seat": 1})
	if p := gs.PowerOf(hall); p != 3 {
		t.Errorf("an opponent's spell pumped Great Hall to %d", p)
	}
}
