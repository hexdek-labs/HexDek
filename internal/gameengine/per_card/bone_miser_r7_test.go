package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r7 g603 #964-971: S1's Bone Miser resolved without a draw when S1
// discarded Lich's Mastery (a noncreature, nonland card). The handler read
// ctx keys the card_discarded event never sets, so it only ever acted for
// seat 0.

func boneMiserGame(t *testing.T) *gameengine.GameState {
	t.Helper()
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 1
	bm := addPerm(gs, 1, "Bone Miser", "creature")
	bm.Card.BasePower, bm.Card.BaseToughness = 1, 3
	addLibrary(gs, 1, "L1", "L2", "L3")
	addLibrary(gs, 0, "M1", "M2", "M3")
	return gs
}

func discardFrom(gs *gameengine.GameState, seat int, name string, types ...string) {
	c := &gameengine.Card{Name: name, Owner: seat, Types: types}
	gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, c)
	gameengine.DiscardCard(gs, c, seat)
	gameengine.DrainStack(gs)
}

func TestBoneMiser_NoncreatureNonlandDiscardDraws(t *testing.T) {
	gs := boneMiserGame(t)
	discardFrom(gs, 1, "Lich's Mastery", "enchantment")
	if got := len(gs.Seats[1].Hand); got != 1 {
		t.Fatalf("hand %d after discarding an enchantment, want 1 (Bone Miser draws)", got)
	}
}

func TestBoneMiser_LandDiscardAddsTwoBlack(t *testing.T) {
	gs := boneMiserGame(t)
	discardFrom(gs, 1, "Swamp", "land")
	if got := gs.Seats[1].ManaPool; got != 2 {
		t.Fatalf("mana pool %d after discarding a land, want 2 ({B}{B})", got)
	}
	if len(gs.Seats[1].Hand) != 0 {
		t.Fatal("discarding a land drew a card")
	}
}

func TestBoneMiser_CreatureDiscardMakesAZombie(t *testing.T) {
	gs := boneMiserGame(t)
	before := len(gs.Seats[1].Battlefield)
	discardFrom(gs, 1, "Grizzly Bears", "creature")
	if got := len(gs.Seats[1].Battlefield) - before; got != 1 {
		t.Fatalf("%d tokens after discarding a creature, want 1 Zombie", got)
	}
}

func TestBoneMiser_IgnoresOpponentsDiscards(t *testing.T) {
	gs := boneMiserGame(t)
	discardFrom(gs, 0, "Opposing Spell", "sorcery")
	if len(gs.Seats[1].Hand) != 0 || len(gs.Seats[0].Hand) != 0 {
		t.Fatalf("an opponent's discard made someone draw (hands %d/%d)", len(gs.Seats[0].Hand), len(gs.Seats[1].Hand))
	}
}
