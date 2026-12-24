package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// designations_1275_test.go — #1275. The city's blessing, the enduring
// story and speed were handed to every player: anyone with 10 permanents
// got the blessing, and anyone who dealt damage gained speed on any turn.
// Each belongs only to a player who controls the keyword's card, and speed
// rises only during its player's own turn.

func TestAscend_RequiresAnAscendPermanent(t *testing.T) {
	gs := newCombatGame(t)
	for i := 0; i < 10; i++ {
		addBattlefield(gs, 0, "Bear", 2, 2, "creature")
	}
	CheckAscend(gs, 0)
	if HasCitysBlessing(gs, 0) {
		t.Fatal("10 permanents but no ascend permanent: no city's blessing")
	}
	p := addBattlefield(gs, 0, "Ascend Probe", 1, 1, "creature")
	p.Card.AST = &gameast.CardAST{Name: "Ascend Probe", Abilities: []gameast.Ability{&gameast.Keyword{Name: "ascend", Raw: "ascend"}}}
	CheckAscend(gs, 0)
	if !HasCitysBlessing(gs, 0) {
		t.Fatal("ascend permanent with 11 permanents should give the city's blessing")
	}
}

func TestSpeed_OnlyWithSpeedAndOnYourTurn(t *testing.T) {
	gs := newSpeedGame(t)
	gs.Active = 0
	if AdvanceSpeed(gs, 0) || SpeedOf(gs, 0) != 0 {
		t.Fatal("a player with no speed gained speed from dealing damage")
	}
	gs.Seats[1].Speed = 1
	if AdvanceSpeed(gs, 1) || SpeedOf(gs, 1) != 1 {
		t.Fatal("speed rose on another player's turn")
	}
}

func TestStartYourEngines_KeywordSetsSpeed(t *testing.T) {
	gs := newSpeedGame(t)
	p := newSpeedAttacker(0, "Engine Probe", 2)
	p.Card.AST = &gameast.CardAST{Name: "Engine Probe", Abilities: []gameast.Ability{&gameast.Keyword{Name: "start your engines!", Raw: "start your engines!"}}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	sba704_5aa(gs)
	if SpeedOf(gs, 0) != 1 {
		t.Fatalf("controlling a start-your-engines! permanent should set speed to 1, got %d", SpeedOf(gs, 0))
	}
	if SpeedOf(gs, 1) != 0 {
		t.Fatal("the other player has no start-your-engines! permanent")
	}
}
