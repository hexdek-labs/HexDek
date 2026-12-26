package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r15 g1401 #181: Kolaghan's Command chose modes [0 1] with an empty
// graveyard, so "Return target creature card from your graveyard to your
// hand" had no legal target, and the cast went through with
// target_count=0. Verbatim prod row.
const kolaghansCommandRow = `{"name": "Kolaghan's Command", "oracle_text": "Choose two —\n• Return target creature card from your graveyard to your hand.\n• Target player discards a card.\n• Destroy target artifact.\n• Kolaghan's Command deals 2 damage to any target.", "type_line": "Instant", "mana_cost": "{1}{B}{R}", "cmc": 3.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Kolaghan's Command", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose two — • return target creature card from your graveyard to your hand. ; • target player discards a card. ; • destroy target artifact. ; • ~ deals 2 damage to any target"], "layer": null}, "raw": "choose two — • return target creature card from your graveyard to your hand. ; • target player discards a card. ; • destroy target artifact. ; • ~ deals 2 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestKolaghansCommand_NoGraveyardModeWithEmptyGraveyard(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(kolaghansCommandRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Kolaghan's Command")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 15, 0, "beginning", "upkeep"
	for seat := 1; seat < 4; seat++ {
		for i := 0; i < 3; i++ {
			gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, &Card{Name: "Held", Owner: seat, Types: []string{"instant"}})
		}
	}
	card := &Card{Name: "Kolaghan's Command", Owner: 0, Types: []string{"instant"}, TypeLine: "instant", AST: ast, CMC: 3, ManaCostString: "{1}{B}{R}"}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "B", 1, "test")
	AddMana(gs, gs.Seats[0], "R", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 1, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	var modes []int
	for _, e := range gs.EventLog {
		if e.Kind == "modal_modes_chosen" && e.Source == "Kolaghan's Command" {
			modes, _ = e.Details["modes"].([]int)
		}
	}
	for _, m := range modes {
		if m == 0 {
			t.Fatalf("modes %v include the graveyard-return mode with an empty graveyard", modes)
		}
	}
	if len(modes) != 2 {
		t.Fatalf("modes %v, want two legal modes", modes)
	}
}
