package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Spells your opponents cast that target this creature cost an additional
// 3 life to cast." (Terror of the Peaks; its text is a placeholder no
// handler read). Terror is the only card with a life tax of this shape, so
// the companion cases use another spell and the controller's own spell.
// Rows are verbatim; four seats.
const lifeTaxRows = `{"name": "Swords to Plowshares", "oracle_text": "Exile target creature. Its controller gains life equal to its power.", "type_line": "Instant", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Swords to Plowshares", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "its controller gains life equal to its power"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Terror of the Peaks", "oracle_text": "Flying\nSpells your opponents cast that target this creature cost an additional 3 life to cast.\nWhenever another creature you control enters, this creature deals damage equal to that creature's power to any target.", "type_line": "Creature — Dragon", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Terror of the Peaks", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "Flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["terror_peaks_opps_spells_targeting_self_cost_3_life"], "layer": null}, "raw": "<per-card:terror_peaks_opps_spells_targeting_self_cost_3_life>"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<per-card:terror_peaks_creature_etb_damage_equal_power>"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "<per-card:terror_peaks_creature_etb_damage_equal_power>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Lightning Bolt", "oracle_text": "Lightning Bolt deals 3 damage to any target.", "type_line": "Instant", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Lightning Bolt", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 3 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func lifeTaxCast(t *testing.T, spell string, caster int) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(lifeTaxRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(3001)), nil)
	gs.Active, gs.Phase, gs.Step = caster, "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Life = 20
	}
	ta, _ := corpus.Get("Terror of the Peaks")
	terror := addBattlefieldWithAST(gs, 1, "Terror of the Peaks", 5, 4, ta, "creature", "dragon")
	sa, ok := corpus.Get(spell)
	if !ok {
		t.Fatalf("fixture missing %q", spell)
	}
	c := &Card{Name: spell, Owner: caster, AST: sa, Types: []string{"instant"}, ManaCostString: "{W}", CMC: 1}
	gs.Seats[caster].Hand = append(gs.Seats[caster].Hand, c)
	AddMana(gs, gs.Seats[caster], "W", 1, "probe")
	AddMana(gs, gs.Seats[caster], "R", 1, "probe")
	if err := CastSpell(gs, caster, c, []Target{{Kind: TargetKindPermanent, Permanent: terror, Seat: 1}}); err != nil {
		t.Fatalf("cast %s: %v", spell, err)
	}
	DrainStack(gs)
	return gs
}

func TestLifeTax_SwordsOnTerrorCostsThreeLife(t *testing.T) {
	gs := lifeTaxCast(t, "Swords to Plowshares", 0)
	if gs.Seats[0].Life != 17 {
		t.Fatalf("targeting an opponent's Terror of the Peaks costs 3 life, caster life=%d", gs.Seats[0].Life)
	}
}

func TestLifeTax_BoltAlsoTaxedOwnSpellNot(t *testing.T) {
	gs := lifeTaxCast(t, "Lightning Bolt", 2)
	if gs.Seats[2].Life != 17 {
		t.Fatalf("Lightning Bolt at Terror costs 3 life too, caster life=%d", gs.Seats[2].Life)
	}
	gs = lifeTaxCast(t, "Lightning Bolt", 1)
	if gs.Seats[1].Life != 20 {
		t.Fatalf("Terror's controller pays nothing to target it, life=%d", gs.Seats[1].Life)
	}
}
