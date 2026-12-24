package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "The Ring tempts you." on an instant or sorcery exports as a bare Keyword
// next to the spell's typed body, and the spell body skipped Keywords, so
// Ringsight and Soothing of Sméagol never tempted (tape r3 g201 #1153,
// g206 #563-#564, #738-#740). Rows are verbatim prod ast_dataset.jsonl
// entries.
const ringSpellRows = `
{"name": "Soothing of Sméagol", "oracle_text": "Return target nontoken creature to its owner's hand. The Ring tempts you.", "type_line": "Instant", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Soothing of Sméagol", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": true, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}], "layer": null}, "raw": "return target nontoken creature to its owner's hand"}, {"__ast_type__": "Keyword", "name": "the ring tempts you", "args": [], "raw": "the ring tempts you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ringsight", "oracle_text": "The Ring tempts you. Search your library for a card that shares a color with a legendary creature you control, reveal it, put it into your hand, then shuffle.", "type_line": "Sorcery", "mana_cost": "{1}{U}{B}", "cmc": 3.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "Ringsight", "abilities": [{"__ast_type__": "Keyword", "name": "the ring tempts you", "args": [], "raw": "the ring tempts you"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["a card that shares a color with a legendary creature you control, reveal it"]}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}], "layer": null}, "raw": "search your library for a card that shares a color with a legendary creature you control, reveal it, put it into your hand, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func ringSpellAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(ringSpellRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

// Soothing of Sméagol: the keyword follows the bounce.
func TestRingSpell_SoothingOfSmeagolTempts(t *testing.T) {
	gs := sbGame(t)
	addBattlefield(gs, 0, "Nazgûl", 1, 2, "creature", "wraith", "knight")
	opp := addBattlefield(gs, 1, "Pinnacle Emissary", 3, 3, "artifact", "creature")
	card := &Card{Name: "Soothing of Sméagol", Owner: 0, Types: []string{"instant"},
		ManaCostString: "{1}{U}", CMC: 2, AST: ringSpellAST(t, "Soothing of Sméagol")}
	sbCast(t, gs, card, 2)
	if lvl := gs.Seats[0].Flags["ring_level"]; lvl != 1 {
		t.Errorf("ring level %d after Soothing of Sméagol, want 1", lvl)
	}
	_ = opp
}

// Ringsight: the keyword comes before the tutor.
func TestRingSpell_RingsightTempts(t *testing.T) {
	gs := sbGame(t)
	addBattlefield(gs, 0, "Lord of the Nazgûl", 4, 4, "creature", "wraith", "noble")
	card := &Card{Name: "Ringsight", Owner: 0, Types: []string{"sorcery"},
		ManaCostString: "{1}{U}{B}", CMC: 3, AST: ringSpellAST(t, "Ringsight")}
	sbCast(t, gs, card, 3)
	if lvl := gs.Seats[0].Flags["ring_level"]; lvl != 1 {
		t.Errorf("ring level %d after Ringsight, want 1", lvl)
	}
}
