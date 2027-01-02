package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// A sacrifice outlet that makes mana (Phyrexian Altar) is a mana ability,
// which the activation loop left out, so a death-payoff loop never started
// (MAS decision boards altar-*: Phyrexian Altar, Gravecrawler, Zulaport
// Cutthroat). It is offered while a payoff is out and the sacrifice pays
// off (a creature that comes back, or a lethal drain). Sibling off the
// benchmark: Blood Artist. Four seats.
func sacOutletGame(t *testing.T, payoff, recursive bool) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	gs := gameengine.NewGameStateSeeded(4, 2210, nil)
	gs.Active, gs.Phase, gs.Step, gs.Turn = 0, "main", "precombat_main", 12
	for i := range gs.Seats {
		gs.Seats[i].Life = 20
		gs.Seats[i].Hat = hat.NewYggdrasilHatWithNoise(nil, 50, 0)
	}
	altar := &gameengine.Permanent{Card: &gameengine.Card{Name: "Phyrexian Altar", Owner: 0, Types: []string{"artifact"},
		AST: &gameast.CardAST{Name: "Phyrexian Altar", Abilities: []gameast.Ability{&gameast.Activated{
			Cost:   gameast.Cost{Sacrifice: &gameast.Filter{Base: "creature", Quantifier: "one"}},
			Effect: &gameast.AddMana{AnyColorCount: 1}}}}}, Controller: 0, Owner: 0, Flags: map[string]int{}}
	add := func(name, raw string) {
		c := &gameengine.Card{Name: name, Owner: 0, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1}
		if raw != "" {
			c.AST = &gameast.CardAST{Name: name, Abilities: []gameast.Ability{&gameast.Static{Raw: raw}}}
		}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{Card: c, Controller: 0, Owner: 0, Flags: map[string]int{}})
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, altar)
	if payoff {
		add("Blood Artist", "whenever blood artist or another creature dies, target player loses 1 life and you gain 1 life")
	}
	if recursive {
		add("Gravecrawler", "you may cast this card from your graveyard as long as you control a zombie")
	} else {
		add("Grizzly Bears", "")
	}
	return gs, altar
}

func offered(gs *gameengine.GameState, p *gameengine.Permanent) bool {
	for _, o := range buildActivationOptions(gs, 0, "main") {
		if o.Permanent == p {
			return true
		}
	}
	return false
}

func TestSacManaOutlet(t *testing.T) {
	if gs, altar := sacOutletGame(t, true, true); !offered(gs, altar) {
		t.Fatal("payoff + recursive creature: Phyrexian Altar is offered")
	}
	if gs, altar := sacOutletGame(t, false, true); offered(gs, altar) {
		t.Fatal("no death payoff: the Altar is only a mana ability")
	}
	if gs, altar := sacOutletGame(t, true, false); offered(gs, altar) {
		t.Fatal("payoff but nothing comes back and 2 creatures don't drain 20: keep the board")
	}
}
