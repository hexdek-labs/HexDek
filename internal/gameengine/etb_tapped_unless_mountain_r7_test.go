package gameengine

import "testing"

// Tape r7 g601: Sulfur Falls ("enters tapped unless you control an Island
// or a Mountain") entered tapped while its controller had Tropical Island
// (Land — Forest Island) out. "mountain" contains "mount", so the clause
// was read as the Mount/Vehicle condition.

func TestEtbTappedUnless_IslandOrMountainNotReadAsMount(t *testing.T) {
	gs := newTestGame(t, 2)
	trop := addTestPerm(gs, 0, "Tropical Island", "land", "forest", "island")
	trop.Card.TypeLine = "Land — Forest Island"
	p := mkTaplandUnless(gs, 0, "you control an island or a mountain")
	ApplyEntersTappedUnless(gs, p)
	if p.Tapped {
		t.Fatal("Sulfur Falls should enter untapped when you control an Island")
	}
}

func TestEtbTappedUnless_MountainIsNotAMount(t *testing.T) {
	gs := newTestGame(t, 2)
	mtn := addTestPerm(gs, 0, "Mountain", "basic", "land", "mountain")
	mtn.Card.TypeLine = "Basic Land — Mountain"
	p := mkTaplandUnless(gs, 0, "you control a mount or vehicle")
	ApplyEntersTappedUnless(gs, p)
	if !p.Tapped {
		t.Fatal("a Mountain is not a Mount: the land should enter tapped")
	}
	addTestPerm(gs, 0, "Smuggler's Copter", "artifact", "vehicle")
	q := mkTaplandUnless(gs, 0, "you control a mount or vehicle")
	ApplyEntersTappedUnless(gs, q)
	if q.Tapped {
		t.Fatal("you control a Vehicle: the land should enter untapped")
	}
}
