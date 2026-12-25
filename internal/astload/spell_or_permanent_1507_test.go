package astload

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// The exported Venser row (scripts/export_ast_dataset.py): base "spell",
// "or permanent" dropped.
const venserRow = `{"name": "Venser, Shaper Savant", "ast": {"__ast_type__": "CardAST", "name": "Venser, Shaper Savant", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, return target spell or permanent to its owner's hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestSpellOrPermanent_VenserMarked(t *testing.T) {
	c := r140Load(t, venserRow)
	card, ok := c.Get("Venser, Shaper Savant")
	if !ok {
		t.Fatal("Venser not loaded")
	}
	b := card.Abilities[1].(*gameast.Triggered).Effect.(*gameast.Bounce)
	found := false
	for _, e := range b.Target.Extra {
		found = found || e == "or_permanent"
	}
	if b.Target.Base != "spell" || !found {
		t.Fatalf("target %+v, want base spell marked or_permanent", b.Target)
	}
}
