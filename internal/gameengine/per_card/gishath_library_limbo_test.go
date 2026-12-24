package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Gishath, Sun's Avatar held every revealed card outside all zones while
// the revealed Dinosaurs entered and their ETB triggers ran. The orphan
// sweep retired those cards, and they came back to the library as ceased
// objects (ZoneConservation on a real-deck harness game, seed 908). Every
// revealed card must be in a zone at every event during the trigger.
func TestGishath_RevealedCardsNeverLeaveAllZones(t *testing.T) {
	gs := newGame(t, 2)
	g := addPerm(gs, 0, "Gishath, Sun's Avatar", "creature", "dinosaur")
	rex := addCard(gs, 0, "Ranging Raptors", "creature", "dinosaur")
	forest := addCard(gs, 0, "Forest", "land")
	map1 := addCard(gs, 0, "Expedition Map", "artifact")
	gs.Seats[0].Library = []*gameengine.Card{rex, forest, map1, addCard(gs, 0, "Deep Card", "sorcery")}

	inSomeZone := func(c *gameengine.Card) bool {
		s := gs.Seats[0]
		for _, z := range [][]*gameengine.Card{s.Library, s.Hand, s.Graveyard, s.Exile} {
			for _, x := range z {
				if x == c {
					return true
				}
			}
		}
		for _, p := range s.Battlefield {
			if p.Card == c {
				return true
			}
		}
		return false
	}
	var lost []string
	gs.EventTap = func(_ *gameengine.GameState, ev *gameengine.Event) {
		for _, c := range []*gameengine.Card{rex, forest, map1} {
			if !inSomeZone(c) {
				lost = append(lost, ev.Kind+":"+c.Name)
			}
		}
	}
	gishathCombatDamage(gs, g, map[string]interface{}{
		"source_seat": 0, "source_card": "Gishath, Sun's Avatar", "amount": 3,
	})
	gs.EventTap = nil
	if len(lost) > 0 {
		t.Fatalf("revealed cards in no zone during the trigger: %v", lost)
	}
	lib := gs.Seats[0].Library
	if len(lib) != 3 || lib[0].Name != "Deep Card" {
		t.Errorf("library %v: want Deep Card on top and the two non-Dinosaurs on the bottom", cardNamesPC(lib))
	}
}

func cardNamesPC(cs []*gameengine.Card) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.Name)
	}
	return out
}
