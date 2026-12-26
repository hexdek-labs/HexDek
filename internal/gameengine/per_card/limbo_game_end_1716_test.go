package per_card

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1716: real cards reappeared in a library "not in (Minted - Ceased)".
// Reproduced with prod's Ureni decks (seed 56 of a local pod run): Ureni's
// dig took the top eight cards into a local slice, put the Dragon onto the
// battlefield, and only then put the rest on the bottom. The Dragon's
// entry fired an observer trigger whose CheckEnd eliminated the last
// opponent; the elimination's orphan sweep saw seven cards in no zone and
// ceased them, and the dig then put them back into the library ceased.
// Esika's Prismatic Bridge held its revealed cards the same way.

// limboFixture: 4 seats, seats 2 and 3 already out, seat 0 at 0 life (its
// loss is applied by the next CheckEnd), seat 1 controls the digger and an
// Essence Warden-style watcher whose trigger runs CheckEnd on any entry.
func limboFixture(t *testing.T) *gameengine.GameState {
	t.Helper()
	Reset()
	gs := newGame(t, 4)
	for _, s := range []int{2, 3} {
		gs.Seats[s].Lost = true
		gameengine.HandleSeatElimination(gs, s)
	}
	gs.Seats[0].Life = 0
	watcher := &gameengine.Card{
		Name: "Watcher", Owner: 1, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1,
		AST: &gameast.CardAST{Name: "Watcher", Abilities: []gameast.Ability{
			&gameast.Triggered{
				Trigger: gameast.Trigger{Event: "another_creature_enters"},
				Effect: &gameast.GainLife{
					Amount: gameast.NumberOrRef{IsInt: true, Int: 1},
					Target: gameast.Filter{Base: "self"},
				},
				Raw: "whenever another creature enters, you gain 1 life",
			},
		}},
	}
	gameengine.MintOGInstanceID(gs, watcher)
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, &gameengine.Permanent{
		Card: watcher, Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(),
		Counters: map[string]int{}, Flags: map[string]int{},
	})
	return gs
}

func libCard(gs *gameengine.GameState, seat int, name string, types ...string) *gameengine.Card {
	c := &gameengine.Card{Name: name, Owner: seat, Types: types, BasePower: 5, BaseToughness: 5}
	gameengine.MintOGInstanceID(gs, c)
	return c
}

func assertNoCeasedInLibrary(t *testing.T, gs *gameengine.GameState, seat int) {
	t.Helper()
	if gs.Flags["ended"] != 1 {
		t.Fatalf("fixture: the entry should have ended the game (seat 0 at 0 life is the last opponent)")
	}
	var bad []string
	for _, c := range gs.Seats[seat].Library {
		if _, ceased := gs.CeasedInstanceIDs[c.InstanceID]; ceased {
			bad = append(bad, c.Name)
		}
	}
	if len(bad) > 0 {
		t.Errorf("cards back in seat %d's library with ceased IDs (census: fabrication or stale ceased entry): %s", seat, strings.Join(bad, ", "))
	}
	for _, v := range gameengine.RunAllInvariants(gs) {
		if v.Name == "ZoneConservation" {
			t.Errorf("end-of-game census: %s", v.Message)
		}
	}
}

func TestUreni_GameEndingEntryDoesNotCeaseTheRest_1716(t *testing.T) {
	gs := limboFixture(t)
	ureni := &gameengine.Permanent{
		Card:       libCard(gs, 1, "Ureni of the Unwritten", "creature", "legendary", "dragon"),
		Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(),
		Counters: map[string]int{}, Flags: map[string]int{},
	}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, ureni)
	gs.Seats[1].Library = []*gameengine.Card{libCard(gs, 1, "Big Dragon", "creature", "dragon")}
	for i := 0; i < 9; i++ {
		gs.Seats[1].Library = append(gs.Seats[1].Library, libCard(gs, 1, fmt.Sprintf("Land %d", i), "land"))
	}

	ureniDig(gs, ureni, "attack")

	if len(gs.Seats[1].Library) != 9 {
		t.Fatalf("library has %d cards, want 9 (7 bottomed + 2 untouched)", len(gs.Seats[1].Library))
	}
	assertNoCeasedInLibrary(t, gs, 1)
}

func TestEsikaBridge_GameEndingEntryDoesNotCeaseTheRest_1716(t *testing.T) {
	gs := limboFixture(t)
	bridge := &gameengine.Permanent{
		Card:       libCard(gs, 1, "Esika, God of the Tree // The Prismatic Bridge", "legendary", "enchantment"),
		Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(),
		Counters: map[string]int{}, Flags: map[string]int{},
	}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, bridge)
	for i := 0; i < 4; i++ {
		gs.Seats[1].Library = append(gs.Seats[1].Library, libCard(gs, 1, fmt.Sprintf("Land %d", i), "land"))
	}
	gs.Seats[1].Library = append(gs.Seats[1].Library, libCard(gs, 1, "Big Creature", "creature"))
	gs.Seats[1].Library = append(gs.Seats[1].Library, libCard(gs, 1, "Last Land", "land"))

	esikaBridgeUpkeep(gs, bridge, map[string]interface{}{"active_seat": 1})

	if len(gs.Seats[1].Library) != 5 {
		t.Fatalf("library has %d cards, want 5", len(gs.Seats[1].Library))
	}
	if got := gs.Seats[1].Library[0].Name; got != "Last Land" {
		t.Errorf("top card is %q: the revealed cards go on the BOTTOM, the unrevealed card stays on top", got)
	}
	assertNoCeasedInLibrary(t, gs, 1)
}
