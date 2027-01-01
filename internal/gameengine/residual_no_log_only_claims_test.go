package gameengine

import (
	"math/rand"
	"testing"
)

// Seven residual matchers only logged an event and reported the sentence as
// done ("creatures your opponents control get -2/-2 until end of turn
// instead", "you may choose new targets for it", "return target card from
// your graveyard to your hand ..."): nothing happened, and the census
// counted the card as read. An unread sentence now reports unread. 4 seats.
func TestResidual_NoLogOnlyClaims(t *testing.T) {
	for _, raw := range []string{
		"creatures your opponents control get -2/-2 until end of turn instead",
		"you may choose new targets for it",
		"return target card from your graveyard to your hand if it shares a card type with the card exiled this way",
		"target creature deals damage to itself equal to its power",
		"exile ~ with three time counters on it",
		"you lose 1 life for each card in your hand, plus one",
		"extra land",
	} {
		gs := NewGameState(4, rand.New(rand.NewSource(8)), nil)
		src := addBattlefield(gs, 0, "Source", 1, 1, "creature")
		if resolveResidualByText(gs, src, raw) {
			t.Errorf("%q reported done; nothing reads it", raw)
		}
	}
}
