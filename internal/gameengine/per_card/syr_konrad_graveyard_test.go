package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestSyrKonrad_GraveyardArrivalsTriggerOncePerCreatureCard(t *testing.T) {
	gs := newGame(t, 4)
	konrad := addPerm(gs, 0, "Syr Konrad, the Grim", "creature", "legendary")
	konrad.Card.BasePower, konrad.Card.BaseToughness = 5, 4
	gs.Seats[0].Library = []*gameengine.Card{addCard(gs, 0, "Own creature", "creature")}
	gs.Seats[1].Library = []*gameengine.Card{addCard(gs, 1, "Opponent creature", "creature")}
	gs.Seats[2].Library = []*gameengine.Card{addCard(gs, 2, "A land", "land")}
	gs.Seats[3].Library = []*gameengine.Card{addCard(gs, 3, "A sorcery", "sorcery")}

	opened := gameengine.BeginTriggerBatch(gs)
	gameengine.MillBatch(gs, []int{0, 1, 2, 3}, 1, nil)
	assertSyrKonradDamage(t, gs, 0)
	gameengine.EndTriggerBatch(gs, opened)

	assertSyrKonradDamage(t, gs, 2)
}

func TestSyrKonrad_OnlyOwnCreatureCardsLeavingGraveyardTrigger(t *testing.T) {
	gs := newGame(t, 4)
	konrad := addPerm(gs, 0, "Syr Konrad, the Grim", "creature", "legendary")
	konrad.Card.BasePower, konrad.Card.BaseToughness = 5, 4
	creature := addCard(gs, 0, "Own creature", "creature")
	land := addCard(gs, 0, "A land", "land")
	opponentCreature := addCard(gs, 1, "Opponent creature", "creature")
	gs.Seats[0].Graveyard = []*gameengine.Card{creature, land}
	gs.Seats[1].Graveyard = []*gameengine.Card{opponentCreature}

	gameengine.MoveCard(gs, opponentCreature, 1, "graveyard", "hand", "test")
	gameengine.MoveCard(gs, land, 0, "graveyard", "hand", "test")
	assertSyrKonradDamage(t, gs, 0)

	gameengine.MoveCard(gs, creature, 0, "graveyard", "hand", "test")
	assertSyrKonradDamage(t, gs, 1)
}

func TestSyrKonrad_TokenDeathDealsDamageOnce(t *testing.T) {
	gs := newGame(t, 4)
	konrad := addPerm(gs, 0, "Syr Konrad, the Grim", "creature", "legendary")
	konrad.Card.BasePower, konrad.Card.BaseToughness = 5, 4
	token := addPerm(gs, 1, "Creature Token", "creature", "token")
	token.Card.BasePower, token.Card.BaseToughness = 1, 1

	if !gameengine.DestroyPermanent(gs, token, nil) {
		t.Fatal("expected the token to be destroyed")
	}

	assertSyrKonradDamage(t, gs, 1)
}

func assertSyrKonradDamage(t *testing.T, gs *gameengine.GameState, wantOpponentDamage int) {
	t.Helper()
	for seat, player := range gs.Seats {
		want := wantOpponentDamage
		if seat == 0 {
			want = 0
		}
		if got := player.Turn.DamageReceived; got != want {
			t.Errorf("seat %d received %d damage, want %d", seat, got, want)
		}
		if got := player.Turn.LifeLost; got != want {
			t.Errorf("seat %d lost %d life, want %d", seat, got, want)
		}
	}
}
