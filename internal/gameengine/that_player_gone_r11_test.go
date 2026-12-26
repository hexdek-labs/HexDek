package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r11 g1004 #1485-#1494: Lightning Skelemental ("whenever this
// creature deals combat damage to a player, that player discards two
// cards") hit S3, S3 was eliminated before the trigger resolved, and S1
// discarded instead. A bound "that player" who left the game is not a
// different opponent: the effect does nothing.

func skelementalTrigger() *gameast.Triggered {
	return &gameast.Triggered{
		Trigger: gameast.Trigger{Event: "combat_damage_player"},
		Effect: &gameast.Discard{
			Count:    *gameast.NumInt(2),
			Target:   gameast.Filter{Base: "that_player", Quantifier: "one"},
			ChosenBy: "discarder",
		},
		Raw: "whenever this creature deals combat damage to a player, that player discards two cards",
	}
}

func skelementalGame(t *testing.T) (*GameState, *Permanent, *gameast.Triggered) {
	t.Helper()
	gs := NewGameState(4, rand.New(rand.NewSource(11)), nil)
	trig := skelementalTrigger()
	ast := &gameast.CardAST{Name: "Lightning Skelemental", Abilities: []gameast.Ability{trig}}
	src := addBattlefieldWithAST(gs, 0, "Lightning Skelemental", 6, 1, ast, "creature")
	for seat := 1; seat < 4; seat++ {
		for i := 0; i < 3; i++ {
			gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, &Card{Name: "Filler", Owner: seat, Types: []string{"instant"}})
		}
	}
	return gs, src, trig
}

func TestThatPlayerDiscard_DamagedPlayerDiscards(t *testing.T) {
	gs, src, trig := skelementalGame(t)
	withTriggerEventCtx(gs, 3, 6, func() { PushTriggeredAbilityNode(gs, src, trig) })
	DrainStack(gs)
	if got := len(gs.Seats[3].Hand); got != 1 {
		t.Fatalf("seat 3 (damaged) hand = %d, want 1", got)
	}
	for _, s := range []int{1, 2} {
		if got := len(gs.Seats[s].Hand); got != 3 {
			t.Errorf("seat %d hand = %d, want 3", s, got)
		}
	}
}

func TestThatPlayerDiscard_EliminatedPlayerRedirectsToNobody(t *testing.T) {
	gs, src, trig := skelementalGame(t)
	// The combat damage itself was lethal: the damaged player has left
	// the game by the time the trigger is put on the stack.
	gs.Seats[3].Lost = true
	gs.Seats[3].LeftGame = true
	withTriggerEventCtx(gs, 3, 6, func() { PushTriggeredAbilityNode(gs, src, trig) })
	DrainStack(gs)
	for _, s := range []int{1, 2} {
		if got := len(gs.Seats[s].Hand); got != 3 {
			t.Errorf("seat %d hand = %d, want 3 (the discard belonged to the eliminated seat 3)", s, got)
		}
	}
}

// The same redirect existed for "that player loses N life" and mills.
func TestThatPlayerLoseLife_EliminatedPlayerRedirectsToNobody(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(11)), nil)
	trig := &gameast.Triggered{
		Trigger: gameast.Trigger{Event: "combat_damage_player"},
		Effect: &gameast.LoseLife{
			Amount: *gameast.NumInt(3),
			Target: gameast.Filter{Base: "that_player", Quantifier: "one"},
		},
		Raw: "whenever this creature deals combat damage to a player, that player loses 3 life",
	}
	ast := &gameast.CardAST{Name: "Drainer", Abilities: []gameast.Ability{trig}}
	src := addBattlefieldWithAST(gs, 0, "Drainer", 2, 2, ast, "creature")
	start := gs.Seats[1].Life
	gs.Seats[2].Lost = true
	gs.Seats[2].LeftGame = true
	withTriggerEventCtx(gs, 2, 2, func() { PushTriggeredAbilityNode(gs, src, trig) })
	DrainStack(gs)
	for _, s := range []int{1, 3} {
		if got := gs.Seats[s].Life; got != start {
			t.Errorf("seat %d life = %d, want %d", s, got, start)
		}
	}
}
