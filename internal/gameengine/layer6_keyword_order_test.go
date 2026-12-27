package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Verbatim prod rows.
const keywordOrderRows = `{"name": "Archetype of Aggression", "oracle_text": "Creatures you control have trample.\nCreatures your opponents control lose trample and can't have or gain trample.", "type_line": "Enchantment Creature — Human Warrior", "mana_cost": "{1}{R}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Archetype of Aggression", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "keyword_grant", "args": ["trample"], "layer": null}, "raw": "creatures you control have trample"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "opp_lose_kw", "args": ["trample", "trample"], "layer": null}, "raw": "creatures your opponents control lose trample and can't have or gain trample"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Fervor", "oracle_text": "Creatures you control have haste. (They can attack and {T} as soon as they come under your control.)", "type_line": "Enchantment", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Fervor", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "keyword_grant", "args": ["haste"], "layer": null}, "raw": "creatures you control have haste"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Nulldrifter", "oracle_text": "When you cast this spell, draw two cards.\nFlying\nAnnihilator 1 (Whenever this creature attacks, defending player sacrifices a permanent of their choice.)\nEvoke {2}{U} (You may cast this spell for its evoke cost. If you do, it's sacrificed when it enters.)", "type_line": "Creature — Eldrazi Elemental", "mana_cost": "{7}", "cmc": 7.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Nulldrifter", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_spell", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "orphaned_fragment", "args": ["his_spell"], "layer": null}, {"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "when you cast this spell, draw two cards"}, {"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "annihilator", "args": [1], "raw": "annihilator 1"}, {"__ast_type__": "Keyword", "name": "evoke", "args": ["{2}{u}"], "raw": "evoke {2}{u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Prod LayerIdempotency hit: "Nulldrifter Keywords differ: [flying
// annihilator evoke trample haste] vs [flying annihilator evoke haste
// trample]". The layer-6 keyword list followed the order the grants were
// applied in, so the same set of grants applied in another order (APNAP,
// timestamps, effect registration) gave a different list. The order of
// granted keywords must not depend on that.
func TestLayer6KeywordOrder_IndependentOfGrantOrder(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(keywordOrderRows))
	if err != nil {
		t.Fatal(err)
	}
	keywordsWith := func(first, second string) []string {
		gs := newTestGame(t, 4)
		gs.Turn, gs.Active = 12, 0
		for _, name := range []string{first, second} {
			ast, _ := corpus.Get(name)
			p := addBattlefieldWithAST(gs, 0, name, 0, 0, ast, "enchantment")
			RegisterContinuousEffectsForPermanent(gs, p)
		}
		ndAST, _ := corpus.Get("Nulldrifter")
		nd := addBattlefieldWithAST(gs, 0, "Nulldrifter", 2, 2, ndAST, "creature", "eldrazi", "drone")
		return GetEffectiveCharacteristics(gs, nd).Keywords
	}
	a := keywordsWith("Archetype of Aggression", "Fervor")
	b := keywordsWith("Fervor", "Archetype of Aggression")
	if strings.Join(a, ",") != strings.Join(b, ",") {
		t.Fatalf("Nulldrifter's keywords depend on grant order: %v vs %v", a, b)
	}
	for _, want := range []string{"flying", "trample", "haste"} {
		found := false
		for _, k := range a {
			found = found || k == want
		}
		if !found {
			t.Fatalf("Nulldrifter lacks %s: %v", want, a)
		}
	}
}
