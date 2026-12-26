package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tapes r3 g201 #771 and r6 g501 #753-756: Gelatinous Cube's Dissolve
// ({X}{B}: put target creature card with mana value X exiled with this
// creature into its owner's graveyard) was activated with nothing exiled
// with the Cube (no legal target) and with X = all the mana, which never
// matched; the mana was spent and the handler failed each time.

func TestGelatinousCubeDissolve_NeedsATargetAndPicksItsX(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(gelatinousCubeRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Gelatinous Cube")
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 0, "main", "precombat_main"
	cube := addPerm(gs, 0, "Gelatinous Cube", "creature", "ooze")
	cube.Card.BasePower, cube.Card.BaseToughness = 4, 3
	cube.Card.AST = ast

	gs.Seats[0].ManaPool = 10
	if gameengine.ActivationTargetsAvailable(gs, 0, cube, 1) {
		t.Fatal("Dissolve offered with nothing exiled with the Cube")
	}
	if err := gameengine.ActivateAbility(gs, 0, cube, 1, nil); err == nil {
		t.Fatal("Dissolve activated with nothing exiled with the Cube")
	}
	if gs.Seats[0].ManaPool != 10 {
		t.Fatalf("a refused Dissolve spent mana (pool %d, want 10)", gs.Seats[0].ManaPool)
	}

	// Engulfed: a mana value 3 creature card of seat 2's.
	victim := addCard(gs, 2, "Ravenous Chupacabra", "creature", "cmc:3")
	gs.Seats[2].Exile = append(gs.Seats[2].Exile, victim)
	cube.LinkedExile = append(cube.LinkedExile, victim)
	if !gameengine.ActivationTargetsAvailable(gs, 0, cube, 1) {
		t.Fatal("Dissolve not offered with a creature card exiled with the Cube")
	}
	if err := gameengine.ActivateAbility(gs, 0, cube, 1, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	if !cardInZone(gs.Seats[2].Graveyard, victim) {
		t.Fatal("Dissolve didn't put the exiled card into its owner's graveyard")
	}
	if gs.Seats[0].ManaPool != 6 {
		t.Fatalf("Dissolve with X=3 left %d mana, want 6 ({3}{B} of 10)", gs.Seats[0].ManaPool)
	}
}
