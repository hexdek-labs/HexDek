package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Sundial of the Infinite through the live dispatcher (22,056 gap obs):
// the handler returned silently on "src.Tapped" after the dispatcher paid
// {1},{T}, and the AST end_the_turn node was unhandled. Verbatim prod row.
const sundialRow = `
{"name": "Sundial of the Infinite", "oracle_text": "{1}, {T}: End the turn. Activate only during your turn. (Exile all spells and abilities from the stack. Discard down to your maximum hand size. Damage wears off, and \"this turn\" and \"until end of turn\" effects end.)", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Sundial of the Infinite", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "end_the_turn", "args": [], "layer": null}, "timing_restriction": "activate only during your turn", "raw": "{1}, {t}: end the turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestSundial_LiveActivationEndsTheTurn(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(sundialRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Sundial of the Infinite")
	gs := newGame(t, 2)
	sundial := addPerm(gs, 0, "Sundial of the Infinite", "artifact")
	sundial.Card.AST = ast
	gs.Active = 0
	gs.Seats[0].ManaPool = 1
	idx := -1
	for i, ab := range ast.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			idx = i
		}
	}
	if err := gameengine.ActivateAbility(gs, 0, sundial, idx, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	if gs.Flags["turn_ending_now"] != 1 {
		t.Errorf("Sundial should end the turn (turn_ending_now unset)")
	}
	if gs.Seats[0].ManaPool != 0 {
		t.Errorf("Sundial should cost exactly {1}; pool = %d", gs.Seats[0].ManaPool)
	}
	if n := sundial.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}
}
