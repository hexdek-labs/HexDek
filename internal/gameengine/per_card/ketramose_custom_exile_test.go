package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestKetramoseCustomExile_RakdosCharmGroupsGraveyard(t *testing.T) {
	gs := newKetramoseExileTest(t)
	gs.Seats[1].Graveyard = []*gameengine.Card{
		addCard(gs, 1, "First creature", "creature"),
		addCard(gs, 1, "Second creature", "creature"),
	}

	rakdosCharmResolve(gs, &gameengine.StackItem{Controller: 0})

	if got := len(gs.Seats[1].Exile); got != 2 {
		t.Errorf("exiled %d cards, want 2", got)
	}
	assertKetramoseExileResult(t, gs, 1)
}

func TestKetramoseCustomExile_MercilessEvictionGroupsPermanents(t *testing.T) {
	gs := newKetramoseExileTest(t)
	addPerm(gs, 1, "First artifact", "artifact")
	addPerm(gs, 1, "Second artifact", "artifact")

	mercilessEvictionResolve(gs, &gameengine.StackItem{Controller: 0})

	if got := len(gs.Seats[1].Exile); got != 2 {
		t.Errorf("exiled %d cards, want 2", got)
	}
	assertKetramoseExileResult(t, gs, 1)
}

func TestKetramoseCustomExile_FarewellGraveyardsAreOneInstruction(t *testing.T) {
	gs := newKetramoseExileTest(t)
	// This fixture uses only the observer ability and keeps its source out
	// of Farewell's artifact, creature, and enchantment modes.
	gs.Seats[0].Battlefield[0].Card.Types = []string{"land"}
	gs.Seats[0].Graveyard = []*gameengine.Card{addCard(gs, 0, "Own creature", "creature")}
	gs.Seats[1].Graveyard = []*gameengine.Card{addCard(gs, 1, "Opponent creature", "creature")}

	farewellResolve(gs, &gameengine.StackItem{Controller: 0})

	if ours, theirs := len(gs.Seats[0].Exile), len(gs.Seats[1].Exile); ours != 1 || theirs != 1 {
		t.Errorf("exiled %d and %d cards, want 1 each", ours, theirs)
	}
	assertKetramoseExileResult(t, gs, 1)
}

func TestKetramoseCustomExile_ForageGroupsThreeCards(t *testing.T) {
	gs := newKetramoseExileTest(t)
	gs.Seats[0].Graveyard = []*gameengine.Card{
		addCard(gs, 0, "First creature", "creature"),
		addCard(gs, 0, "Second creature", "creature"),
		addCard(gs, 0, "Third creature", "creature"),
	}

	if !gameengine.Forage(gs, 0, "Test forage") {
		t.Fatal("expected forage to exile three cards")
	}
	if got := len(gs.Seats[0].Exile); got != 3 {
		t.Errorf("exiled %d cards, want 3", got)
	}
	assertKetramoseExileResult(t, gs, 1)
}
