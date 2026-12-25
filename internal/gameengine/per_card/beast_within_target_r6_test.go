package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r6 g505: Beast Within announced Tree of Tales (S3) as its target but
// destroyed Talisman of Hierarchy (S0), and S0 got the Beast. The handler
// re-picked a target at resolution instead of using the announced one.
func TestBeastWithin_DestroysTheAnnouncedTarget(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active = 3, 1
	talisman := addPerm(gs, 0, "Talisman of Hierarchy", "artifact")
	tree := addPerm(gs, 3, "Tree of Tales", "artifact", "land")
	item := &gameengine.StackItem{Controller: 1, Card: &gameengine.Card{Name: "Beast Within", Owner: 1, Types: []string{"instant"}},
		Targets: []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: tree, Seat: 3}}}
	beastWithinResolve(gs, item)
	onBF := func(p *gameengine.Permanent) bool {
		for _, s := range gs.Seats {
			for _, q := range s.Battlefield {
				if q == p {
					return true
				}
			}
		}
		return false
	}
	if onBF(tree) {
		t.Fatal("the announced target (Tree of Tales) survived")
	}
	if !onBF(talisman) {
		t.Fatal("Beast Within destroyed Talisman of Hierarchy, which it didn't target")
	}
	beasts := 0
	for _, p := range gs.Seats[3].Battlefield {
		if p.IsToken() && cardHasType(p.Card, "beast") {
			beasts++
		}
	}
	if beasts != 1 {
		t.Fatalf("Tree of Tales' controller got %d Beasts, want 1", beasts)
	}
}
