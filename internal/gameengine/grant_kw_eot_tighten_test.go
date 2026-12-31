package gameengine

import (
	"math/rand"
	"testing"
)

// The "<subject> gains <keywords> until end of turn" text matcher used to
// grant the keywords out of any sentence containing that phrase, dropping
// the P/T change, the condition or the rest of the sentence. 4 seats.

func grantKwGame4() (*GameState, *Permanent) {
	gs := NewGameState(4, rand.New(rand.NewSource(77)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	src := &Permanent{Card: &Card{Name: "Grant Source", Owner: 0}, Controller: 0, Owner: 0, Flags: map[string]int{}}
	return gs, src
}

// Odric, Lunarch Marshal / Majestic Myriarch: "... gain first strike until
// end of turn if a creature you control has first strike".
func TestGrantKwEOT_ConditionIsRead(t *testing.T) {
	const raw = "creatures you control gain first strike until end of turn if a creature you control has first strike"
	gs, src := grantKwGame4()
	bear := ownCreature(gs, 0, 2, 2, "Bear")
	resolveResidualByText(gs, src, raw)
	if bear.HasKeyword("first strike") {
		t.Fatal("no creature has first strike: the condition is false, nothing is granted")
	}
	knight := ownCreature(gs, 0, 2, 2, "Knight")
	knight.GrantedAbilities = append(knight.GrantedAbilities, "first strike")
	if !resolveResidualByText(gs, src, raw) || !bear.HasKeyword("first strike") {
		t.Fatal("a creature has first strike: the Bear gains it")
	}
}

// Wose Pathfinder: "another target creature gets +3/+3 and gains trample
// until end of turn" -- main granted trample and dropped the +3/+3.
func TestGrantKwEOT_KeepsPTChange(t *testing.T) {
	gs, src := grantKwGame4()
	bear := ownCreature(gs, 0, 2, 2, "Bear")
	resolveResidualByText(gs, src, "another target creature gets +3/+3 and gains trample until end of turn")
	if bear.HasKeyword("trample") && gs.PowerOf(bear) != 5 {
		t.Fatalf("trample without the +3/+3: %d/%d", gs.PowerOf(bear), gs.ToughnessOf(bear))
	}
	if gs.PowerOf(bear) != 5 || gs.ToughnessOf(bear) != 5 || !bear.HasKeyword("trample") {
		t.Fatalf("want 5/5 trample, got %d/%d trample=%v", gs.PowerOf(bear), gs.ToughnessOf(bear), bear.HasKeyword("trample"))
	}
}

// "Until end of turn, target creature you control gains flying" is the
// same grant with the duration first.
func TestGrantKwEOT_LeadingDuration(t *testing.T) {
	gs, src := grantKwGame4()
	bear := ownCreature(gs, 0, 2, 2, "Bear")
	if !resolveResidualByText(gs, src, "until end of turn, target creature you control gains flying") || !bear.HasKeyword("flying") {
		t.Fatal("the Bear gains flying")
	}
}

// Gideon Blackblade ("gains your choice of vigilance, lifelink, or
// indestructible") and Kick in the Door ("gains haste until end of turn
// and can't be blocked by Walls this turn"): half a sentence is not
// granted; the clause stays unresolved.
func TestGrantKwEOT_NoHalfSentence(t *testing.T) {
	for _, raw := range []string{
		"up to one other target creature you control gains your choice of vigilance, lifelink, or indestructible until end of turn",
		"that creature gains haste until end of turn and can't be blocked by walls this turn",
		"target creature becomes a 0/1 and gains defender until end of turn",
	} {
		gs, src := grantKwGame4()
		bear := ownCreature(gs, 0, 2, 2, "Bear")
		if resolveGrantKeywordEOTText(gs, src, raw) || len(bear.GrantedAbilities) != 0 {
			t.Fatalf("granted %v from %q", bear.GrantedAbilities, raw)
		}
	}
}
