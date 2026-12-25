package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r7 g605 (from T21): Determined Iteration never populated at
// beginning of combat although its controller had a Halfling token; its
// AST is a bare placeholder with no handler.

func TestDeterminedIteration_PopulatesAHastyTokenThatDiesAtEndStep(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "combat", "beginning_of_combat"
	addPerm(gs, 0, "Determined Iteration", "enchantment")
	halfling := addPerm(gs, 0, "Halfling Token", "creature", "token", "halfling")
	halfling.Card.BasePower, halfling.Card.BaseToughness = 1, 1

	gameengine.FireCardTrigger(gs, "combat_begin", map[string]interface{}{"active_seat": 0})
	gameengine.DrainStack(gs)

	var copyTok *gameengine.Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p != halfling && p.IsToken() {
			copyTok = p
		}
	}
	if copyTok == nil {
		t.Fatal("no token was populated at beginning of combat")
	}
	if !gs.HasKeywordOf(copyTok, "haste") {
		t.Fatal("the populated token lacks haste")
	}

	gs.Phase, gs.Step = "ending", "end"
	gameengine.FireDelayedTriggers(gs, "ending", "end")
	gameengine.DrainStack(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p == copyTok {
			t.Fatal("the populated token was not sacrificed at the next end step")
		}
	}
	stillThere := false
	for _, p := range gs.Seats[0].Battlefield {
		stillThere = stillThere || p == halfling
	}
	if !stillThere {
		t.Fatal("the original token was sacrificed too")
	}
}

func TestDeterminedIteration_OnlyOnYourTurn(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 1
	addPerm(gs, 0, "Determined Iteration", "enchantment")
	halfling := addPerm(gs, 0, "Halfling Token", "creature", "token", "halfling")
	halfling.Card.BasePower, halfling.Card.BaseToughness = 1, 1
	gameengine.FireCardTrigger(gs, "combat_begin", map[string]interface{}{"active_seat": 1})
	gameengine.DrainStack(gs)
	if got := len(gs.Seats[0].Battlefield); got != 2 {
		t.Fatalf("battlefield %d, want 2: it populates only at beginning of combat on your turn", got)
	}
}
