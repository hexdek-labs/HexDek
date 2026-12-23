package tournament

import (
	"slices"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

func TestMothmanWindfallLine_DeploysBruvacAndBogBeforeReload(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	gs.CommanderFormat = true
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 22, "main", "precombat_main"
	player := gs.Seats[0]
	player.Life = 31
	player.CommanderNames = []string{"The Wise Mothman"}
	player.Hat = hat.NewYggdrasilHatWithNoise(nil, 0, 0)
	bruvac := &gameengine.Card{Name: "Bruvac the Grandiloquent", Types: []string{"creature"}, CMC: 3, ManaCostString: "{2}{U}", BasePower: 1, BaseToughness: 4}
	bog := &gameengine.Card{Name: "Bojuka Bog", Types: []string{"land"}}
	windfall := &gameengine.Card{Name: "Windfall", Types: []string{"sorcery"}, CMC: 3, ManaCostString: "{2}{U}"}
	monument := &gameengine.Card{Name: "Riverchurn Monument", Types: []string{"artifact"}, CMC: 2, ManaCostString: "{1}{U}"}
	drownyard := &gameengine.Card{Name: "Nephalia Drownyard", Types: []string{"land"}}
	player.Hand = []*gameengine.Card{bog, monument, bruvac, drownyard, windfall}
	for range 7 {
		player.Battlefield = append(player.Battlefield, &gameengine.Permanent{
			Card: &gameengine.Card{Name: "Island", Types: []string{"land", "island"}},
		})
	}
	for i, seat := range gs.Seats {
		for range 10 {
			seat.Library = append(seat.Library, &gameengine.Card{Name: "Island", Types: []string{"land", "island"}, Owner: i})
		}
	}
	for i, count := range []int{7, 4, 6} {
		for range count {
			gs.Seats[i+1].Hand = append(gs.Seats[i+1].Hand, &gameengine.Card{Name: "Forest", Owner: i + 1})
		}
	}
	exileTarget := &gameengine.Card{Name: "Reanimate", Owner: 2}
	gs.Seats[2].Graveyard = []*gameengine.Card{exileTarget}

	runMainPhase(gs, 0, true)
	var plays []string
	for _, event := range gs.EventLog {
		if event.Seat == 0 && (event.Kind == "cast" || event.Kind == "play_land") {
			plays = append(plays, event.Source)
		}
	}
	if !slices.Equal(plays, []string{"Bruvac the Grandiloquent", "Bojuka Bog", "Windfall"}) {
		t.Fatalf("plays = %v, want Bruvac, Bog, Windfall", plays)
	}
	if !slices.Contains(gs.Seats[2].Exile, exileTarget) {
		t.Fatal("Bog did not exile the existing graveyard")
	}
	if !slices.Contains(player.Graveyard, monument) || !slices.Contains(player.Graveyard, drownyard) {
		t.Fatal("Windfall did not discard the two cards left in hand")
	}
	for i, seat := range gs.Seats {
		if len(seat.Hand) != 7 || len(seat.Library) != 3 {
			t.Errorf("seat %d: hand=%d library=%d, want seven drawn cards", i, len(seat.Hand), len(seat.Library))
		}
	}
}
