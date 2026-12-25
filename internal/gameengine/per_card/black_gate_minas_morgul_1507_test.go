package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1507: The Black Gate / Minas Morgul's placeholder abilities could be
// activated (#1498 announces the target) but no handler applied the effect.

func activatePlaceholderLand(t *testing.T, gs *gameengine.GameState, name string, target *gameengine.Permanent) *gameengine.Permanent {
	t.Helper()
	land := addPerm(gs, 0, name, "legendary", "land")
	land.Card.AST = placeholderTargetAST(t, name)
	idx := -1
	for i, ab := range land.Card.AST.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && strings.HasPrefix(a.Raw, "<") {
			idx = i
		}
	}
	gameengine.AddMana(gs, gs.Seats[0], "B", 4, "probe")
	if err := gameengine.ActivateAbility(gs, 0, land, idx, []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: target, Seat: target.Controller}}); err != nil {
		t.Fatalf("%s: activate: %v", name, err)
	}
	gameengine.DrainStack(gs)
	return land
}

func TestBlackGate_TargetUnblockableByRichestPlayer(t *testing.T) {
	gs := newGame(t, 3)
	gs.Seats[0].Life, gs.Seats[1].Life, gs.Seats[2].Life = 30, 40, 20
	attacker := addPerm(gs, 0, "Grizzly Bears", "creature")
	attacker.Card.BasePower, attacker.Card.BaseToughness = 2, 2
	richBlocker := addPerm(gs, 1, "Rich Wall", "creature")
	richBlocker.Card.BasePower, richBlocker.Card.BaseToughness = 0, 4
	poorBlocker := addPerm(gs, 2, "Poor Wall", "creature")
	poorBlocker.Card.BasePower, poorBlocker.Card.BaseToughness = 0, 4
	activatePlaceholderLand(t, gs, "The Black Gate", attacker)
	if gameengine.CanBlockGS(gs, attacker, richBlocker) {
		t.Fatal("the most-life player's creature can still block the targeted creature")
	}
	if !gameengine.CanBlockGS(gs, attacker, poorBlocker) {
		t.Fatal("another player's creature should still be able to block it")
	}
}

func TestMinasMorgul_PutsAShadowCounter(t *testing.T) {
	gs := newGame(t, 2)
	bear := addPerm(gs, 0, "Grizzly Bears", "creature")
	bear.Card.BasePower, bear.Card.BaseToughness = 2, 2
	activatePlaceholderLand(t, gs, "Minas Morgul, Dark Fortress", bear)
	if bear.Counters["shadow"] != 1 {
		t.Fatalf("shadow counters=%d, want 1", bear.Counters["shadow"])
	}
	blocker := addPerm(gs, 1, "Wall", "creature")
	blocker.Card.BasePower, blocker.Card.BaseToughness = 0, 4
	if gameengine.CanBlockGS(gs, bear, blocker) {
		t.Fatal("a creature with a shadow counter can be blocked by a creature without shadow")
	}
}
