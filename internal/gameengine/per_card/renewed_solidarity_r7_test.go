package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r7 g603 #988-992: two Zombie tokens entered that turn and Renewed
// Solidarity's end-step trigger hit condition_unrecognized (for_each) and
// created nothing.

func TestRenewedSolidarity_CopiesTokensOfTheChosenTypeThatEnteredThisTurn(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "ending", "end"
	rs := addPerm(gs, 0, "Renewed Solidarity", "enchantment")
	rs.ChosenCreatureType = "zombie"
	fresh := addPerm(gs, 0, "Zombie Token", "creature", "token", "zombie")
	fresh.Card.BasePower, fresh.Card.BaseToughness = 2, 2
	fresh.EnteredThisTurn = true
	old := addPerm(gs, 0, "Zombie Token", "creature", "token", "zombie")
	old.Card.BasePower, old.Card.BaseToughness = 2, 2
	elf := addPerm(gs, 0, "Elf Token", "creature", "token", "elf")
	elf.Card.BasePower, elf.Card.BaseToughness = 1, 1
	elf.EnteredThisTurn = true

	gameengine.FireCardTrigger(gs, "end_step", map[string]interface{}{"active_seat": 0})
	gameengine.DrainStack(gs)

	zombies, elves := 0, 0
	for _, p := range gs.Seats[0].Battlefield {
		switch p.Card.Name {
		case "Zombie Token":
			zombies++
		case "Elf Token":
			elves++
		}
	}
	if zombies != 3 {
		t.Fatalf("%d Zombie tokens, want 3 (only the one that entered this turn is copied)", zombies)
	}
	if elves != 1 {
		t.Fatalf("%d Elf tokens, want 1 (not the chosen type)", elves)
	}
}
