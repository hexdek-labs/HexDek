package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1513: about 30 per_card handlers built a token Card literal and called
// enterBattlefieldWithETB directly, so token doublers (Doubling Season,
// Parallel Lives) and the token_created observers never saw the token.
// They now mint through mintTokens. A representative sample, each under
// Doubling Season in a 4-seat game: the handler's token is doubled, and a
// keyword the handler gives its token lands on every copy.

func withDoublingSeason(t *testing.T, gs *gameengine.GameState, seat int) {
	t.Helper()
	ds := addPerm(gs, seat, "Doubling Season", "enchantment")
	gameengine.RegisterReplacementsForPermanent(gs, ds)
}

func namedTokens(gs *gameengine.GameState, seat int, name string) []*gameengine.Permanent {
	var out []*gameengine.Permanent
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsToken() && p.Card != nil && p.Card.DisplayName() == name {
			out = append(out, p)
		}
	}
	return out
}

func TestRawTokenSites1513_SarcomancyZombieIsDoubled(t *testing.T) {
	gs := newGame(t, 4)
	withDoublingSeason(t, gs, 2)
	sarc := addPerm(gs, 2, "Sarcomancy", "enchantment")
	sarcomancyETB(gs, sarc)
	if got := len(namedTokens(gs, 2, "Zombie Token")); got != 2 {
		t.Fatalf("Sarcomancy under Doubling Season made %d Zombie(s), want 2", got)
	}
}

func TestRawTokenSites1513_BreyaThoptersAllFly(t *testing.T) {
	gs := newGame(t, 4)
	withDoublingSeason(t, gs, 1)
	breya := addPerm(gs, 1, "Breya, Etherium Shaper", "legendary", "artifact", "creature")
	breyaEtheriumShaperETB(gs, breya)
	thopters := namedTokens(gs, 1, "Thopter Token")
	if len(thopters) != 4 {
		t.Fatalf("Breya under Doubling Season made %d Thopter(s), want 4", len(thopters))
	}
	for i, th := range thopters {
		if th.Flags["kw:flying"] == 0 && !th.HasKeyword("flying") {
			t.Errorf("Thopter %d has no flying", i)
		}
	}
}

func TestRawTokenSites1513_TokenCreatedObserverSeesThem(t *testing.T) {
	gs := newGame(t, 4)
	seen := 0
	r := Global()
	r.OnTrigger("Lane1513 Token Watcher", "token_created", func(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
		seen++
	})
	defer Reset()
	addPerm(gs, 3, "Lane1513 Token Watcher", "enchantment")
	sarc := addPerm(gs, 3, "Sarcomancy", "enchantment")
	sarcomancyETB(gs, sarc)
	if seen != 1 {
		t.Fatalf("token_created fired %d time(s) for Sarcomancy's Zombie, want 1", seen)
	}
}
