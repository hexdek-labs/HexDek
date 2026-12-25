package tournament

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape review r5 (#1465 pattern 2): Deflecting Swat ("You may choose new
// targets for target spell or ability") was cast in an end step with an
// empty stack. The instant-speed castable list skipped the target gates
// the main-phase list applies. Row is the verbatim prod ast_dataset.jsonl
// entry.
const deflectingSwatRow = `{"name": "Deflecting Swat", "oracle_text": "If you control a commander, you may cast this spell without paying its mana cost.\nYou may choose new targets for target spell or ability.", "type_line": "Instant", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Deflecting Swat", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["if you control a commander"], "layer": null}, "raw": "if you control a commander, you may cast this spell without paying its mana cost"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may choose new targets for target spell or ability"], "layer": null}], "layer": null}, "raw": "you may choose new targets for target spell or ability"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestInstantCastableList_DeflectingSwatNeedsAStackObject(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(deflectingSwatRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Deflecting Swat")
	gs := canonGame(2)
	seat := gs.Seats[0]
	card := &gameengine.Card{Name: "Deflecting Swat", Owner: 0, Types: []string{"instant"}, TypeLine: "Instant",
		ManaCostString: "{2}{R}", CMC: 3, Colors: []string{"R"}, AST: ast}
	seat.Hand = []*gameengine.Card{card}
	seat.Mana = &gameengine.ColoredManaPool{}
	gameengine.AddMana(gs, seat, "R", 3, "test Mountains")
	offered := func() bool {
		for _, x := range buildInstantCastableList(gs, 0) {
			if x == card {
				return true
			}
		}
		return false
	}
	if offered() {
		t.Fatalf("Deflecting Swat offered at instant speed with an empty stack")
	}
	gs.Stack = append(gs.Stack, &gameengine.StackItem{Controller: 1,
		Card: &gameengine.Card{Name: "Lightning Bolt", Owner: 1, Types: []string{"instant"}}})
	if !offered() {
		t.Errorf("Deflecting Swat not offered with a spell on the stack")
	}
}
