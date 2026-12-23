package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// conditional_effect raws whose effect half isn't a parseEffectText shape:
// "transform ~" (Growing Rites of Itlimoc 13,961 live gap obs, Storm the
// Vault …) and effects only the residual dispatcher knows. Itlimoc's row is
// verbatim prod ast_dataset.jsonl (export 2026-10-16).
const itlimocRow = `
{"name": "Growing Rites of Itlimoc // Itlimoc, Cradle of the Sun", "oracle_text": "When Growing Rites of Itlimoc enters, look at the top four cards of your library. You may reveal a creature card from among them and put it into your hand. Put the rest on the bottom of your library in any order.\nAt the beginning of your end step, if you control four or more creatures, transform Growing Rites of Itlimoc.\n(Transforms from Growing Rites of Itlimoc.)\n{T}: Add {G}.\n{T}: Add {G} for each creature you control.", "type_line": "Legendary Enchantment // Legendary Land", "mana_cost": "", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Growing Rites of Itlimoc // Itlimoc, Cradle of the Sun", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "library_top_n", "count": 1}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, look at the top four cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["creature"]}, "destination": "hand", "count": 1, "optional": true, "shuffle_after": false, "reveal": true, "rest": null}], "layer": null}, "raw": "you may reveal a creature card from among them and put it into your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "library_bottom", "args": [], "layer": null}, "raw": "put the rest on the bottom of your library in any order"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if you control four or more creatures, transform ~"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, if you control four or more creatures, transform ~"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "add_mana_per", "args": ["{G}", "creature you control"], "layer": null}, "timing_restriction": null, "raw": "{t}: add {g} for each creature you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func itlimocEndStep(t *testing.T, creatures int) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(itlimocRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Growing Rites of Itlimoc // Itlimoc, Cradle of the Sun")
	if ast == nil {
		ast, _ = corpus.Get("Growing Rites of Itlimoc")
	}
	gs := newFixtureGame(t)
	rites := addBattlefieldWithAST(gs, 0, "Growing Rites of Itlimoc", 0, 0, ast, "legendary", "enchantment")
	for i := 0; i < creatures; i++ {
		addBattlefield(gs, 0, "Bear", 2, 2, "creature")
	}
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok && tr.Trigger.Phase == "end_step" {
			PushTriggeredAbilityNode(gs, rites, tr)
		}
	}
	DrainStack(gs)
	return rites
}

func TestConditional_ItlimocTransformsWithFourCreatures(t *testing.T) {
	rites := itlimocEndStep(t, 4)
	if rites.Flags["transformed"] != 1 {
		t.Errorf("with four creatures Growing Rites should transform")
	}
	if n := rites.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}
}

func TestConditional_ItlimocStaysWithThreeCreatures(t *testing.T) {
	rites := itlimocEndStep(t, 3)
	if rites.Flags["transformed"] != 0 {
		t.Errorf("with three creatures Growing Rites must not transform")
	}
}

func TestConditional_ResidualEffectHalf(t *testing.T) {
	gs := newFixtureGame(t)
	src := addBattlefield(gs, 0, "Src", 1, 1, "enchantment")
	bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature")
	raw := "if you gained life this turn, put a +1/+1 counter on each creature you control"
	if resolveConditionalEffect(gs, src, raw) && bear.Counters["+1/+1"] != 0 {
		t.Fatalf("no life gained yet: no counters")
	}
	GainLife(gs, 0, 1, "test")
	if !resolveConditionalEffect(gs, src, raw) {
		t.Fatalf("the residual effect half should be handled")
	}
	if bear.Counters["+1/+1"] != 1 {
		t.Errorf("after gaining life the bear should get a +1/+1 counter, has %d", bear.Counters["+1/+1"])
	}
}
