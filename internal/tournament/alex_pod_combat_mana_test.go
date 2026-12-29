package tournament

import (
	"testing"

	ge "github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

const terra = "Terra, Herald of Hope"

func terraGame(t *testing.T, plan bool, lands int) (*ge.GameState, *ge.Permanent) {
	gs := podGame(t, 11)
	h := hat.NewYggdrasilHatWithNoise(nil, 0, 0)
	if plan {
		h.Plan = hat.PlanFor(terra)
	}
	gs.Seats[0].Hat = h
	for i := 0; i < lands; i++ {
		podPut(t, gs, 0, []string{"Swamp", "Plains", "Mountain"}[i%3])
	}
	return gs, podPut(t, gs, 0, terra)
}

// The {2} for Terra's trigger survives the first main phase, but only with the
// plan and only when she can attack.
func TestTerraPlanKeepsMana(t *testing.T) {
	for _, tc := range []struct {
		name       string
		plan, sick bool
		lands      int
		held       int
	}{{"plan", true, false, 4, 2}, {"no plan", false, false, 4, 0}, {"summoning sick", true, true, 4, 0}, {"one land", true, false, 1, 0}} {
		gs, p := terraGame(t, tc.plan, tc.lands)
		p.SummoningSick = tc.sick
		give(t, gs, 0, "Mind Stone", "Night's Whisper")
		if got := len(manaForCombat(gs, gs.Seats[0])); got != tc.held {
			t.Errorf("%s: %d lands held, want %d", tc.name, got, tc.held)
		}
		runMainPhase(gs, 0, true)
		untapped := 0
		for _, l := range gs.Seats[0].Battlefield {
			if l.IsLand() && !l.Tapped {
				untapped++
			}
		}
		if untapped < tc.held {
			t.Errorf("%s: %d lands untapped after the main phase, want %d", tc.name, untapped, tc.held)
		}
	}
}

// Colourless mana is held before the lands that cast Terra's spells.
func TestTerraPlanHoldsColourlessFirst(t *testing.T) {
	for _, tc := range []struct{ have, held []string }{
		{[]string{"Sol Ring", "Mind Stone", "Rogue's Passage"}, []string{"Sol Ring"}},
		{[]string{"Talisman of Indulgence", "Mind Stone", "Rogue's Passage"}, []string{"Mind Stone", "Rogue's Passage"}},
	} {
		gs, _ := terraGame(t, true, 4)
		for _, n := range tc.have {
			podPut(t, gs, 0, n)
		}
		got := manaForCombat(gs, gs.Seats[0])
		ok := len(got) == len(tc.held)
		for _, n := range tc.held {
			ok = ok && got[podFind(gs, 0, n)]
		}
		if !ok {
			t.Errorf("with %v: held %d sources, want %v", tc.have, len(got), tc.held)
		}
	}
}

// With spells to cast as well, Terra still pays for the creature.
func TestTerraPlanPays(t *testing.T) {
	gs, _ := terraGame(t, true, 4)
	give(t, gs, 0, "Mind Stone", "Night's Whisper")
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, podCard(t, "Wall of Omens", 0))
	runMainPhase(gs, 0, true)
	attack(gs, 0)
	if podFind(gs, 0, "Wall of Omens") == nil {
		t.Errorf("no creature returned, life %v", lives(gs))
	}
}
