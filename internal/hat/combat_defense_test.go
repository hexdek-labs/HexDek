package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// A defending player had no window to cast Fog, remove an attacker or
// flash in a blocker: PriorityRound returns at once on an empty stack (MAS
// decision boards new-fog-to-live, path-the-attacker ...). Four seats, two
// already out; seat 1 swings two Craw Wurms (12) at seat 0 on 10 life with
// no blockers.
// Holy Day is the sibling off the benchmark; Swords to Plowshares the
// removal.
func defenseGame(t *testing.T, spell string, land string) (*gameengine.GameState, *gameengine.Card) {
	t.Helper()
	corpus, err := astload.Load("../../data/mas-benchmark/ci-ast-sample.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(spell)
	if !ok {
		t.Fatalf("%s not in the sample", spell)
	}
	gs := newTestGame(t, 4)
	gs.Active, gs.Turn = 1, 21
	gs.Seats[0].Life = 10
	gs.Seats[2].Lost, gs.Seats[3].Lost = true, true // seat 0 is the one attacked
	gs.Seats[0].Hat = NewYggdrasilHatWithNoise(nil, 50, 0)
	gs.Seats[1].Hat = &GreedyHat{}
	card := &gameengine.Card{Name: spell, Owner: 0, Types: []string{"instant"}, CMC: 1, ManaCostString: "{W}", AST: ast}
	gs.Seats[0].Hand = []*gameengine.Card{card}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{
		Card: &gameengine.Card{Name: land, Owner: 0, Types: []string{"land", "basic", "plains"}}, Controller: 0, Owner: 0, Flags: map[string]int{}})
	for i := 0; i < 2; i++ {
		gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, &gameengine.Permanent{
			Card:       &gameengine.Card{Name: "Craw Wurm", Owner: 1, Types: []string{"creature"}, BasePower: 6, BaseToughness: 4},
			Controller: 1, Owner: 1, Flags: map[string]int{}, Counters: map[string]int{}})
	}
	return gs, card
}

func TestCombatDefense_FogSavesTheDefender(t *testing.T) {
	gs, _ := defenseGame(t, "Holy Day", "Plains")
	gameengine.CombatPhase(gs)
	if gs.Seats[0].Lost || gs.Seats[0].Life != 10 {
		t.Fatalf("Holy Day prevents the lethal attack; seat 0 life %d lost %v", gs.Seats[0].Life, gs.Seats[0].Lost)
	}
}

func TestCombatDefense_RemovalOnTheAttacker(t *testing.T) {
	gs, _ := defenseGame(t, "Swords to Plowshares", "Plains")
	gameengine.CombatPhase(gs)
	if gs.Seats[0].Lost {
		t.Fatalf("Swords to Plowshares on one Craw Wurm leaves 6 damage at 10 life; seat 0 lost at %d", gs.Seats[0].Life)
	}
}

// At 40 life the attack is not lethal: keep the card.
func TestCombatDefense_NotLethalKeepsTheCard(t *testing.T) {
	gs, card := defenseGame(t, "Holy Day", "Plains")
	gs.Seats[0].Life = 40
	gameengine.CombatPhase(gs)
	if len(gs.Seats[0].Hand) != 1 || gs.Seats[0].Hand[0] != card {
		t.Fatal("a survivable attack doesn't need the Fog")
	}
}
