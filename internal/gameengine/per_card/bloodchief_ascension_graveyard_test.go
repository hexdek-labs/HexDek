package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestBloodchiefAscension_GraveyardArrivalUsesCardOwner(t *testing.T) {
	for _, tc := range []struct {
		name       string
		controller int
		owner      int
		wantDrain  bool
	}{
		{"opponent owns, enchantment controller controls", 0, 1, true},
		{"enchantment controller owns, opponent controls", 1, 0, false},
		{"one opponent controls another opponent's card", 1, 2, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := newGame(t, 4)
			addChargedBloodchiefAscension(gs)
			creature := addPerm(gs, tc.controller, "Borrowed Creature", "creature")
			creature.Card.BasePower, creature.Card.BaseToughness = 2, 2
			creature.Owner, creature.Card.Owner = tc.owner, tc.owner

			if !gameengine.DestroyPermanent(gs, creature, nil) {
				t.Fatal("expected the borrowed creature to be destroyed")
			}
			if gy := gs.Seats[tc.owner].Graveyard; len(gy) != 1 || gy[0] != creature.Card {
				t.Fatal("expected the borrowed creature in its owner's graveyard")
			}

			for seat, player := range gs.Seats {
				want := 40
				if tc.wantDrain && seat == tc.owner {
					want -= 2
				}
				if tc.wantDrain && seat == 0 {
					want += 2
				}
				if player.Life != want {
					t.Errorf("seat %d life = %d, want %d", seat, player.Life, want)
				}
			}
		})
	}
}

func TestBloodchiefAscension_GraveyardArrivalExcludesTokens(t *testing.T) {
	gs := newGame(t, 2)
	addChargedBloodchiefAscension(gs)
	token := addPerm(gs, 1, "Horror Token", "creature", "token")
	token.Card.BasePower, token.Card.BaseToughness = 1, 1

	if !gameengine.DestroyPermanent(gs, token, nil) {
		t.Fatal("expected the token to be destroyed")
	}
	if ours, theirs := gs.Seats[0].Life, gs.Seats[1].Life; ours != 40 || theirs != 40 {
		t.Errorf("token death changed life totals to %d and %d, want 40 and 40", ours, theirs)
	}
}

func TestBloodchiefAscension_GraveyardArrivalFromMill(t *testing.T) {
	gs := newGame(t, 2)
	addChargedBloodchiefAscension(gs)
	gs.Seats[1].Library = []*gameengine.Card{
		addCard(gs, 1, "First card", "land"),
		addCard(gs, 1, "Second card", "land"),
	}

	gameengine.MillBatch(gs, []int{1}, 2, nil)

	if ours, theirs := gs.Seats[0].Life, gs.Seats[1].Life; ours != 44 || theirs != 36 {
		t.Errorf("life after two milled cards = %d and %d, want 44 and 36", ours, theirs)
	}
}

func addChargedBloodchiefAscension(gs *gameengine.GameState) {
	for _, seat := range gs.Seats {
		seat.Life = 40
	}
	ascension := addPerm(gs, 0, "Bloodchief Ascension", "enchantment")
	ascension.Counters["quest"] = 3
}
