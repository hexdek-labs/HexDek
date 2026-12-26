package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1513: per_card token makers that built a Card literal and called
// enterBattlefieldWithETB skipped the token pipeline, so Parallel Lives /
// Doubling Season never doubled them and token_created never fired. A
// batch now mints through mintTokens; spot-check three shapes (spell
// resolve, ETB, per-opponent count) with Parallel Lives out, 4 seats.

func rawTokCount(gs *gameengine.GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.IsToken() && p.IsCreature() {
			n++
		}
	}
	return n
}

func withParallelLives(t *testing.T, seat int) *gameengine.GameState {
	t.Helper()
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, seat, "main", "precombat_main"
	pl := addPerm(gs, seat, "Parallel Lives", "enchantment")
	gameengine.FirePermanentETBTriggers(gs, pl)
	gameengine.DrainStack(gs)
	return gs
}

func TestRawTokenPipeline1513_AcornHarvest(t *testing.T) {
	gs := withParallelLives(t, 1)
	acornHarvestResolve(gs, &gameengine.StackItem{Controller: 1, Card: addCard(gs, 1, "Acorn Harvest", "sorcery")})
	if got := rawTokCount(gs, 1); got != 4 {
		t.Fatalf("Acorn Harvest with Parallel Lives made %d Squirrels, want 4", got)
	}
}

func TestRawTokenPipeline1513_BattleScreech(t *testing.T) {
	gs := withParallelLives(t, 2)
	battleScreechResolve(gs, &gameengine.StackItem{Controller: 2, Card: addCard(gs, 2, "Battle Screech", "sorcery")})
	if got := rawTokCount(gs, 2); got != 4 {
		t.Fatalf("Battle Screech with Parallel Lives made %d Birds, want 4", got)
	}
}

func TestRawTokenPipeline1513_GoblinGoliath(t *testing.T) {
	gs := withParallelLives(t, 0)
	gob := addPerm(gs, 0, "Goblin Goliath", "creature")
	gob.Card.BasePower, gob.Card.BaseToughness = 5, 4
	goblinGoliathETB(gs, gob)
	// Three opponents -> three Goblins, doubled to six.
	if got := rawTokCount(gs, 0); got != 6 {
		t.Fatalf("Goblin Goliath with Parallel Lives made %d Goblins, want 6", got)
	}
}
