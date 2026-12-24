package gameengine

import (
	"math/rand"
	"testing"
)

// #1198 — CloneForRollout dropped seat.Turn, so AI rollouts saw every
// "this turn" tally as zero. The clone must carry them without sharing the
// Casts / CombatDamageBy backing arrays (TurnCounters.Reset reuses them).
func TestCloneForRollout_CarriesTurnCountersWithoutAliasing(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(1198)), nil)
	gs.Turn, gs.Active = 2, 1
	for _, s := range gs.Seats {
		for j := 0; j < 5; j++ {
			s.Library = append(s.Library, &Card{Name: "Filler", Owner: s.Idx})
		}
	}
	GainLife(gs, 2, 4, "test")
	IncrementCastCount(gs, 2)
	RecordCast(gs, 2, &Card{Name: "Opt", Owner: 2, Types: []string{"instant"}}, 0)
	TrackManaSpentThisTurn(gs, 2, 3)
	if !DestroyPermanent(gs, addCreature(gs, 2, "Bear", 2, 2), nil) {
		t.Fatalf("setup: bear did not die")
	}
	gs.Seats[2].Turn.CombatDamageBy = append(gs.Seats[2].Turn.CombatDamageBy, &Card{Name: "Rogue", Owner: 2})

	cl := gs.CloneForRollout(rand.New(rand.NewSource(1)))
	o, c := gs.Seats[2].Turn, cl.Seats[2].Turn
	if c.LifeGained != 4 || c.SpellsCast != 1 || len(c.Casts) != 1 || c.ManaSpent != 3 || c.CreaturesDied != 1 || len(c.CombatDamageBy) != 1 {
		t.Fatalf("clone lost turn tallies: %+v", c)
	}
	if cl.TurnDeaths != gs.TurnDeaths {
		t.Fatalf("clone TurnDeaths %d, original %d", cl.TurnDeaths, gs.TurnDeaths)
	}

	// Mutating the clone must not touch the original.
	cl.Seats[2].Turn.Casts[0].Types[0] = "sorcery"
	cl.Seats[2].Turn.Reset()
	cl.Seats[2].Turn.Casts = append(cl.Seats[2].Turn.Casts, CastRecord{CardName: "Clone Only"})
	cl.Seats[2].Turn.CombatDamageBy = append(cl.Seats[2].Turn.CombatDamageBy, &Card{Name: "Clone Only"})
	if len(gs.Seats[2].Turn.Casts) != 1 || gs.Seats[2].Turn.Casts[0].CardName != "Opt" || gs.Seats[2].Turn.Casts[0].Types[0] != "instant" {
		t.Fatalf("clone mutation leaked into the original Casts: %+v", gs.Seats[2].Turn.Casts)
	}
	if gs.Seats[2].Turn.CombatDamageBy[0].Name != "Rogue" || o.LifeGained != 4 {
		t.Fatalf("clone mutation leaked into the original: %+v", gs.Seats[2].Turn)
	}
}
