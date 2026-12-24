package deckparser

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1379 — "At the beginning of each upkeep, if no spells were cast last
// turn, transform this creature" (and the back face's "if a player cast
// two or more spells last turn") read the previous turn's spell record.
// Before it existed both conditions failed closed and no werewolf ever
// flipped.

// werewolfTurn starts a new game turn for activeSeat (resetting the turn
// tallies the way every turn driver does), fires the upkeep triggers and
// resolves them.
func werewolfTurn(gs *gameengine.GameState, activeSeat int) {
	gs.Turn++
	gs.Active = activeSeat
	gameengine.ResetTurnTallies(gs, activeSeat)
	gs.Phase, gs.Step = "beginning", "upkeep"
	gameengine.FirePhaseTriggers(gs, "beginning", "upkeep")
	gameengine.DrainStack(gs)
}

func castSpells(gs *gameengine.GameState, seat, n int) {
	for i := 0; i < n; i++ {
		gameengine.IncrementCastCount(gs, seat)
	}
}

func TestWerewolf_TransformsAfterTurnWithNoSpells_1379(t *testing.T) {
	c := dfcCard(t, "Duskwatch Recruiter // Krallenhorde Howler")
	gs, p := dfcEnter(c)

	// Turn 1: a spell is cast. The turn-2 upkeep must not flip it.
	werewolfTurn(gs, 0)
	castSpells(gs, 0, 1)
	werewolfTurn(gs, 1)
	if p.Transformed {
		t.Fatalf("transformed at turn 2 although a spell was cast on turn 1")
	}

	// Turn 2: nobody casts anything. Turn 3's upkeep flips it.
	werewolfTurn(gs, 0)
	if !p.Transformed {
		t.Fatalf("Duskwatch Recruiter did not transform after a turn with no spells")
	}
	if p.Card.BasePower != 3 {
		t.Errorf("back face power %d, want 3 (Krallenhorde Howler)", p.Card.BasePower)
	}

	// Turn 3: one player casts one spell each — two spells in total, but
	// no single player cast two. It stays transformed.
	castSpells(gs, 0, 1)
	castSpells(gs, 1, 1)
	werewolfTurn(gs, 1)
	if !p.Transformed {
		t.Fatalf("transformed back although no single player cast two spells")
	}

	// Turn 4: one player casts two spells. It transforms back.
	castSpells(gs, 1, 2)
	werewolfTurn(gs, 0)
	if p.Transformed {
		t.Fatalf("did not transform back after a player cast two spells last turn")
	}
}

// The first turn of the game has no "last turn": the werewolf stays put.
func TestWerewolf_FirstTurnHasNoLastTurn_1379(t *testing.T) {
	c := dfcCard(t, "Duskwatch Recruiter // Krallenhorde Howler")
	gs, p := dfcEnter(c)
	werewolfTurn(gs, 0)
	if p.Transformed {
		t.Fatalf("transformed on the first turn of the game")
	}
}

// CR 502.2: day becomes night only if the previous turn's ACTIVE player
// cast no spells. An opponent's instant during that turn doesn't count.
func TestDayNight_CountsOnlyPreviousActivePlayer_1379(t *testing.T) {
	c := dfcCard(t, "Duskwatch Recruiter // Krallenhorde Howler")
	gs, _ := dfcEnter(c)
	werewolfTurn(gs, 0)
	gs.DayNight = gameengine.DayNightDay
	// Seat 1 casts during seat 0's turn; seat 0 casts nothing.
	castSpells(gs, 1, 1)
	if got := gameengine.SpellsCastByActiveDuringCurrentTurn(gs); got != 0 {
		t.Fatalf("active player's count = %d, want 0 (only the opponent cast)", got)
	}
	castSpells(gs, 0, 2)
	if got := gameengine.SpellsCastByActiveDuringCurrentTurn(gs); got != 2 {
		t.Fatalf("active player's count = %d, want 2", got)
	}
}
