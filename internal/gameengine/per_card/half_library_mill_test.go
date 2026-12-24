package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestRoundedUpHalfLibrary_KitsuneKeepsTarget(t *testing.T) {
	gs := newGame(t, 3)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	addLibrary(gs, 0, "A")
	addLibrary(gs, 1, "A", "B", "C", "D", "E", "F")
	addLibrary(gs, 2, "A", "B", "C", "D", "E")
	card := addCard(gs, 0, "Kitsune's Technique", "sorcery")
	card.AST = &gameast.CardAST{Abilities: []gameast.Ability{
		&gameast.Static{Raw: "target opponent mills half library rounded up"},
	}}
	card.CMC = 1
	gs.Seats[0].ManaPool = 1
	gs.Seats[0].Hand = []*gameengine.Card{card}
	if err := gameengine.CastSpell(gs, 0, card, []gameengine.Target{{Kind: gameengine.TargetKindSeat, Seat: 2}}); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	if gs.Seats[1].Turn.Milled != 0 || gs.Seats[2].Turn.Milled != 3 {
		t.Fatal("the originally announced target must mill half rounded up")
	}
}

func TestFleetSwallower_MillsOnAttackWithoutDamage(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active, gs.Phase, gs.Step = 0, "combat", "declare_attackers"
	source := addPerm(gs, 0, "Fleet Swallower", "creature")
	source.Card.BasePower, source.Card.BaseToughness = 6, 6
	addLibrary(gs, 0, "A")
	addLibrary(gs, 1, "A", "B", "C", "D", "E")
	gameengine.FireCardTrigger(gs, "creature_attacks", map[string]interface{}{"attacker_perm": source})
	if gs.Seats[1].Turn.Milled != 3 || gs.Seats[1].Life != gs.Seats[1].StartingLife {
		t.Fatal("the attack should mill half rounded up before combat damage")
	}
}
