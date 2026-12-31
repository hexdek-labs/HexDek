package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestSyrKonradLookback_DiesWithOthersInWrath(t *testing.T) {
	gs := newGame(t, 4)
	konrad, others := addSyrKonradDeathGroup(gs)
	resolveBoardWipe(t, gs, "Wrath of God", 3) // seat 3: its graveyard holds only the Wrath

	assertSyrKonradDeathGroup(t, gs, konrad, others)
	assertSyrKonradDamage(t, gs, 2)
}

func TestSyrKonradLookback_DiesWithOthersInOneStateBasedPass(t *testing.T) {
	gs := newGame(t, 4)
	konrad, others := addSyrKonradDeathGroup(gs)
	konrad.Card.BaseToughness = -1
	others[0].MarkedDamage = 2
	others[1].MarkedDamage = 1
	others[1].Flags = map[string]int{"deathtouch_damaged": 1}

	gameengine.StateBasedActions(gs)

	assertSyrKonradDeathGroup(t, gs, konrad, others)
	assertSyrKonradDamage(t, gs, 2)
}

func TestSyrKonradLookback_SeparateDeathsDoNotShareSnapshot(t *testing.T) {
	gs := newGame(t, 4)
	konrad, others := addSyrKonradDeathGroup(gs)
	opened := gameengine.BeginTriggerBatch(gs)
	gameengine.DestroyPermanent(gs, konrad, nil)
	for _, perm := range others {
		gameengine.DestroyPermanent(gs, perm, nil)
	}
	gameengine.EndTriggerBatch(gs, opened)

	assertSyrKonradDeathGroup(t, gs, konrad, others)
	assertSyrKonradDamage(t, gs, 0)
}

func addSyrKonradDeathGroup(gs *gameengine.GameState) (*gameengine.Permanent, []*gameengine.Permanent) {
	konrad := addPerm(gs, 0, "Syr Konrad, the Grim", "creature", "legendary")
	konrad.Card.BasePower, konrad.Card.BaseToughness = 5, 4
	first := addPerm(gs, 1, "First creature", "creature")
	second := addPerm(gs, 2, "Second creature", "creature")
	first.Card.BasePower, first.Card.BaseToughness = 2, 2
	second.Card.BasePower, second.Card.BaseToughness = 2, 2
	return konrad, []*gameengine.Permanent{first, second}
}

func assertSyrKonradDeathGroup(t *testing.T, gs *gameengine.GameState, konrad *gameengine.Permanent, others []*gameengine.Permanent) {
	t.Helper()
	for _, perm := range append([]*gameengine.Permanent{konrad}, others...) {
		graveyard := gs.Seats[perm.Owner].Graveyard
		if len(graveyard) != 1 || graveyard[0] != perm.Card {
			t.Errorf("%s did not die", perm.Card.DisplayName())
		}
	}
}
