package masbench

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// A choice may call a legendary card by the part before its comma
// ("untap Kiki-Jiki"); the script player matched only the full name, so
// Zealous Conscripts' trigger took the engine's pick instead.
func TestScriptNames_ShortLegendaryName(t *testing.T) {
	if !nameIn("Kiki-Jiki, Mirror Breaker", "untap kiki-jiki") {
		t.Fatal(`"untap Kiki-Jiki" names Kiki-Jiki, Mirror Breaker`)
	}
	if nameIn("Kiki-Jiki, Mirror Breaker", "untap zealous conscripts") {
		t.Fatal("a phrase without the name does not match")
	}
}

// "name:X" repeated in one attack move names that many different
// permanents called X (Kiki-Jiki's copies); every entry mapped to the same
// permanent and the rest were dropped as duplicates.
func TestScriptNames_RepeatedNameAttackers(t *testing.T) {
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(1)), nil)
	var legal []*gameengine.Permanent
	for i := 0; i < 3; i++ {
		p := &gameengine.Permanent{Card: &gameengine.Card{Name: "Zealous Conscripts", Owner: 0, Types: []string{"creature"}}, Controller: 0,
			Flags: map[string]int{}, Counters: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
		legal = append(legal, p)
	}
	r := newRunner(&Board{}, nil)
	r.gs = gs
	r.attack = &Move{Do: "attack", Seat: 0, Attackers: []AttackSpec{
		{ID: "name:Zealous Conscripts", Defender: "seat:1"},
		{ID: "name:Zealous Conscripts", Defender: "seat:2"},
		{ID: "name:Zealous Conscripts", Defender: "seat:3"},
	}}
	h := &scriptHat{r: r, seat: 0}
	got := h.ChooseAttackers(gs, 0, legal)
	if len(got) != 3 || got[0] == got[1] || got[1] == got[2] || got[0] == got[2] {
		t.Fatalf("three different attackers, got %d", len(got))
	}
	for i, want := range []int{1, 2, 3} {
		if d := h.ChooseAttackTarget(gs, 0, got[i], []int{1, 2, 3}); d != want {
			t.Fatalf("attacker %d goes to seat %d, got %d", i, want, d)
		}
	}
}
