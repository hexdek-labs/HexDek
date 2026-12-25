package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r5 g403: Imprisoned in the Moon and Song of the Dryads left the
// enchanted creature a creature: Aftermath Analyst and Gimbal kept
// attacking, blocking and triggering. Verbatim prod AST rows.
const auraLandRows = `
{"name": "Imprisoned in the Moon", "oracle_text": "Enchant creature, land, or planeswalker\nEnchanted permanent is a colorless land with \"{T}: Add {C}\" and loses all other card types and abilities.", "type_line": "Enchantment — Aura", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Imprisoned in the Moon", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "enchant_multi_type", "args": ["creature, land, or planeswalker"], "layer": null}, "raw": "enchant creature, land, or planeswalker"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["enchanted permanent is a colorless land with \"{t}"]}, "effect": {"__ast_type__": "Modification", "kind": "add_mana_effect", "args": ["add {c}\" and loses all other card types and abilities"], "layer": null}, "timing_restriction": null, "raw": "enchanted permanent is a colorless land with \"{t}: add {c}\" and loses all other card types and abilities"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Song of the Dryads", "oracle_text": "Enchant permanent\nEnchanted permanent is a colorless Forest land.", "type_line": "Enchantment — Aura", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Song of the Dryads", "abilities": [{"__ast_type__": "Keyword", "name": "enchant permanent", "args": [], "raw": "enchant permanent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_state", "args": ["a colorless forest land", {"__ast_type__": "Filter", "base": "enchanted_permanent", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted permanent is a colorless forest land"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func auraLandSetup(t *testing.T, aura string) (*GameState, *Permanent, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(auraLandRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(aura)
	if !ok {
		t.Fatalf("no row %q", aura)
	}
	gs := NewGameState(2, rand.New(rand.NewSource(5)), nil)
	gs.Turn, gs.Active = 4, 1
	gs.Phase, gs.Step = "combat", "declare_attackers"
	victim := addBattlefield(gs, 1, "Gimbal Stand-In", 3, 3, "creature", "gremlin")
	a := addBattlefieldWithAST(gs, 0, aura, 0, 0, ast, "enchantment", "aura")
	a.AttachedTo = victim
	RegisterContinuousEffectsForPermanent(gs, a)
	gs.InvalidateCharacteristicsCache()
	return gs, a, victim
}

func TestAuraBecomesLand_SongOfTheDryads(t *testing.T) {
	gs, a, v := auraLandSetup(t, "Song of the Dryads")
	if gs.IsCreatureOf(v) || !gs.HasTypeOf(v, "land") {
		t.Fatal("Song of the Dryads didn't make the enchanted creature a non-creature land")
	}
	if !groupCDHasSubtype(gs, v, "forest") {
		t.Fatal("the enchanted permanent isn't a Forest")
	}
	if len(GetEffectiveCharacteristics(gs, v).Colors) != 0 {
		t.Fatal("the enchanted permanent isn't colorless")
	}
	if canAttackGS(gs, v) {
		t.Fatal("a Song of the Dryads land can attack")
	}
	atk := addBattlefield(gs, 0, "Attacker", 2, 2, "creature", "bear")
	if CanBlockGS(gs, atk, v) {
		t.Fatal("a Song of the Dryads land can block")
	}
	a.AttachedTo = nil
	gs.InvalidateCharacteristicsCache()
	if !gs.IsCreatureOf(v) {
		t.Fatal("the creature didn't come back when the Aura left it")
	}
}

func TestAuraBecomesLand_ImprisonedInTheMoon(t *testing.T) {
	gs, a, v := auraLandSetup(t, "Imprisoned in the Moon")
	if gs.IsCreatureOf(v) || !gs.HasTypeOf(v, "land") || !gs.HasLostAllAbilities(v) {
		t.Fatal("Imprisoned in the Moon didn't make the enchanted creature an ability-less land")
	}
	if canAttackGS(gs, v) {
		t.Fatal("an Imprisoned in the Moon land can attack")
	}
	// The sentence is mis-exported as an Activated node on the Aura; the
	// Aura itself must not tap for {C} through it.
	if err := ActivateAbility(gs, 0, a, 1, nil); err == nil {
		t.Fatal("the Aura activated its mis-exported \"{T}: Add {C}\" sentence")
	}
}
