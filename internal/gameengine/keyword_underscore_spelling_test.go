package gameengine

import (
	"math/rand"
	"testing"
)

// Tape g45 #247/#299: Lyse Hext's handler granted double strike as
// GrantKeywordFlag(perm, "double_strike", ...), which stores
// Flags["kw:double_strike"]. Combat asks for "double strike", so the
// grant was invisible and Lyse dealt damage once.
func TestKeywordUnderscoreSpelling_DoubleStrikeGrantDealsTwice(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(1)), nil)
	gs.Active = 0
	gs.Seats[1].Life = 20
	atk := addCreature(gs, 0, "Lyse Hext", 3, 3)
	GrantKeywordFlag(atk, "double_strike", "test_grant")

	if !gs.HasKeywordOf(atk, "double strike") || !atk.HasKeyword("double strike") {
		t.Fatal("an underscore-spelled double strike grant is not seen as double strike")
	}
	CombatPhase(gs)
	if got := gs.Seats[1].Life; got != 14 {
		t.Fatalf("defender life %d after an unblocked 3/3 with double strike, want 14", got)
	}
}

func TestKeywordUnderscoreSpelling_RawFlagStamps(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(1)), nil)
	p := addCreature(gs, 0, "Probe", 1, 1)
	p.Flags["kw:first_strike"] = 1
	if !p.HasKeyword("first strike") || !gs.HasKeywordOf(p, "first strike") {
		t.Error("Flags[kw:first_strike] should read as first strike")
	}
	if !p.HasKeyword("first_strike") {
		t.Error("the underscore spelling must keep answering for itself")
	}
	if p.HasKeyword("double strike") {
		t.Error("first strike must not read as double strike")
	}
}
