package astload

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// A yielded long-tail stub never brings in a mass, extra-turn or
// game-result node (long_tail_yield.go yieldRefusedNode). Rows below were
// exported by the #1945 exporter, before it refused these yields itself:
// the grammar reads Golden Argosy's "exile each creature that crewed it"
// as "exile each creature", Zimone's Hypothesis as "return each
// creature" and Wrath of the Skies as "destroy each artifact, creature
// and enchantment". The loader keeps the stub (inert, as on prod).
const yieldGateRows = `{"name": "Wrath of the Skies", "oracle_text": "You get X {E} (energy counters), then you may pay any amount of {E}. Destroy each artifact, creature, and enchantment with mana value less than or equal to the amount of {E} paid this way.", "type_line": "Sorcery", "mana_cost": "{X}{W}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Wrath of the Skies", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you get x {e} , then you may pay any amount of {e}"], "layer": null}], "layer": null}, "raw": "you get x {e} , then you may pay any amount of {e}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy each artifact, creature, and enchantment with mana value less than or equal to the amount of {e} paid this way"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["wrath_of_the_skies"], "layer": null}, "raw": "<yield:long-tail:wrath_of_the_skies>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Zimone's Hypothesis", "oracle_text": "You may put a +1/+1 counter on a creature. Then choose odd or even. Return each creature with power of the chosen quality to its owner's hand. (Zero is even.)", "type_line": "Instant", "mana_cost": "{3}{U}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Zimone's Hypothesis", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may put a +1/+1 counter on a creature. then choose odd or even"], "layer": null}], "layer": null}, "raw": "you may put a +1/+1 counter on a creature. then choose odd or even"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}], "layer": null}, "raw": "return each creature with power of the chosen quality to its owner's hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["zimone_s_hypothesis"], "layer": null}, "raw": "<yield:long-tail:zimone_s_hypothesis>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Golden Argosy", "oracle_text": "Whenever Golden Argosy attacks, exile each creature that crewed it this turn. Return them to the battlefield tapped under their owner's control at the beginning of the next end step.\nCrew 1 (Tap any number of creatures you control with total power 1 or more: This Vehicle becomes an artifact creature until end of turn.)", "type_line": "Legendary Artifact — Vehicle", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Golden Argosy", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ attacks, exile each creature that crewed it this turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["return them to the battlefield tapped under their owner's control"], "layer": null}], "layer": null}, "raw": "return them to the battlefield tapped under their owner's control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}, {"__ast_type__": "Keyword", "name": "crew", "args": [1], "raw": "crew 1"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["golden_argosy"], "layer": null}, "raw": "<yield:long-tail:golden_argosy>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestLongTailYieldRefusesHighImpactParse(t *testing.T) {
	c, err := LoadReader(strings.NewReader(yieldGateRows))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Golden Argosy", "Zimone's Hypothesis", "Wrath of the Skies"} {
		ast, ok := c.Get(name)
		if !ok {
			t.Fatalf("%s not loaded", name)
		}
		for _, ab := range ast.Abilities {
			if _, kw := ab.(*gameast.Keyword); kw {
				continue
			}
			st, ok := ab.(*gameast.Static)
			if !ok || st.Modification == nil || st.Modification.ModKind != "custom" || !strings.HasPrefix(st.Raw, "<long-tail:") {
				t.Errorf("%s: kept a grammar ability %T next to the stub; want the stub alone", name, ab)
			}
		}
	}
}
