package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestKetramoseExile_BojukaBogTriggersOnceForTwoCards(t *testing.T) {
	gs := newKetramoseExileTest(t)
	bog := addPerm(gs, 0, "Bojuka Bog", "land")
	gs.Seats[1].Graveyard = []*gameengine.Card{
		addCard(gs, 1, "First creature", "creature"),
		addCard(gs, 1, "Second creature", "creature"),
	}

	gameengine.InvokeETBHook(gs, bog)

	if got := len(gs.Seats[1].Exile); got != 2 {
		t.Errorf("exiled %d cards, want 2", got)
	}
	assertKetramoseExileResult(t, gs, 1)
}

func TestKetramoseExile_OneTriggerPerInstructionInSharedBatch(t *testing.T) {
	gs := newKetramoseExileTest(t)
	addPerm(gs, 1, "First artifact", "artifact")
	addPerm(gs, 1, "Second artifact", "artifact")
	graveyardCard := addCard(gs, 1, "Creature", "creature")
	gs.Seats[1].Graveyard = []*gameengine.Card{graveyardCard}
	source := &gameengine.Permanent{Card: &gameengine.Card{Name: "Exile spell"}, Controller: 0}

	opened := gameengine.BeginTriggerBatch(gs)
	gameengine.ResolveEffect(gs, source, &gameast.Exile{
		Target: gameast.Filter{Base: "artifact", Quantifier: "each"},
	})
	gameengine.MoveCard(gs, graveyardCard, 1, "graveyard", "exile", "test")
	assertKetramoseExileResult(t, gs, 0)
	gameengine.EndTriggerBatch(gs, opened)

	if got := len(gs.Seats[1].Exile); got != 3 {
		t.Errorf("exiled %d cards, want 3", got)
	}
	assertKetramoseExileResult(t, gs, 2)
}

func TestKetramoseExile_IgnoresTokensLibraryAndOpponentTurn(t *testing.T) {
	gs := newKetramoseExileTest(t)
	token := addPerm(gs, 1, "Horror Token", "creature", "token")
	token.Card.BasePower, token.Card.BaseToughness = 1, 1
	libraryCard := addCard(gs, 1, "Top card", "land")
	gs.Seats[1].Library = []*gameengine.Card{libraryCard}
	graveyardCard := addCard(gs, 1, "Creature", "creature")
	gs.Seats[1].Graveyard = []*gameengine.Card{graveyardCard}

	gameengine.ExilePermanent(gs, token, nil)
	gameengine.MoveCard(gs, libraryCard, 1, "library", "exile", "test")
	gs.Active = 1
	gameengine.MoveCard(gs, graveyardCard, 1, "graveyard", "exile", "test")

	assertKetramoseExileResult(t, gs, 0)
}

func newKetramoseExileTest(t *testing.T) *gameengine.GameState {
	t.Helper()
	gs := newGame(t, 2)
	gs.Active = 0
	ketramose := addPerm(gs, 0, "Ketramose, the New Dawn", "creature", "legendary")
	ketramose.Card.BasePower, ketramose.Card.BaseToughness = 4, 4
	gs.Seats[0].Life = 40
	gs.Seats[0].Library = []*gameengine.Card{
		addCard(gs, 0, "First draw", "land"),
		addCard(gs, 0, "Second draw", "land"),
		addCard(gs, 0, "Third draw", "land"),
	}
	return gs
}

func assertKetramoseExileResult(t *testing.T, gs *gameengine.GameState, want int) {
	t.Helper()
	player := gs.Seats[0]
	if got := len(player.Hand); got != want {
		t.Errorf("drew %d cards, want %d", got, want)
	}
	if got := player.Life; got != 40-want {
		t.Errorf("life = %d, want %d", got, 40-want)
	}
}
