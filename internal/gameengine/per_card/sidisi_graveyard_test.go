package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestSidisiGraveyard_OneZombiePerQualifyingMill(t *testing.T) {
	gs := newGame(t, 2)
	addSidisiForGraveyardTest(gs)
	gs.Seats[0].Library = []*gameengine.Card{
		addCard(gs, 0, "First creature", "creature"),
		addCard(gs, 0, "Second creature", "creature"),
	}
	gs.Seats[1].Library = []*gameengine.Card{addCard(gs, 1, "Opponent creature", "creature")}

	gameengine.MillBatch(gs, []int{1}, 1, nil)
	assertSidisiZombies(t, gs, 0)

	opened := gameengine.BeginTriggerBatch(gs)
	gameengine.MillBatch(gs, []int{0}, 2, nil)
	assertSidisiZombies(t, gs, 0)
	gameengine.EndTriggerBatch(gs, opened)
	assertSidisiZombies(t, gs, 1)
}

func TestSidisiGraveyard_IndividualLibraryMove(t *testing.T) {
	gs := newGame(t, 2)
	addSidisiForGraveyardTest(gs)
	card := addCard(gs, 0, "Creature", "creature")
	gs.Seats[0].Library = []*gameengine.Card{card}

	gameengine.MoveCard(gs, card, 0, "library", "graveyard", "test")
	assertSidisiZombies(t, gs, 1)
}

func TestSidisiGraveyard_ETBMillRedirectedToExile(t *testing.T) {
	gs := newGame(t, 2)
	sidisi := addSidisiForGraveyardTest(gs)
	restInPeace := addPerm(gs, 1, "Rest in Peace", "enchantment")
	gameengine.RegisterReplacementsForPermanent(gs, restInPeace)
	gs.Seats[0].Library = []*gameengine.Card{addCard(gs, 0, "Creature to exile", "creature")}

	gameengine.InvokeETBHook(gs, sidisi)

	if got := len(gs.Seats[0].Exile); got != 1 {
		t.Errorf("exiled %d cards, want 1", got)
	}
	assertSidisiZombies(t, gs, 0)
}

func addSidisiForGraveyardTest(gs *gameengine.GameState) *gameengine.Permanent {
	sidisi := addPerm(gs, 0, "Sidisi, Brood Tyrant", "creature", "legendary")
	sidisi.Card.BasePower, sidisi.Card.BaseToughness = 3, 3
	return sidisi
}

func assertSidisiZombies(t *testing.T, gs *gameengine.GameState, want int) {
	t.Helper()
	zombies := 0
	for _, perm := range gs.Seats[0].Battlefield {
		if perm.IsToken() && gameengine.CardHasTypeExact(perm.Card, "zombie") {
			zombies++
		}
	}
	if zombies != want {
		t.Errorf("created %d Zombie tokens, want %d", zombies, want)
	}
}
