package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1399 — Varina, Lich Queen: "Whenever you attack with one or more
// Zombies, draw that many cards, then discard that many cards. You gain
// that much life." "That many" is the attacking Zombies; it counted every
// Zombie its controller had (two attacking, four on the battlefield →
// gained 4).
func TestVarina_CountsAttackingZombiesOnly_1399(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "combat", "declare_attackers"
	for i := 0; i < 10; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &gameengine.Card{Name: "Swamp", Owner: 0, Types: []string{"land"}})
	}
	varina := addPerm(gs, 0, "Varina, Lich Queen", "legendary", "creature", "zombie", "wizard")
	varina.Card.BasePower, varina.Card.BaseToughness = 4, 4
	ghoul := addPerm(gs, 0, "Diregraf Ghoul", "creature", "zombie")
	ghoul.Card.BasePower, ghoul.Card.BaseToughness = 2, 2
	for i := 0; i < 2; i++ {
		z := addPerm(gs, 0, "Diregraf Ghoul", "creature", "zombie")
		z.Card.BasePower, z.Card.BaseToughness = 2, 2
		z.Tapped = true
	}
	start := gs.Seats[0].Life
	attackers := gameengine.DeclareAttackers(gs, 0)
	gameengine.DrainStack(gs)
	if len(attackers) != 2 {
		t.Fatalf("%d attackers, want 2 (Varina and one untapped Zombie)", len(attackers))
	}
	if got := gs.Seats[0].Life - start; got != 2 {
		t.Fatalf("Varina gained %d life, want 2 (two attacking Zombies)", got)
	}
}
