package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "counter target A, B, or C spell": the exporter keeps only the first
// type (Swan Song: base enchantment), so the counter could not target the
// instants and sorceries it names (MAS decision board protect-the-winner).
// The loader records the list (astload counter_spell_type_list.go) and the
// counter matcher reads it. Quash ("counter target instant or sorcery
// spell") is the sibling off the benchmark.
func TestCounterTypeList(t *testing.T) {
	line := `{"name": "Quash", "type_line": "Instant", "oracle_text": "Counter target instant or sorcery spell.", "ast": {"__ast_type__": "CardAST", "name": "Quash", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "instant", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target instant or sorcery spell"}], "parse_errors": [], "fully_parsed": true, "faces": []}}`
	corpus, err := astload.LoadReader(strings.NewReader(line + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Quash")
	if !ok {
		t.Fatal("Quash not loaded")
	}
	quash := &Card{Name: "Quash", Types: []string{"instant"}, AST: ast}
	counter := CounterSpellEffectOf(quash)
	sorcery := &StackItem{Kind: "spell", Controller: 1, Card: &Card{Name: "Wrath of God", Types: []string{"sorcery"}}}
	instant := &StackItem{Kind: "spell", Controller: 1, Card: &Card{Name: "Lightning Bolt", Types: []string{"instant"}}}
	creature := &StackItem{Kind: "spell", Controller: 1, Card: &Card{Name: "Grizzly Bears", Types: []string{"creature"}}}
	if !CounterCanTarget(counter, sorcery) {
		t.Fatal("Quash counters a sorcery")
	}
	if !CounterCanTarget(counter, instant) {
		t.Fatal("Quash counters an instant")
	}
	if CounterCanTarget(counter, creature) {
		t.Fatal("Quash does not counter a creature spell")
	}
}
