package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1442: orphan-header modal spells evaluated only the "if you control a
// commander, choose both instead" upgrade. Every other "if <condition>,
// [you may] choose both / any number / two instead" (kicked Inscriptions,
// Molten Collapse's descend, Flame of Anor's Wizard) kept picking one.
// Rows are verbatim prod ast_dataset.jsonl entries.
const modalInsteadRows = `
{"name": "Flame of Anor", "oracle_text": "Choose one. If you control a Wizard as you cast this spell, you may choose two instead.\n• Target player draws two cards.\n• Destroy target artifact.\n• Flame of Anor deals 5 damage to target creature.", "type_line": "Instant", "mana_cost": "{1}{U}{R}", "cmc": 3.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Flame of Anor", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "modal_header_orphan", "args": ["choose one"], "layer": null}, "raw": "choose one"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "controls_permanent", "args": ["a", "wizard as you cast this spell"], "layer": null}, "you may choose two instead"], "layer": null}, "raw": "if you control a wizard as you cast this spell, you may choose two instead"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "• target player draws two cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "• destroy target artifact"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 5, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "• ~ deals 5 damage to target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Inscription of Insight", "oracle_text": "Kicker {2}{U}{U}\nChoose one. If this spell was kicked, choose any number instead.\n• Return up to two target creatures to their owners' hands.\n• Scry 2, then draw two cards.\n• Target player creates an X/X blue Illusion creature token, where X is the number of cards in their hand.", "type_line": "Sorcery", "mana_cost": "{3}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Inscription of Insight", "abilities": [{"__ast_type__": "Keyword", "name": "kicker", "args": ["{2}{u}{u}"], "raw": "kicker {2}{u}{u}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "modal_header_orphan", "args": ["choose one"], "layer": null}, "raw": "choose one"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_mode_check", "args": ["kicked"], "layer": null}, "choose any number instead"], "layer": null}, "raw": "if this spell was kicked, choose any number instead"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "up_to_n", "count": 2, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}], "layer": null}, "raw": "• return up to two target creatures to their owners' hands"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Scry", "kind": "scry", "count": 2}, {"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}], "layer": null}, "raw": "• scry 2, then draw two cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target player creates an x/x blue illusion creature token, where x is the number of cards in their hand"], "layer": null}], "layer": null}, "raw": "• target player creates an x/x blue illusion creature token, where x is the number of cards in their hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Molten Collapse", "oracle_text": "Choose one. If you descended this turn, you may choose both instead. (You descended if a permanent card was put into your graveyard from anywhere.)\n• Destroy target creature or planeswalker.\n• Destroy target noncreature, nonland permanent with mana value 1 or less.", "type_line": "Sorcery", "mana_cost": "{B}{R}", "cmc": 2.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Molten Collapse", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "modal_header_orphan", "args": ["choose one"], "layer": null}, "raw": "choose one"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["you descended this turn", "you may choose both instead"], "layer": null}, "raw": "if you descended this turn, you may choose both instead"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "• destroy target creature or planeswalker"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "noncreature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "• destroy target noncreature, nonland permanent with mana value 1 or less"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func modalInsteadBody(t *testing.T, name string) gameast.Effect {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(modalInsteadRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return orphanModalSpellBody(ast)
}

func TestOrphanModal_InsteadConditionsUpgradeThePick(t *testing.T) {
	cases := []struct {
		name     string
		condKind string
		base     int
		upgraded int
	}{
		{"Flame of Anor", "you_control", 1, 2},
		{"Inscription of Insight", "kicked", 1, 3},
		{"Molten Collapse", "descended_this_turn", 1, 2},
	}
	for _, c := range cases {
		cond, ok := modalInsteadBody(t, c.name).(*gameast.Conditional)
		if !ok {
			t.Errorf("%s: body is %T, want a Conditional on its 'choose ... instead' condition", c.name, modalInsteadBody(t, c.name))
			continue
		}
		if cond.Condition == nil || cond.Condition.Kind != c.condKind {
			t.Errorf("%s: condition %+v, want kind %q", c.name, cond.Condition, c.condKind)
		}
		body, _ := cond.Body.(*gameast.Choice)
		els, _ := cond.ElseBody.(*gameast.Choice)
		if body == nil || els == nil || body.Pick.Int != c.upgraded || els.Pick.Int != c.base {
			t.Errorf("%s: want pick %d when the condition holds, else %d", c.name, c.upgraded, c.base)
		}
	}
}

// "if this spell was kicked" is asked while the spell resolves, from a
// synthetic permanent with no flags: the kick lives on the resolving
// StackItem's CostMeta.
func TestKickedCondition_ReadsResolvingSpell(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(23)), nil)
	card := &Card{Name: "Inscription of Insight", Owner: 0, Types: []string{"sorcery"}}
	src := &Permanent{Card: card, Controller: 0, Owner: 0, Flags: map[string]int{}}
	item := &StackItem{Controller: 0, Card: card}
	StampKickResult(item, 1)
	gs.resolvingItems = append(gs.resolvingItems, item)
	if !evalCondition(gs, src, &gameast.Condition{Kind: "kicked", Args: []interface{}{1}}) {
		t.Error("a kicked resolving spell read as not kicked")
	}
	StampKickResult(item, 0)
	if evalCondition(gs, src, &gameast.Condition{Kind: "kicked", Args: []interface{}{1}}) {
		t.Error("an unkicked resolving spell read as kicked")
	}
}
