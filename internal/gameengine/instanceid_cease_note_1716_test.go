package gameengine

import (
	"strings"
	"testing"
)

// #1716: the census "present in zone ... but not in (Minted - Ceased)"
// line named only the card and zone. It now says when and by what the ID
// was ceased, whether the game was already over, and the card's last zone
// move — the shape behind the Ureni/Esika/Brago hits (a card held outside
// every zone while an elimination's orphan sweep ran, then put back).
func TestCensusFabricationMessage_NamesTheCease_1716(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Seed = 1716
	gs.Turn, gs.Phase, gs.Step = 41, "combat", "declare_attackers"
	c := &Card{Name: "Mox Jasper", Owner: 1, Types: []string{"artifact"}}
	MintOGInstanceID(gs, c)
	gs.Seats[1].Library = append(gs.Seats[1].Library, c)

	// A handler takes the card out of the library and holds it; the game
	// ends; the end-of-game orphan sweep ceases it; the handler puts it back.
	gs.Seats[1].Library = gs.Seats[1].Library[:len(gs.Seats[1].Library)-1]
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["ended"] = 1
	SweepOrphanedInstanceIDs(gs)
	gs.Seats[1].Library = append(gs.Seats[1].Library, c)

	msg := ""
	for _, v := range RunAllInvariants(gs) {
		if v.Name == "ZoneConservation" && strings.Contains(v.Message, "Mox Jasper") {
			msg = v.Message
		}
	}
	if msg == "" {
		t.Fatal("fixture: the census should flag the ceased card back in the library")
	}
	for _, want := range []string{
		"ceased on turn 41 (combat/declare_attackers)",
		"by the orphan sweep",
		"after the game had ended",
		"seed 1716",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("census message lacks %q:\n%s", want, msg)
		}
	}
}
