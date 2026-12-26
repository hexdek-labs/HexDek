package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r10 g902 / g906: Anointed Procession was a token_created TRIGGER
// that minted one more token per resolution; each of those tokens
// triggered it again, ~500 times, until the trigger cap ended the game as
// a draw. It also triggered on opponents' tokens. It is a replacement:
// "If an effect would create one or more tokens under your control, it
// creates twice that many of those tokens instead."
func anointedProcessionSpirits(gs *gameengine.GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.IsToken() && p.IsCreature() {
			n++
		}
	}
	return n
}

// makeSpirits creates n 1/1 Spirits under seat's control from a resolving
// triggered ability (as Thalisse's end-step trigger did in g902: a token
// made during a resolution defers the token_created trigger until after
// it, which is where the loop ran).
func makeSpirits(gs *gameengine.GameState, seat, n int) {
	src := addPerm(gs, seat, "Thalisse, Reverent Medium", "creature")
	pt := [2]int{1, 1}
	trig := &gameast.Triggered{
		Trigger: gameast.Trigger{Event: "phase", Phase: "end_step"},
		Effect:  &gameast.CreateToken{Count: *gameast.NumInt(n), PT: &pt, Types: []string{"spirit"}, Color: []string{"W"}},
		Raw:     "at the beginning of each end step, create 1/1 white spirit creature tokens",
	}
	gameengine.PushTriggeredAbilityNode(gs, src, trig)
	gameengine.DrainStack(gs)
	removeTestPerm(gs, src)
}

func removeTestPerm(gs *gameengine.GameState, p *gameengine.Permanent) {
	bf := gs.Seats[p.Controller].Battlefield
	for i, q := range bf {
		if q == p {
			gs.Seats[p.Controller].Battlefield = append(bf[:i:i], bf[i+1:]...)
			return
		}
	}
}

func TestAnointedProcessionR10_DoublesOnceForItsController(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 1, "main", "precombat_main"
	proc := addPerm(gs, 1, "Anointed Procession", "enchantment")
	gameengine.FirePermanentETBTriggers(gs, proc)
	gameengine.DrainStack(gs)

	makeSpirits(gs, 1, 1)
	if got := anointedProcessionSpirits(gs, 1); got != 2 {
		t.Fatalf("one Spirit with Anointed Procession made %d tokens, want exactly 2", got)
	}
	makeSpirits(gs, 1, 2)
	if got := anointedProcessionSpirits(gs, 1); got != 6 {
		t.Fatalf("two more Spirits made %d tokens in total, want 6", got)
	}
	// An opponent's tokens are not doubled.
	makeSpirits(gs, 2, 1)
	if got := anointedProcessionSpirits(gs, 2); got != 1 {
		t.Fatalf("an opponent's Spirit came out as %d tokens, want 1", got)
	}
	if got := anointedProcessionSpirits(gs, 1); got != 6 {
		t.Fatalf("an opponent's token gave Procession's controller tokens (%d, want 6)", got)
	}
	// Treasures (#1515 made them fire token_created) double once too.
	gameengine.CreateDoubledTokens(gs, 1, 1, nil, func() *gameengine.Permanent {
		gameengine.CreateTreasureToken(gs, 1)
		return nil
	})
	gameengine.DrainStack(gs)
	treasures := 0
	for _, p := range gs.Seats[1].Battlefield {
		if p.IsToken() && p.Card.Name == "Treasure Token" {
			treasures++
		}
	}
	if treasures != 2 {
		t.Fatalf("one Treasure with Anointed Procession made %d, want 2", treasures)
	}
}

// Mondrak, Glory Dominus has the same text; it bumped a seat flag that
// nothing read and doubled nothing.
func TestMondrakR10_DoublesItsControllersTokens(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 3, "main", "precombat_main"
	m := addPerm(gs, 3, "Mondrak, Glory Dominus", "legendary", "creature", "phyrexian", "horror")
	m.Card.BasePower, m.Card.BaseToughness = 4, 4
	gameengine.FirePermanentETBTriggers(gs, m)
	gameengine.DrainStack(gs)
	before := anointedProcessionSpirits(gs, 3)
	makeSpirits(gs, 3, 1)
	if got := anointedProcessionSpirits(gs, 3) - before; got != 2 {
		t.Fatalf("one Spirit with Mondrak made %d tokens, want 2", got)
	}
	makeSpirits(gs, 0, 1)
	if got := anointedProcessionSpirits(gs, 0); got != 1 {
		t.Fatalf("an opponent's Spirit came out as %d tokens, want 1", got)
	}
}
