package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// An opponent's removal aimed at the creature that wins us the game is
// countered (MAS decision board protect-the-winner: Swords to Plowshares
// on Blightsteel Colossus, Swan Song in hand, passed). Real sample ASTs;
// four seats.
func TestProtectKey_CountersRemovalOnTheWinner(t *testing.T) {
	corpus, err := astload.Load("../../data/mas-benchmark/ci-ast-sample.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	sw, _ := corpus.Get("Swan Song")
	stp, _ := corpus.Get("Swords to Plowshares")
	gs := newTestGame(t, 4)
	gs.Active = 1
	swan := &gameengine.Card{Name: "Swan Song", Owner: 0, Types: []string{"instant"}, CMC: 1, ManaCostString: "{U}", AST: sw}
	gs.Seats[0].Hand = []*gameengine.Card{swan}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{
		Card: &gameengine.Card{Name: "Island", Owner: 0, Types: []string{"land", "basic", "island"}}, Controller: 0, Owner: 0, Flags: map[string]int{}})
	colossus := &gameengine.Permanent{Card: &gameengine.Card{Name: "Blightsteel Colossus", Owner: 0, Types: []string{"artifact", "creature"}, BasePower: 11, BaseToughness: 11},
		Controller: 0, Owner: 0, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, colossus)
	card := &gameengine.Card{Name: "Swords to Plowshares", Owner: 1, Types: []string{"instant"}, AST: stp}
	top := &gameengine.StackItem{Kind: "spell", Controller: 1, Card: card, Effect: gameengine.CollectSpellEffectOf(card),
		Targets: []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: colossus, Seat: 0}}}
	gs.Stack = append(gs.Stack, top)
	resp := NewYggdrasilHatWithNoise(nil, 50, 0).ChooseResponse(gs, 0, top)
	if resp == nil || resp.Card != swan {
		t.Fatal("Swan Song counters the Swords to Plowshares aimed at Blightsteel Colossus")
	}
}
