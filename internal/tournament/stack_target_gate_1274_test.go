package tournament

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1274 — Imp's Mischief ("Change the target of target spell with a single
// target") was offered and cast with an empty stack (tape g58 #729-#736).
// Row is the verbatim prod ast_dataset.jsonl entry (2026-12-23 export).
const impsMischiefRow = `{"name": "Imp's Mischief", "oracle_text": "Change the target of target spell with a single target. You lose life equal to that spell's mana value.", "type_line": "Instant", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Imp's Mischief", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "change_target", "args": [], "layer": null}], "layer": null}, "raw": "change the target of target spell with a single target"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you lose life equal to that spell's mana value"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestStackTargetGate_ImpsMischiefNeedsASpell(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(impsMischiefRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Imp's Mischief")
	gs := canonGame(2)
	seat := gs.Seats[0]
	card := &gameengine.Card{Name: "Imp's Mischief", Owner: 0, Types: []string{"instant"}, TypeLine: "Instant",
		ManaCostString: "{1}{B}", CMC: 2, Colors: []string{"B"}, AST: ast}
	seat.Hand = []*gameengine.Card{card}
	seat.Mana = &gameengine.ColoredManaPool{}
	gameengine.AddMana(gs, seat, "B", 3, "test Swamps")
	offered := func() bool {
		for _, x := range buildCastableList(gs, 0) {
			if x == card {
				return true
			}
		}
		return false
	}
	if offered() {
		t.Fatalf("Imp's Mischief offered with an empty stack")
	}
	gs.Stack = append(gs.Stack, &gameengine.StackItem{Controller: 1,
		Card: &gameengine.Card{Name: "Lightning Bolt", Owner: 1, Types: []string{"instant"}}})
	if !offered() {
		t.Errorf("Imp's Mischief not offered with a spell on the stack")
	}
}
