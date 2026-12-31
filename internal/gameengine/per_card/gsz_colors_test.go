package per_card

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Green Sun's Zenith looked for green only in fixture type tags ("pip:G"),
// so a real library card (colour in Card.Colors) was never found.

func gszGame(lib ...*gameengine.Card) *gameengine.GameState {
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(9)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	gs.Seats[0].Library = append(gs.Seats[0].Library, lib...)
	return gs
}

func gszResolve(gs *gameengine.GameState, x int) *gameengine.Card {
	gsz := &gameengine.Card{Name: "Green Sun's Zenith", Owner: 0, Types: []string{"sorcery"}, Colors: []string{"G"}}
	greenSunsZenithResolve(gs, &gameengine.StackItem{Card: gsz, Controller: 0, ChosenX: x})
	return gsz
}

func gszOnField(gs *gameengine.GameState, name string) bool {
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.DisplayName() == name {
			return true
		}
	}
	return false
}

func TestGSZ_FindsGreenCreatureByColors(t *testing.T) {
	elves := &gameengine.Card{Name: "Fyndhorn Elves", Owner: 0, Types: []string{"creature", "elf", "druid"}, Colors: []string{"G"}, CMC: 1, ManaCostString: "{G}", TypeLine: "Creature — Elf Druid"}
	wurm := &gameengine.Card{Name: "Craw Wurm", Owner: 0, Types: []string{"creature", "wurm"}, Colors: []string{"G"}, CMC: 6, ManaCostString: "{4}{G}{G}"}
	bolt := &gameengine.Card{Name: "Goblin Guide", Owner: 0, Types: []string{"creature", "goblin"}, Colors: []string{"R"}, CMC: 1, ManaCostString: "{R}"}
	gs := gszGame(bolt, wurm, elves)
	gszResolve(gs, 2)
	if !gszOnField(gs, "Fyndhorn Elves") {
		t.Fatalf("Green Sun's Zenith for X=2 should put Fyndhorn Elves onto the battlefield")
	}
	if gszOnField(gs, "Goblin Guide") || gszOnField(gs, "Craw Wurm") {
		t.Fatalf("only a green creature with mana value 2 or less may be found")
	}
}

// Sibling (not on the benchmark): Dryad Arbor, a green land creature, at
// X=0.
func TestGSZ_FindsDryadArborAtZero(t *testing.T) {
	arbor := &gameengine.Card{Name: "Dryad Arbor", Owner: 0, Types: []string{"land", "creature", "forest", "dryad"}, Colors: []string{"G"}, CMC: 0}
	gs := gszGame(arbor)
	gszResolve(gs, 0)
	if !gszOnField(gs, "Dryad Arbor") {
		t.Fatalf("Green Sun's Zenith for X=0 should find Dryad Arbor")
	}
}
