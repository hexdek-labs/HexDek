package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Before combat, the hat paid for Ezuri's pump with its Elves' mana, so
// the Elves were tapped and could not attack (MAS decision board
// win-hoof). Sibling off the benchmark: Elvish Warmaster's
// "{5}{G}{G}: Elves you control get +2/+2 and gain deathtouch" with seven
// Llanowar Elves (real sample AST) and no lands. Four seats.
func TestAttackerMana_NoPumpWithTheAttackersMana(t *testing.T) {
	corpus, err := astload.Load("../../data/mas-benchmark/ci-ast-sample.jsonl")
	if err != nil {
		t.Skip("no AST sample")
	}
	elfAST, ok := corpus.Get("Llanowar Elves")
	if !ok {
		t.Fatal("Llanowar Elves not in sample")
	}
	gs := newTestGame(t, 4)
	gs.Active = 0
	gs.Step = "precombat_main"
	seat := gs.Seats[0]
	for i := 0; i < 7; i++ {
		seat.Battlefield = append(seat.Battlefield, &gameengine.Permanent{
			Card:       &gameengine.Card{Name: "Llanowar Elves", Owner: 0, Types: []string{"creature", "elf", "druid"}, BasePower: 1, BaseToughness: 1, AST: elfAST},
			Controller: 0, Owner: 0, Flags: map[string]int{}})
	}
	g := gameast.ManaSymbol{Raw: "{G}", Color: []string{"G"}}
	pump := &gameast.Activated{
		Cost:   gameast.Cost{Mana: &gameast.ManaCost{Symbols: []gameast.ManaSymbol{{Raw: "{5}", Generic: 5}, g, g}}},
		Effect: &gameast.UnknownEffect{RawText: "elves you control get +2/+2 and gain deathtouch until end of turn"},
		Raw:    "{5}{G}{G}: elves you control get +2/+2 and gain deathtouch until end of turn"}
	warmaster := &gameengine.Permanent{Card: &gameengine.Card{Name: "Elvish Warmaster", Owner: 0, Types: []string{"creature", "elf", "warrior"}, BasePower: 2, BaseToughness: 2,
		AST: &gameast.CardAST{Name: "Elvish Warmaster", Abilities: []gameast.Ability{pump}}}, Controller: 0, Owner: 0, Flags: map[string]int{}, SummoningSick: true}
	seat.Battlefield = append(seat.Battlefield, warmaster)
	opt := []gameengine.Activation{{Permanent: warmaster, Ability: 0}}
	if got := NewYggdrasilHatWithNoise(nil, 50, 0).ChooseActivation(gs, 0, opt); got != nil {
		t.Fatal("Elvish Warmaster's pump taps all seven attacking Elves before combat")
	}
}
