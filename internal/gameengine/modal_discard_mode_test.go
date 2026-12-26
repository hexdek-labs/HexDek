package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r15 g1401 #181: Kolaghan's Command chose "Target player discards a
// card" and nobody discarded; the mode fell through to the residual
// dispatcher and did nothing. Verbatim prod row.
const kolaghansDiscardRow = `{"name": "Kolaghan's Command", "oracle_text": "Choose two —\n• Return target creature card from your graveyard to your hand.\n• Target player discards a card.\n• Destroy target artifact.\n• Kolaghan's Command deals 2 damage to any target.", "type_line": "Instant", "mana_cost": "{1}{B}{R}", "cmc": 3.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Kolaghan's Command", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose two — • return target creature card from your graveyard to your hand. ; • target player discards a card. ; • destroy target artifact. ; • ~ deals 2 damage to any target"], "layer": null}, "raw": "choose two — • return target creature card from your graveyard to your hand. ; • target player discards a card. ; • destroy target artifact. ; • ~ deals 2 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestModalDiscardMode_KolaghansCommandMakesAnOpponentDiscard(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(kolaghansDiscardRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Kolaghan's Command")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 15, 0, "main", "precombat_main"
	sizes := map[int]int{1: 2, 2: 4, 3: 2}
	for seat, n := range sizes {
		for i := 0; i < n; i++ {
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
	DrainStack(gs)
	total := 0
	for seat, n := range sizes {
		total += n - len(gs.Seats[seat].Hand)
	}
	if total != 1 {
		t.Fatalf("opponents discarded %d cards in total, want 1 from the discard mode", total)
	}
	if got := len(gs.Seats[2].Hand); got != 3 {
		t.Fatalf("seat 2 (the biggest hand) has %d cards, want 3", got)
	}
}
