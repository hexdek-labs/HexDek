package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestAnowonGroupedMill_ReplacementAndDraw(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active, gs.Phase, gs.Step = 0, "combat", "combat_damage"
	anowon := addPerm(gs, 0, "Anowon, the Ruin Thief", "creature")
	anowon.Card.BasePower, anowon.Card.BaseToughness = 2, 2
	first := addPerm(gs, 0, "First Rogue", "creature", "rogue")
	first.Card.TypeLine = "Creature — Rogue"
	first.Card.BasePower, first.Card.BaseToughness = 1, 3
	second := addPerm(gs, 0, "Second Rogue", "creature", "rogue")
	second.Card.TypeLine = "Creature — Rogue"
	second.Card.BasePower, second.Card.BaseToughness = 1, 3
	addPerm(gs, 0, "Bruvac the Grandiloquent", "enchantment")
	addLibrary(gs, 0, "Draw", "Must stay in library")
	addLibrary(gs, 1, "Creature one", "B", "Creature two", "D", "E")
	gs.Seats[1].Library[0].Types = []string{"creature"}
	gs.Seats[1].Library[2].Types = []string{"creature"}

	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{first, second}, nil, false)

	if milled, hand := gs.Seats[1].Turn.Milled, len(gs.Seats[0].Hand); milled != 4 || hand != 1 {
		t.Fatalf("milled %d, drew %d; want 4 and 1", milled, hand)
	}
}
