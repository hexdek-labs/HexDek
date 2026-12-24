package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// mistyRainforestAST is the corpus parse (ast_dataset.jsonl) of
// "{T}, Pay 1 life, Sacrifice this land: Search your library for a Forest
// or Island card, put it onto the battlefield, then shuffle."
func mistyRainforestAST() *gameast.CardAST {
	life := 1
	return &gameast.CardAST{Name: "Misty Rainforest", Abilities: []gameast.Ability{
		&gameast.Activated{
			Cost: gameast.Cost{Tap: true, PayLife: &life, Sacrifice: &gameast.Filter{Base: "this", Quantifier: "one"}},
			Effect: &gameast.Tutor{
				Query:        gameast.Filter{Base: "forest or island_card", Quantifier: "one"},
				Destination:  "battlefield",
				Count:        *gameast.NumInt(1),
				ShuffleAfter: true,
			},
		},
	}}
}

// Tape g58 #382-#401: cracking Misty Rainforest put BOTH Stomping Ground
// (the per_card handler) and a Forest (the printed AST tutor) onto the
// battlefield, and the handler paid the 1 life a second time. One fetch
// is one land for one life.
func TestFetchland_ActivatedThroughStack_OneLandOneLife(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	seat := gs.Seats[0]
	seat.Life = 40
	misty := addPerm(gs, 0, "Misty Rainforest", "land")
	misty.Card.AST = mistyRainforestAST()
	seat.Library = []*gameengine.Card{
		{Name: "Forest", Owner: 0, Types: []string{"basic", "land", "forest"}},
		{Name: "Island", Owner: 0, Types: []string{"basic", "land", "island"}},
		{Name: "Lightning Bolt", Owner: 0, Types: []string{"instant"}},
	}

	if err := gameengine.ActivateAbility(gs, 0, misty, 0, nil); err != nil {
		t.Fatalf("activation failed: %v", err)
	}

	lands := 0
	for _, p := range seat.Battlefield {
		if p.Card.DisplayName() == "Misty Rainforest" {
			t.Error("Misty Rainforest should be sacrificed")
		}
		lands++
	}
	if lands != 1 {
		t.Errorf("%d lands on the battlefield after one fetch, want 1", lands)
	}
	if len(seat.Library) != 2 {
		t.Errorf("library %d after one fetch, want 2", len(seat.Library))
	}
	if seat.Life != 39 {
		t.Errorf("life %d after one fetch, want 39", seat.Life)
	}
}
