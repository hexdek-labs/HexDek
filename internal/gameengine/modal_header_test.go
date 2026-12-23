package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// modal_header_typed — "choose one / up to one —" abilities with bulleted
// modes. Rows are verbatim prod ast_dataset.jsonl entries (2026-10-16).
const modalHeaderRows = `
{"name": "Dreamshackle Geist", "oracle_text": "Flying\nAt the beginning of combat on your turn, choose up to one —\n• Tap target creature.\n• Target creature doesn't untap during its controller's next untap step.", "type_line": "Creature — Spirit", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Dreamshackle Geist", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "combat_start_yours", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "modal_header_typed", "args": ["up_to", 1], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of combat on your turn, choose up to one -"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "• tap target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "• target creature doesn't untap during its controller's next untap step"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "SOLDIER Military Program", "oracle_text": "At the beginning of combat on your turn, choose one. If you control a commander, you may choose both instead.\n• Create a 1/1 white Soldier creature token.\n• Put a +1/+1 counter on each of up to two Soldiers you control.", "type_line": "Enchantment", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "SOLDIER Military Program", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "combat_start_yours", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "modal_header_typed", "args": [1], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of combat on your turn, choose one"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["if you control a commander"], "layer": null}, "raw": "if you control a commander, you may choose both instead"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["white", "soldier"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "• create a 1/1 white soldier creature token"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "of", "quantifier": "each", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "• put a +1/+1 counter on each of up to two soldiers you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Aetheric Amplifier", "oracle_text": "{T}: Add one mana of any color.\n{4}, {T}: Choose one. Activate only as a sorcery.\n• Double the number of each kind of counter on target permanent.\n• Double the number of each kind of counter you have.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Aetheric Amplifier", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{4}", "generic": 4, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "modal_header_typed", "args": [1], "layer": null}, "timing_restriction": "sorcery", "raw": "{4}, {t}: choose one"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "double", "count": 1, "counter_kind": "all", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "• double the number of each kind of counter on target permanent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["modal-option: double the number of each kind of counter you have"], "layer": null}], "layer": null}, "raw": "• double the number of each kind of counter you have"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func modalPerm(t *testing.T, gs *GameState, name string, types ...string) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(modalHeaderRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return addBattlefieldWithAST(gs, 0, name, 2, 2, ast, types...)
}

func firstHeaderTrigger(p *Permanent) *gameast.Triggered {
	for _, ab := range p.Card.AST.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok && isModalHeaderEffect(tr.Effect) {
			return tr
		}
	}
	return nil
}

func TestModalHeader_DreamshackleGeistTapsAnOpposingCreature(t *testing.T) {
	gs := newFixtureGame(t)
	geist := modalPerm(t, gs, "Dreamshackle Geist", "creature", "spirit")
	opp := addBattlefield(gs, 1, "Opp Bears", 3, 3, "creature")
	PushTriggeredAbilityNode(gs, geist, firstHeaderTrigger(geist))
	DrainStack(gs)
	if !opp.Tapped {
		t.Errorf("Dreamshackle Geist's mode should tap the opposing creature")
	}
	if n := geist.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}
}

func TestModalHeader_SoldierProgramMakesOneToken(t *testing.T) {
	gs := newFixtureGame(t)
	prog := modalPerm(t, gs, "SOLDIER Military Program", "enchantment")
	before := len(gs.Seats[0].Battlefield)
	PushTriggeredAbilityNode(gs, prog, firstHeaderTrigger(prog))
	DrainStack(gs)
	if got := len(gs.Seats[0].Battlefield) - before; got != 1 {
		t.Errorf("choose one: SOLDIER Military Program should make exactly one Soldier, made %d", got)
	}
}

func TestModalHeader_ContinuationDoesNotRunAllModes(t *testing.T) {
	gs := newFixtureGame(t)
	amp := modalPerm(t, gs, "Aetheric Amplifier", "artifact")
	for i, ab := range amp.Card.AST.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && isModalHeaderEffect(a.Effect) {
			if got := continuationEffects(amp.Card.AST, i); len(got) != 0 {
				t.Errorf("a modal header's modes must not be treated as continuation sentences (%d)", len(got))
			}
		}
	}
}
