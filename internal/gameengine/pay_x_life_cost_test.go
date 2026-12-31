package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// "As an additional cost to cast this spell, pay X life": X is announced
// while casting (CR 601.2b), the life is paid with the other costs (CR
// 601.2h), and the spell's text uses that X when it resolves. Before, the
// cast never asked for X: Toxic Deluge's handler picked its own X at
// resolution and paid the life then, so a caster could not choose a small X.

type lifeXHat struct {
	GreedyHatStub
	x     int
	asked int
}

func (h *lifeXHat) ChooseLifeX(gs *GameState, seatIdx int, card *Card, maxLife int) int {
	h.asked = maxLife
	return h.x
}

func payXLifeSpell(name, cost string, body string) *Card {
	return &Card{
		Name: name, Owner: 0, ManaCostString: cost, CMC: 3,
		Types: []string{"sorcery"},
		AST: &gameast.CardAST{Name: name, Abilities: []gameast.Ability{
			&gameast.Static{Modification: &gameast.Modification{ModKind: "additional_cost",
				Args: []interface{}{"as an additional cost to cast this spell, pay x life"}},
				Raw: "as an additional cost to cast this spell, pay x life"},
			&gameast.Static{Modification: &gameast.Modification{ModKind: "parsed_tail", Args: []interface{}{body}}, Raw: body},
		}},
	}
}

func castPayXLife(t *testing.T, gs *GameState, card *Card, x int) *lifeXHat {
	t.Helper()
	seat := gs.Seats[0]
	hat := &lifeXHat{x: x}
	seat.Hat = hat
	seat.Mana = &ColoredManaPool{B: 2, C: 3}
	seat.ManaPool = seat.Mana.Total()
	seat.Hand = append(seat.Hand, card)
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	for len(gs.Stack) > 0 {
		ResolveStackTop(gs)
	}
	StateBasedActions(gs)
	return hat
}

func TestPayXLife_ToxicDelugeChosenX(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(5)), nil)
	gs.Seats[0].Life = 40
	myr := addBattlefield(gs, 0, "Darksteel Myr", 0, 1, "artifact", "creature")
	wurm := addBattlefield(gs, 1, "Craw Wurm", 6, 4, "creature")
	colossus := addBattlefield(gs, 1, "Blightsteel Colossus", 11, 11, "artifact", "creature")

	hat := castPayXLife(t, gs, payXLifeSpell("Toxic Deluge", "{2}{B}", "all creatures get -x/-x until end of turn"), 4)

	if hat.asked != 40 {
		t.Fatalf("X should be offered up to the life total (40), was offered %d", hat.asked)
	}
	if got := gs.Seats[0].Life; got != 36 {
		t.Fatalf("paid X=4 life: want 36, got %d", got)
	}
	if onBattlefield(gs, myr) || onBattlefield(gs, wurm) {
		t.Fatalf("-4/-4 should kill Darksteel Myr and Craw Wurm")
	}
	if !onBattlefield(gs, colossus) || gs.PowerOf(colossus) != 7 || gs.ToughnessOf(colossus) != 7 {
		t.Fatalf("Blightsteel Colossus should survive as a 7/7, got %d/%d on=%v", gs.PowerOf(colossus), gs.ToughnessOf(colossus), onBattlefield(gs, colossus))
	}
}

// Sibling (not on the benchmark): Hatred, "target creature gets +X/+0 until
// end of turn", pays the chosen X once and pumps by it.
func TestPayXLife_HatredPumpsByChosenX(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(5)), nil)
	gs.Seats[0].Life = 30
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")

	castPayXLife(t, gs, payXLifeSpell("Hatred", "{3}{B}{B}", "target creature gets +x/+0 until end of turn"), 7)

	if got := gs.Seats[0].Life; got != 23 {
		t.Fatalf("paid X=7 life: want 23, got %d", got)
	}
	if gs.PowerOf(bear) != 9 || gs.ToughnessOf(bear) != 2 {
		t.Fatalf("Grizzly Bears should be 9/2, got %d/%d", gs.PowerOf(bear), gs.ToughnessOf(bear))
	}
}

// A Hat without ChooseLifeX never pays its whole life total.
func TestPayXLife_DefaultNeverPaysWholeLife(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(5)), nil)
	gs.Seats[0].Life = 5
	addBattlefield(gs, 1, "Blightsteel Colossus", 11, 11, "artifact", "creature")
	card := payXLifeSpell("Toxic Deluge", "{2}{B}", "all creatures get -x/-x until end of turn")
	gs.Seats[0].Hat = &GreedyHatStub{}
	if x := chooseAdditionalCostLifeX(gs, 0, card); x != 4 {
		t.Fatalf("default X should stop one short of the life total (4), got %d", x)
	}
}
