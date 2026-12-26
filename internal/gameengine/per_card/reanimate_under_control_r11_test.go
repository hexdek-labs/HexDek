package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r11 g1004 #686-#702: S3 cast Reanimate on S1's Noxious Ghoul. The
// handler moved the Ghoul onto its OWNER's battlefield (S1) and only then
// handed control to S3, so the Ghoul's ETB and S1's "another Zombie you
// control enters" observer (Binding Mummy) fired for S1. "Under your
// control" means it enters under the caster's control.

func reanimateFixture(t *testing.T) (*gameengine.GameState, *gameengine.Card) {
	t.Helper()
	gs := newGame(t, 4)
	ghoul := &gameengine.Card{Name: "Noxious Ghoul", Owner: 1, Types: []string{"creature", "zombie"}, BasePower: 2, BaseToughness: 2, CMC: 5}
	gameengine.MintOGInstanceID(gs, ghoul)
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, ghoul)
	return gs, ghoul
}

func onlyPermanentFor(gs *gameengine.GameState, c *gameengine.Card) (int, *gameengine.Permanent) {
	seat, found, count := -1, (*gameengine.Permanent)(nil), 0
	for i, s := range gs.Seats {
		for _, p := range s.Battlefield {
			if p != nil && p.Card == c {
				seat, found = i, p
				count++
			}
		}
	}
	if count != 1 {
		return -1, nil
	}
	return seat, found
}

func TestReanimateR11_EntersUnderCastersControl(t *testing.T) {
	gs, ghoul := reanimateFixture(t)
	reanimateResolve(gs, &gameengine.StackItem{Controller: 3, Card: &gameengine.Card{Name: "Reanimate", Owner: 3}})
	seat, p := onlyPermanentFor(gs, ghoul)
	if p == nil || seat != 3 || p.Controller != 3 {
		t.Fatalf("Ghoul on seat %d (controller %v), want seat 3", seat, p)
	}
	if got := gs.Seats[1].Turn.CreaturesEntered; got != 0 {
		t.Errorf("seat 1 (the owner) recorded %d creature(s) entering under its control, want 0", got)
	}
	if got := gs.Seats[3].Turn.CreaturesEntered; got != 1 {
		t.Errorf("seat 3 (the caster) recorded %d creature(s) entering under its control, want 1", got)
	}
}

// Animate Dead looked for the creature only on the caster's battlefield
// after MoveCard put it on the owner's, so reanimating an opponent's
// creature left it with the opponent, unenchanted.
func TestAnimateDeadR11_OpponentsCreatureEntersUnderYourControl(t *testing.T) {
	gs, ghoul := reanimateFixture(t)
	aura := &gameengine.Permanent{
		Card:       &gameengine.Card{Name: "Animate Dead", Owner: 3, Types: []string{"enchantment", "aura"}},
		Controller: 3, Owner: 3, Timestamp: gs.NextTimestamp(),
		Flags: map[string]int{}, Counters: map[string]int{},
	}
	gs.Seats[3].Battlefield = append(gs.Seats[3].Battlefield, aura)
	animateDeadETB(gs, aura)
	seat, p := onlyPermanentFor(gs, ghoul)
	if p == nil || seat != 3 || p.Controller != 3 {
		t.Fatalf("Ghoul on seat %d, want seat 3 (Animate Dead's controller)", seat)
	}
	if got := gs.Seats[1].Turn.CreaturesEntered; got != 0 {
		t.Errorf("seat 1 recorded %d creature(s) entering under its control, want 0", got)
	}
}
