package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape review r2 P3 (g101 #1516-#1521, 5 of 6 games): Gimbal's end-step
// ability put the +1/+1 counter on GIMBAL, used X=1, and made a 0/0
// Gremlin that was not a creature and never died.

func gimbalPerm(gs *gameengine.GameState, seat int) *gameengine.Permanent {
	g := addPerm(gs, seat, "Gimbal, Gremlin Prodigy", "legendary", "creature", "gremlin", "artificer")
	g.Card.BasePower, g.Card.BaseToughness = 2, 2
	g.Card.AST = &gameast.CardAST{Name: "Gimbal, Gremlin Prodigy", Abilities: []gameast.Ability{
		&gameast.Static{Raw: "artifact creatures you control have trample",
			Modification: &gameast.Modification{ModKind: "typed_you_control_have", Args: []interface{}{"artifact creatures", "trample"}}},
		&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "phase", Phase: "end_step"},
			Effect:  &gameast.CreateToken{Count: *gameast.NumInt(1), PT: &[2]int{0, 0}, Types: []string{"red", "gremlin", "artifact"}},
			Raw:     "at the beginning of your end step, create a 0/0 red gremlin artifact creature token",
		},
		&gameast.Static{Raw: "put x +1/+1 counters on it, where x is the number of differently named artifact tokens you control",
			Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{
				&gameast.CounterMod{Op: "put", Count: *gameast.NumStr("x"), CounterKind: "+1/+1",
					Target: gameast.Filter{Base: "it", Quantifier: "one", YouControl: true}},
			}}},
	}}
	return g
}

func artifactToken(gs *gameengine.GameState, seat int, name string) {
	addPerm(gs, seat, name, "token", "artifact")
}

func TestGimbal_EndStepGremlinGetsXCounters(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active, gs.Phase, gs.Step = 0, "ending", "end"
	g := gimbalPerm(gs, 0)
	artifactToken(gs, 0, "Food")
	artifactToken(gs, 0, "Food")
	artifactToken(gs, 0, "Treasure")

	gameengine.FirePhaseTriggers(gs, "ending", "end")
	gameengine.DrainStack(gs)
	gameengine.StateBasedActions(gs)

	if n := g.Counters["+1/+1"]; n != 0 {
		t.Fatalf("Gimbal got %d +1/+1 counter(s); they belong on the Gremlin", n)
	}
	var gremlins []*gameengine.Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() && cardHasType(p.Card, "gremlin") {
			gremlins = append(gremlins, p)
		}
	}
	if len(gremlins) != 1 {
		t.Fatalf("got %d Gremlin tokens, want 1", len(gremlins))
	}
	gr := gremlins[0]
	if !gr.IsCreature() {
		t.Fatalf("the Gremlin is not a creature: types %v", gr.Card.Types)
	}
	// Differently named artifact tokens after creation: Food, Treasure,
	// Gremlin = 3.
	if n := gr.Counters["+1/+1"]; n != 3 {
		t.Fatalf("Gremlin has %d +1/+1 counters, want 3 (Food, Treasure, Gremlin)", n)
	}
	if len(gr.Card.Colors) != 1 || gr.Card.Colors[0] != "R" {
		t.Fatalf("Gremlin colours %v, want [R]", gr.Card.Colors)
	}
}

func TestGimbal_NothingInAnOpponentsEndStep(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active, gs.Phase, gs.Step = 1, "ending", "end"
	gimbalPerm(gs, 0)
	gameengine.FirePhaseTriggers(gs, "ending", "end")
	gameengine.DrainStack(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			t.Fatalf("Gimbal made a token in the opponent's end step")
		}
	}
}
