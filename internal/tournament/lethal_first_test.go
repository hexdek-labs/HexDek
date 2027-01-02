package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// The commander was cast before the Hat's cast loop and took the mana that
// made an X spell lethal (MAS decision board win-drain: Yargle for 5, then
// Exsanguinate for X = 5, with every opponent on 7 life or less). Real
// sample ASTs; four seats; a 5-mana commander, 12 Swamps, opponents on 9.
func TestLethalXSpellBeforeCommander(t *testing.T) {
	corpus, err := astload.Load("../../data/mas-benchmark/ci-ast-sample.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	exs, _ := corpus.Get("Exsanguinate")
	gs := gameengine.NewGameStateSeeded(4, 2211, nil)
	gs.CommanderFormat = true
	gs.Active, gs.Phase, gs.Step, gs.Turn = 0, "main", "precombat_main", 21
	for i := range gs.Seats {
		gs.Seats[i].Life = 9
		gs.Seats[i].Hat = hat.NewYggdrasilHatWithNoise(nil, 50, 0)
	}
	gs.Seats[0].Life = 30
	seat := gs.Seats[0]
	for i := 0; i < 12; i++ {
		seat.Battlefield = append(seat.Battlefield, &gameengine.Permanent{
			Card: &gameengine.Card{Name: "Swamp", Owner: 0, Types: []string{"land", "basic", "swamp"}}, Controller: 0, Owner: 0, Flags: map[string]int{}})
	}
	card := &gameengine.Card{Name: "Exsanguinate", Owner: 0, Types: []string{"sorcery"}, ManaCostString: "{X}{B}{B}", CMC: 2, AST: exs}
	seat.Hand = []*gameengine.Card{card}
	cmdr := &gameengine.Card{Name: "Big Commander", Owner: 0, Types: []string{"legendary", "creature"}, ManaCostString: "{4}{B}", CMC: 5, BasePower: 9, BaseToughness: 3}
	seat.CommandZone = []*gameengine.Card{cmdr}
	seat.CommanderNames = []string{"Big Commander"}
	if !lethalXSpellInHand(gs, 0) {
		t.Fatal("Exsanguinate for X = 10 kills every opponent on 9")
	}
	runMainPhase(gs, 0, true)
	for s := 1; s < 4; s++ {
		if !gs.Seats[s].Lost {
			t.Fatalf("seat %d (9 life) survives: the commander took Exsanguinate's mana", s)
		}
	}
}
