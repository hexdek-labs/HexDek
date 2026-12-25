package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r5 g401/g406: "Minas Morgul enters tapped." exports as a custom
// long-tail key and the land entered untapped. Verbatim prod AST row.
const minasMorgulRow = `{"name": "Minas Morgul, Dark Fortress", "oracle_text": "Minas Morgul enters tapped.\n{T}: Add {B}.\n{3}{B}, {T}: Put a shadow counter on target creature. For as long as that creature has a shadow counter on it, it's a Wraith in addition to its other types. (A creature with shadow can block or be blocked by only creatures with shadow.)", "type_line": "Legendary Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Minas Morgul, Dark Fortress", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["minas_morgul_etb_tapped"], "layer": null}, "raw": "<per-card:minas_morgul_etb_tapped>"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{B}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{T}: Add {B}."}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["{3}{B}"]}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<per-card:minas_morgul_shadow_counter_target>"], "layer": null}, "timing_restriction": null, "raw": "<per-card:minas_morgul_shadow_counter_target>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestMinasMorgul_EntersTapped(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(minasMorgulRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get("Minas Morgul, Dark Fortress")
	if !ok {
		t.Fatal("no row")
	}
	gs := NewGameState(2, rand.New(rand.NewSource(23)), nil)
	gs.Turn, gs.Active = 3, 0
	p := addBattlefieldWithAST(gs, 0, "Minas Morgul, Dark Fortress", 0, 0, ast, "land", "legendary")
	FirePermanentETBTriggers(gs, p)
	if !p.Tapped {
		t.Fatal("Minas Morgul entered untapped")
	}
}
