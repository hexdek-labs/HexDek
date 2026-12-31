package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Triggered mana abilities ("whenever enchanted land is tapped for mana,
// its controller adds an additional {G}") never fired when a land was
// tapped to pay a cost. Rows are verbatim export entries.
const tapManaRows = `{"name": "Wild Growth", "oracle_text": "Enchant land\nWhenever enchanted land is tapped for mana, its controller adds an additional {G}.", "type_line": "Enchantment — Aura", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Wild Growth", "abilities": [{"__ast_type__": "Keyword", "name": "enchant land", "args": [], "raw": "enchant land"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tapped_for_mana", "actor": {"__ast_type__": "Filter", "base": "enchanted", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["its controller adds an additional {g}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever enchanted land is tapped for mana, its controller adds an additional {g}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Crypt Ghast", "oracle_text": "Extort (Whenever you cast a spell, you may pay {W/B}. If you do, each opponent loses 1 life and you gain that much life.)\nWhenever you tap a Swamp for mana, add an additional {B}.", "type_line": "Creature — Spirit", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Crypt Ghast", "abilities": [{"__ast_type__": "Keyword", "name": "extort", "args": [], "raw": "extort"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tap_for_mana", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{B}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you tap a swamp for mana, add an additional {b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mirari's Wake", "oracle_text": "Creatures you control get +1/+1.\nWhenever you tap a land for mana, add one mana of any type that land produced.", "type_line": "Enchantment", "mana_cost": "{3}{G}{W}", "cmc": 5.0, "colors": ["G", "W"], "ast": {"__ast_type__": "CardAST", "name": "Mirari's Wake", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tap_for_mana", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "intervening_if": null, "raw": "whenever you tap a land for mana, add one mana of any type that land produced"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func tapManaGame(t *testing.T, source string, types ...string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(tapManaRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(source)
	if !ok {
		t.Fatalf("fixture missing %q", source)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(605)), nil)
	p := addBattlefieldWithAST(gs, 2, source, 2, 2, ast, types...)
	return gs, p
}

func basicLand(gs *GameState, seat int, name string) *Permanent {
	l := addBattlefield(gs, seat, name, 0, 0, "basic", "land", strings.ToLower(name))
	l.Card.TypeLine = "Basic Land — " + name
	return l
}

func TestTapMana_WildGrowthAddsG(t *testing.T) {
	gs, aura := tapManaGame(t, "Wild Growth", "enchantment")
	forest := basicLand(gs, 2, "Forest")
	aura.AttachedTo = forest
	other := basicLand(gs, 2, "Forest")
	TapLandForMana(gs, gs.Seats[2], forest, nil)
	if got := EnsureTypedPool(gs.Seats[2]).Total(); got != 2 {
		t.Fatalf("the enchanted Forest should give {G}{G}, pool=%d", got)
	}
	TapLandForMana(gs, gs.Seats[2], other, nil)
	if got := EnsureTypedPool(gs.Seats[2]).Total(); got != 3 {
		t.Fatalf("an unenchanted Forest gives one, pool=%d", got)
	}
}

func TestTapMana_CryptGhastSwamps(t *testing.T) {
	gs, _ := tapManaGame(t, "Crypt Ghast", "creature")
	swamp := basicLand(gs, 2, "Swamp")
	theirs := basicLand(gs, 3, "Swamp")
	TapLandForColor(gs, gs.Seats[2], swamp, "B")
	if got := EnsureTypedPool(gs.Seats[2]).B; got != 2 {
		t.Fatalf("Crypt Ghast doubles its controller's Swamp, B=%d", got)
	}
	TapLandForMana(gs, gs.Seats[3], theirs, nil)
	if got := EnsureTypedPool(gs.Seats[3]).Total(); got != 1 {
		t.Fatalf("an opponent's Swamp is not doubled, pool=%d", got)
	}
}

// Sibling (not on the benchmark): Mirari's Wake adds one more of the type
// the land produced.
func TestTapMana_MirarisWakeSameType(t *testing.T) {
	gs, _ := tapManaGame(t, "Mirari's Wake", "enchantment")
	island := basicLand(gs, 2, "Island")
	TapLandForMana(gs, gs.Seats[2], island, nil)
	if got := EnsureTypedPool(gs.Seats[2]).U; got != 2 {
		t.Fatalf("Mirari's Wake: an Island gives {U}{U}, U=%d", got)
	}
}
