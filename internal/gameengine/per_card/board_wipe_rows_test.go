package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Wrath of God and Damnation have no handler: "Destroy all creatures. They
// can't be regenerated." resolves from the card's own text (the destroy
// body plus its no_regen_tail sentence). These tests cast the verbatim
// export rows through the stack.
const wrathRows = `{"name": "Wrath of God", "oracle_text": "Destroy all creatures. They can't be regenerated.", "type_line": "Sorcery", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Wrath of God", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy all creatures"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_regen_tail", "args": [], "layer": null}, "raw": "they can't be regenerated"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Damnation", "oracle_text": "Destroy all creatures. They can't be regenerated.", "type_line": "Sorcery", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Damnation", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy all creatures"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_regen_tail", "args": [], "layer": null}, "raw": "they can't be regenerated"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

// resolveBoardWipe puts the named sweeper on the stack for controller and
// resolves it.
func resolveBoardWipe(t *testing.T, gs *gameengine.GameState, name string, controller int) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(wrathRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	card := &gameengine.Card{Name: name, Owner: controller, AST: ast, Types: []string{"sorcery"}}
	gameengine.PushStackItem(gs, &gameengine.StackItem{Kind: "spell", Card: card, Controller: controller,
		Effect: gameengine.CollectSpellEffectOf(card)})
	gameengine.ResolveStackTop(gs)
}
