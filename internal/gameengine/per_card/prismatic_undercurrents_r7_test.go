package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r7 g601 #557-561: Prismatic Undercurrents entered and its Vivid
// trigger never happened (library stayed at 85, hand unchanged); the
// ability exports as a parsed_tail static.

func TestPrismaticUndercurrents_VividFetchesXBasics(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	// Three colors among permanents: green, blue, black.
	for i, col := range []string{"G", "U", "B"} {
		p := addPerm(gs, 0, "Colored Thing "+string(rune('A'+i)), "artifact")
		p.Card.Colors = []string{col}
	}
	for _, n := range []string{"Forest", "Forest", "Island", "Swamp", "Mountain", "Plains"} {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &gameengine.Card{Name: n, Owner: 0, Types: []string{"basic", "land"}})
	}
	gs.Seats[0].Library = append(gs.Seats[0].Library, &gameengine.Card{Name: "Spell", Owner: 0, Types: []string{"sorcery"}})
	pu := addPerm(gs, 0, "Prismatic Undercurrents", "enchantment")
	pu.Card.Colors = []string{"G"}
	gameengine.FirePermanentETBTriggers(gs, pu)
	gameengine.DrainStack(gs)
	if got := len(gs.Seats[0].Hand); got != 3 {
		t.Fatalf("hand %d, want 3 basic lands (three colors among your permanents)", got)
	}
	seen := map[string]bool{}
	for _, c := range gs.Seats[0].Hand {
		if !cardHasType(c, "basic") {
			t.Fatalf("fetched a nonbasic card %q", c.Name)
		}
		seen[c.Name] = true
	}
	if len(seen) != 3 {
		t.Fatalf("fetched %v, want three different basic types", seen)
	}
}
