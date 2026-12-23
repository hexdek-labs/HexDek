package tournament

import (
	"slices"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestSylvanLibrarySelection_CanReturnNormalDraw(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	gs.Active, gs.Turn = 0, 17
	gs.Phase, gs.Step = "beginning", "draw"
	player := gs.Seats[0]
	player.Life = 40
	normal := &gameengine.Card{Name: "Forest", Types: []string{"land"}}
	threat := &gameengine.Card{Name: "Bruvac the Grandiloquent", CMC: 3}
	secondLand := &gameengine.Card{Name: "Island", Types: []string{"land"}}
	old := &gameengine.Card{Name: "Swamp", Types: []string{"land"}}
	player.Hand = []*gameengine.Card{old}
	player.Library = []*gameengine.Card{normal, threat, secondLand}
	player.Battlefield = []*gameengine.Permanent{{
		Card: &gameengine.Card{Name: "Sylvan Library", Types: []string{"enchantment"}},
	}}

	gameengine.DrawForTurn(gs, 0)
	gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
	drainStack(gs)

	if !slices.Equal(player.Hand, []*gameengine.Card{old, threat}) || player.Life != 40 {
		t.Fatalf("Library should keep the threat for free, hand=%v life=%d", player.Hand, player.Life)
	}
	if !slices.Equal(player.Library, []*gameengine.Card{normal, secondLand}) {
		t.Fatalf("Library did not return the two lands in order: %v", player.Library)
	}
}

func TestSylvanLibrarySelection_TracksOnlyCurrentDrawnHandObjects(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	player := gs.Seats[0]
	prior := &gameengine.Card{Name: "Prior"}
	returned := &gameengine.Card{Name: "Returned"}
	kept := &gameengine.Card{Name: "Kept"}
	player.Library = []*gameengine.Card{prior, returned, kept}
	gameengine.DrawForTurn(gs, 0)
	gs.Turn++
	gameengine.DrawN(gs, 0, 2, nil)
	gameengine.MoveCard(gs, returned, 0, "hand", "graveyard", "discard")
	gameengine.MoveCard(gs, returned, 0, "graveyard", "hand", "return")
	if got := gs.CardsDrawnIntoHandThisTurn(0); !slices.Equal(got, []*gameengine.Card{kept}) {
		t.Fatalf("eligible cards = %v, want only the current draw still in hand", got)
	}
}
