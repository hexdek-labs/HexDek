package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1507: Dauntless Bodyguard chose nothing and its sacrifice did nothing.
func TestDauntlessBodyguard_SacrificeMakesChosenIndestructible(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	big := addPerm(gs, 0, "Big Friend", "creature")
	big.Card.BasePower, big.Card.BaseToughness = 5, 5
	small := addPerm(gs, 0, "Small Friend", "creature")
	small.Card.BasePower, small.Card.BaseToughness = 1, 1
	guard := addPerm(gs, 0, "Dauntless Bodyguard", "creature")
	guard.Card.BasePower, guard.Card.BaseToughness = 2, 1
	guard.Card.AST = &gameast.CardAST{Name: "Dauntless Bodyguard", Abilities: []gameast.Ability{
		&gameast.Activated{
			Cost:   gameast.Cost{Sacrifice: &gameast.Filter{Base: "this", Quantifier: "one"}},
			Effect: &gameast.ModificationEffect{ModKind: "untyped_effect", Args: []interface{}{"chosen creature gains kw eot"}},
			Raw:    "sacrifice this creature: the chosen creature gains indestructible until end of turn",
		},
	}}
	gameengine.InvokeETBHook(gs, guard)
	if err := gameengine.ActivateAbility(gs, 0, guard, 0, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gameengine.DrainStack(gs)
	if !big.HasKeyword("indestructible") && !gs.HasKeywordOf(big, "indestructible") {
		t.Fatal("the chosen (highest-power) creature did not gain indestructible")
	}
	if gs.HasKeywordOf(small, "indestructible") {
		t.Fatal("the unchosen creature gained indestructible")
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p == guard {
			t.Fatal("Dauntless Bodyguard was not sacrificed")
		}
	}
}
