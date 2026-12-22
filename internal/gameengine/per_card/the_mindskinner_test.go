package per_card

import (
	"fmt"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestMindskinner_CombatPreventsDamageAndMillsEachOpponentOnce(t *testing.T) {
	gs := newGame(t, 4)
	gs.Active = 0
	addMindskinner(gs)
	addMindskinner(gs)
	fillMindskinnerLibraries(gs)
	attacker := addPerm(gs, 0, "Attacker", "creature")
	attacker.Card.BasePower, attacker.Card.BaseToughness = 2, 2

	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{attacker}, nil, false)

	assertMindskinnerOutcome(t, gs, []int{0, 2, 2, 2}, []int{0, 0, 0, 0})
}

func TestMindskinner_SpellDamageUsesAmountRemainingAfterShield(t *testing.T) {
	gs := newGame(t, 4)
	gs.Active = 1 // With no pilot, the active player's shield wins the default ordering.
	addMindskinner(gs)
	fillMindskinnerLibraries(gs)
	gameengine.AddPreventionShield(gs, gameengine.PreventionShield{
		TargetSeat: 1,
		Amount:     1,
		OneShot:    true,
	})
	resolveMindskinnerTestDamage(gs, 0, 3)

	assertMindskinnerOutcome(t, gs, []int{0, 2, 2, 2}, []int{0, 0, 0, 0})
}

func TestMindskinner_PhasedOutSourceDoesNotPreventDamage(t *testing.T) {
	gs := newGame(t, 4)
	addMindskinner(gs).PhasedOut = true
	fillMindskinnerLibraries(gs)

	resolveMindskinnerTestDamage(gs, 0, 2)

	assertMindskinnerOutcome(t, gs, []int{0, 0, 0, 0}, []int{0, 2, 0, 0})
}

func addMindskinner(gs *gameengine.GameState) *gameengine.Permanent {
	perm := addPerm(gs, 0, "The Mindskinner", "creature", "enchantment", "legendary")
	perm.Card.BasePower, perm.Card.BaseToughness = 10, 1
	return perm
}

func fillMindskinnerLibraries(gs *gameengine.GameState) {
	for seat, player := range gs.Seats {
		player.Life = 40
		for index := 0; index < 6; index++ {
			name := fmt.Sprintf("Library card %d-%d", seat, index)
			player.Library = append(player.Library, addCard(gs, seat, name, "land"))
		}
	}
}

func resolveMindskinnerTestDamage(gs *gameengine.GameState, controller, amount int) {
	src := &gameengine.Permanent{
		Card:       &gameengine.Card{Name: "Test spell"},
		Controller: controller,
	}
	gameengine.ResolveEffect(gs, src, &gameast.Damage{
		Amount: *gameast.NumInt(amount),
		Target: gameast.Filter{Base: "opponent", Quantifier: "one"},
	})
}

func assertMindskinnerOutcome(t *testing.T, gs *gameengine.GameState, wantMill, wantDamage []int) {
	t.Helper()
	for seat, player := range gs.Seats {
		if got := len(player.Graveyard); got != wantMill[seat] {
			t.Errorf("seat %d milled %d cards, want %d", seat, got, wantMill[seat])
		}
		if got := player.Turn.DamageReceived; got != wantDamage[seat] {
			t.Errorf("seat %d received %d damage, want %d", seat, got, wantDamage[seat])
		}
		if got, want := player.Life, 40-wantDamage[seat]; got != want {
			t.Errorf("seat %d life = %d, want %d", seat, got, want)
		}
	}
}
