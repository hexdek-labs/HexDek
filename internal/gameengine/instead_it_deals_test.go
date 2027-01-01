package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "If this spell was kicked, it deals 4 damage instead": on a spell's
// rider "it" is the spell, so the rider is the body with a new amount.
// Rows from a candidate export of main; 4 seats.
const itDealsRows = `
{"name": "Roil Eruption", "oracle_text": "Kicker {5} (You may pay an additional {5} as you cast this spell.)\nRoil Eruption deals 3 damage to any target. If this spell was kicked, it deals 5 damage instead.", "type_line": "Sorcery", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Roil Eruption", "abilities": [{"__ast_type__": "Keyword", "name": "kicker", "args": ["{5}"], "raw": "kicker {5}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 3 damage to any target"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_mode_check", "args": ["kicked"], "layer": null}, "it deals 5 damage instead"], "layer": null}, "raw": "if this spell was kicked, it deals 5 damage instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Shivan Fire", "oracle_text": "Kicker {4} (You may pay an additional {4} as you cast this spell.)\nShivan Fire deals 2 damage to target creature. If this spell was kicked, it deals 4 damage instead.", "type_line": "Instant", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Shivan Fire", "abilities": [{"__ast_type__": "Keyword", "name": "kicker", "args": ["{4}"], "raw": "kicker {4}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 2 damage to target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_mode_check", "args": ["kicked"], "layer": null}, "it deals 4 damage instead"], "layer": null}, "raw": "if this spell was kicked, it deals 4 damage instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Firebending Lesson", "oracle_text": "Kicker {4} (You may pay an additional {4} as you cast this spell.)\nFirebending Lesson deals 2 damage to target creature. If this spell was kicked, it deals 5 damage to that creature instead.", "type_line": "Instant — Lesson", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Firebending Lesson", "abilities": [{"__ast_type__": "Keyword", "name": "kicker", "args": ["{4}"], "raw": "kicker {4}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 2 damage to target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_mode_check", "args": ["kicked"], "layer": null}, "it deals 5 damage to that creature instead"], "layer": null}, "raw": "if this spell was kicked, it deals 5 damage to that creature instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Burst Lightning", "oracle_text": "Kicker {4} (You may pay an additional {4} as you cast this spell.)\nBurst Lightning deals 2 damage to any target. If this spell was kicked, it deals 4 damage instead.", "type_line": "Instant", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Burst Lightning", "abilities": [{"__ast_type__": "Keyword", "name": "kicker", "args": ["{4}"], "raw": "kicker {4}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 2 damage to any target"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_mode_check", "args": ["kicked"], "layer": null}, "it deals 4 damage instead"], "layer": null}, "raw": "if this spell was kicked, it deals 4 damage instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func itDealsCast(t *testing.T, name string, kicked bool) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(itDealsRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(606)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	wurm := addBattlefield(gs, 1, "Craw Wurm", 6, 6, "creature")
	card := &Card{Name: name, Owner: 0, Types: []string{"instant"}, AST: ast}
	PushStackItem(gs, &StackItem{Controller: 0, Card: card, Kind: "spell", Effect: CollectSpellEffectOf(card),
		Targets:  []Target{{Kind: TargetKindPermanent, Permanent: wurm, Seat: 1}},
		CostMeta: map[string]interface{}{"kicked": kicked}})
	ResolveStackTop(gs)
	return gs, wurm
}

func TestInsteadItDeals_BurstLightning(t *testing.T) {
	for _, tc := range []struct {
		kicked bool
		want   int
	}{{false, 2}, {true, 4}} {
		_, wurm := itDealsCast(t, "Burst Lightning", tc.kicked)
		if wurm.MarkedDamage != tc.want {
			t.Fatalf("kicked=%v: %d damage, want %d", tc.kicked, wurm.MarkedDamage, tc.want)
		}
	}
}

// Sibling: Firebending Lesson, "it deals 5 damage to that creature instead".
func TestInsteadItDeals_FirebendingLesson(t *testing.T) {
	_, wurm := itDealsCast(t, "Firebending Lesson", true)
	if wurm.MarkedDamage != 5 {
		t.Fatalf("kicked: %d damage, want 5", wurm.MarkedDamage)
	}
}
