package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "When this enchantment leaves the battlefield, that creature's
// controller sacrifices it." Animate Dead exports it as a placeholder that
// nothing ran, and the leaves-the-battlefield source forgot what the Aura
// was attached to, so Disenchanting Animate Dead left the creature behind.
// Rows are verbatim; four seats.
const auraLTBRows = `{"name": "Animate Dead", "oracle_text": "Enchant creature card in a graveyard\nWhen this Aura enters, if it's on the battlefield, it loses \"enchant creature card in a graveyard\" and gains \"enchant creature put onto the battlefield with this Aura.\" Return enchanted creature card to the battlefield under your control and attach this Aura to it. When this Aura leaves the battlefield, that creature's controller sacrifices it.\nEnchanted creature gets -1/-0.", "type_line": "Enchantment — Aura", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Animate Dead", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["animate_dead_enchant_creature_card_in_graveyard"], "layer": null}, "raw": "<per-card:animate_dead_enchant_creature_card_in_graveyard>"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<per-card:animate_dead_etb_swap_text_return>"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "<per-card:animate_dead_etb_swap_text_return>"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ltb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<per-card:animate_dead_ltb_sacrifice_creature>"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "<per-card:animate_dead_ltb_sacrifice_creature>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["animate_dead_minus_1_power"], "layer": null}, "raw": "<per-card:animate_dead_minus_1_power>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Necromancy", "oracle_text": "You may cast this spell as though it had flash. If you cast it any time a sorcery couldn't have been cast, the controller of the permanent it becomes sacrifices it at the beginning of the next cleanup step.\nWhen this enchantment enters, if it's on the battlefield, it becomes an Aura with \"enchant creature put onto the battlefield with Necromancy.\" Put target creature card from a graveyard onto the battlefield under your control and attach this enchantment to it. When this enchantment leaves the battlefield, that creature's controller sacrifices it.", "type_line": "Enchantment", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Necromancy", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "grant_flash_self", "args": [], "layer": null}, "raw": "you may cast this spell as though it had flash"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_timing_window", "args": ["sorcery_speed"], "layer": null}, "the controller of the permanent it becomes sacrifices it"], "layer": null}, "raw": "if you cast it any time a sorcery couldn't have been cast, the controller of the permanent it becomes sacrifices it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "next_cleanup", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_fragment_step", "args": [], "layer": null}, "intervening_if": null, "raw": "at the beginning of the next cleanup step"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if it's on the battlefield, it becomes an aura with \"enchant creature put onto the battlefield with ~.\""], "layer": null}, "intervening_if": null, "raw": "when this enchantment enters, if it's on the battlefield, it becomes an aura with \"enchant creature put onto the battlefield with ~.\""}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}], "layer": null}, "raw": "put target creature card from a graveyard onto the battlefield under your control and attach this enchantment to it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "type_leaves_battlefield", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that creature's controller sacrifices it"], "layer": null}, "intervening_if": null, "raw": "when this enchantment leaves the battlefield, that creature's controller sacrifices it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func auraLTBGame(t *testing.T, aura string) (*GameState, *Permanent, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(auraLTBRows))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := corpus.Get(aura)
	if !ok {
		t.Fatalf("fixture missing %q", aura)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(6082)), nil)
	gs.Active, gs.Phase, gs.Step = 2, "main", "precombat_main"
	titan := addBattlefield(gs, 2, "Grave Titan", 6, 6, "creature", "giant")
	ench := addBattlefieldWithAST(gs, 2, aura, 0, 0, a, "enchantment", "aura")
	ench.AttachedTo = titan
	return gs, titan, ench
}

func TestAuraLTB_AnimateDeadLeavesCreatureSacrificed(t *testing.T) {
	gs, titan, ad := auraLTBGame(t, "Animate Dead")
	DestroyPermanent(gs, ad, nil)
	DrainStack(gs)
	if auraLTBOnBF(gs, titan) {
		t.Fatal("Animate Dead left: its creature is sacrificed")
	}
	if len(gs.Seats[2].Graveyard) != 2 {
		t.Fatalf("Animate Dead and Grave Titan go to the graveyard, graveyard=%d", len(gs.Seats[2].Graveyard))
	}
}

// Sibling (not on the benchmark): Necromancy's printed wording.
func TestAuraLTB_NecromancyLeavesCreatureSacrificed(t *testing.T) {
	gs, titan, n := auraLTBGame(t, "Necromancy")
	DestroyPermanent(gs, n, nil)
	DrainStack(gs)
	if auraLTBOnBF(gs, titan) {
		t.Fatal("Necromancy left: its creature is sacrificed")
	}
}

func auraLTBOnBF(gs *GameState, p *Permanent) bool {
	for _, s := range gs.Seats {
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}
