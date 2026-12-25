package gameengine

import (
	"math/rand"
	"testing"
)

// #1429: emblems whose text emblems.go did not list were created but did
// nothing. Texts are verbatim prod emblem_typed args.

func emblemGame() *GameState {
	gs := NewGameState(2, rand.New(rand.NewSource(12)), nil)
	gs.Turn, gs.Active = 4, 0
	for s := 0; s < 2; s++ {
		for i := 0; i < 10; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Island", Owner: s, Types: []string{"land"}})
		}
	}
	return gs
}

func emblemTokenCount(gs *GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.IsToken() {
			n++
		}
	}
	return n
}

func TestEmblemGeneric_EndStepKraken(t *testing.T) {
	gs := emblemGame()
	if !CreateEmblem(gs, 0, "Kiora, the Crashing Wave", "at the beginning of your end step, create a 9/9 blue kraken creature token.") {
		t.Fatal("emblem text reported unsupported")
	}
	gs.Active = 1
	gs.Phase, gs.Step = "ending", "end"
	FirePhaseTriggers(gs, "ending", "end")
	DrainStack(gs)
	if n := emblemTokenCount(gs, 0); n != 0 {
		t.Fatalf("%d tokens on an opponent's end step, want 0", n)
	}
	gs.Active = 0
	FirePhaseTriggers(gs, "ending", "end")
	DrainStack(gs)
	if n := emblemTokenCount(gs, 0); n != 1 {
		t.Fatalf("%d tokens on its owner's end step, want 1 Kraken", n)
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() && (gs.PowerOf(p) != 9 || gs.ToughnessOf(p) != 9) {
			t.Fatalf("token is %d/%d, want 9/9", gs.PowerOf(p), gs.ToughnessOf(p))
		}
	}
}

func TestEmblemGeneric_CastSpellDraws(t *testing.T) {
	gs := emblemGame()
	if !CreateEmblem(gs, 0, "Test Walker", "whenever you cast a spell, draw a card.") {
		t.Fatal("emblem text reported unsupported")
	}
	hand := len(gs.Seats[0].Hand)
	FireCardTrigger(gs, "spell_cast", map[string]interface{}{
		"caster_seat": 0, "card": &Card{Name: "Opt", Owner: 0, Types: []string{"instant"}},
	})
	DrainStack(gs)
	if got := len(gs.Seats[0].Hand); got != hand+1 {
		t.Fatalf("hand %d after casting a spell, want %d", got, hand+1)
	}
	FireCardTrigger(gs, "spell_cast", map[string]interface{}{
		"caster_seat": 1, "card": &Card{Name: "Opt", Owner: 1, Types: []string{"instant"}},
	})
	DrainStack(gs)
	if got := len(gs.Seats[0].Hand); got != hand+1 {
		t.Fatalf("an opponent's spell drew the emblem owner a card (hand %d)", got)
	}
}

func TestEmblemGeneric_NoMaximumHandSize(t *testing.T) {
	gs := emblemGame()
	if !CreateEmblem(gs, 0, "Test Walker", "you have no maximum hand size.") {
		t.Fatal("emblem text reported unsupported")
	}
	if !seatHasNoMaxHandSize(gs, gs.Seats[0]) {
		t.Fatal("emblem owner still has a maximum hand size")
	}
	if seatHasNoMaxHandSize(gs, gs.Seats[1]) {
		t.Fatal("the opponent lost their maximum hand size")
	}
}
