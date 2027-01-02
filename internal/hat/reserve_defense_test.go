package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// At 10 life facing two Craw Wurms, the Fog and its mana stay for the
// opponent's combat (MAS decision boards live-keep-fog-mana,
// live-fog-and-cultivate). Siblings off the benchmark: Holy Day, Kodama's
// Reach. Four seats.
func reserveGame(t *testing.T, lands int) (*gameengine.GameState, *gameengine.Card, *gameengine.Card) {
	t.Helper()
	gs := newTestGame(t, 4)
	gs.Active, gs.Phase, gs.Step, gs.Turn = 0, "main", "precombat_main", 12
	gs.Seats[0].Life = 10
	for i := 0; i < lands; i++ {
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{
			Card: &gameengine.Card{Name: "Forest", Owner: 0, Types: []string{"land", "basic", "forest"}}, Controller: 0, Owner: 0, Flags: map[string]int{}})
	}
	for i := 0; i < 2; i++ {
		gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, &gameengine.Permanent{
			Card:       &gameengine.Card{Name: "Craw Wurm", Owner: 1, Types: []string{"creature"}, BasePower: 6, BaseToughness: 4},
			Controller: 1, Owner: 1, Flags: map[string]int{}})
	}
	fog := &gameengine.Card{Name: "Holy Day", Owner: 0, Types: []string{"instant"}, CMC: 1, ManaCostString: "{W}",
		AST: &gameast.CardAST{Name: "Holy Day", Abilities: []gameast.Ability{&gameast.Static{Raw: "prevent all combat damage that would be dealt this turn"}}}}
	ramp := &gameengine.Card{Name: "Kodama's Reach", Owner: 0, Types: []string{"sorcery"}, CMC: 3, ManaCostString: "{2}{G}"}
	gs.Seats[0].Hand = []*gameengine.Card{fog, ramp}
	for i := 0; i < 10; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &gameengine.Card{Name: "Forest", Types: []string{"land"}})
	}
	return gs, fog, ramp
}

func TestReserveDefense_KeepsTheFogAndItsMana(t *testing.T) {
	gs, fog, ramp := reserveGame(t, 3)
	h := NewYggdrasilHatWithNoise(nil, 50, 0)
	if got := h.ChooseCastFromHand(gs, 0, []*gameengine.Card{fog, ramp}); got != nil {
		t.Fatalf("three lands: the 3-mana spell would leave Holy Day unpaid and Holy Day belongs to the opponent's combat; got %s", got.Name)
	}
	gs, fog, ramp = reserveGame(t, 4)
	if got := h.ChooseCastFromHand(gs, 0, []*gameengine.Card{fog, ramp}); got == fog {
		t.Fatal("four lands: Holy Day still stays in hand")
	}
	if spendsTheSaversMana(gs, 0, ramp, fog, 1) {
		t.Fatal("four lands: the 3-mana spell leaves one mana for Holy Day")
	}
}

// Drawing more cards than the library holds loses the game (MAS decision
// board live-two-cards-left: Harmonize with two cards left). Sibling off
// the benchmark: Concentrate.
func TestReserveDefense_DrawsPastTheLibrary(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	gs.Seats[0].Library = []*gameengine.Card{{Name: "A"}, {Name: "B"}}
	c := &gameengine.Card{Name: "Concentrate", Owner: 0, Types: []string{"sorcery"},
		AST: &gameast.CardAST{Name: "Concentrate", Abilities: []gameast.Ability{&gameast.Static{Raw: "draw three cards"}}}}
	if !uselessNow(gs, 0, c) {
		t.Fatal("three cards from a library of two loses the game")
	}
	gs.Seats[0].Library = append(gs.Seats[0].Library, &gameengine.Card{Name: "C"})
	if uselessNow(gs, 0, c) {
		t.Fatal("three cards from a library of three is fine")
	}
}
