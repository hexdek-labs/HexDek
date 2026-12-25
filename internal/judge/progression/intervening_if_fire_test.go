package progression

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/judge/outcome"
)

// Parasitic Strix shape: "When this creature enters, if you control a
// black permanent, target player loses 2 life and you gain 2 life." The
// parser renders the intervening "if" as a Conditional around the first
// clause only, followed by the second clause as a sibling. Since #1475 /
// #1495 the engine checks the condition when the creature enters (CR
// 603.4) and does not trigger at all when it is false. The scaffold board
// has no black permanent, so "no change" is the correct fire result.
func strixTrigger() *gameast.Triggered {
	return &gameast.Triggered{
		Trigger: gameast.Trigger{Event: "etb"},
		Effect: &gameast.Sequence{Items: []gameast.Effect{
			&gameast.Conditional{
				Condition: &gameast.Condition{Kind: "if", Args: []interface{}{"you control a black permanent"}},
				Body:      &gameast.LoseLife{Amount: intRef(2), Target: gameast.Filter{Base: "player", Quantifier: "one", Targeted: true}},
			},
			&gameast.GainLife{Amount: intRef(2), Target: gameast.Filter{Base: "you"}},
		}},
		Raw: "when this creature enters, if you control a black permanent, target player loses 2 life and you gain 2 life",
	}
}

func TestProgression_InterveningIfFalseIsNotAMissedFire(t *testing.T) {
	findings, ran := CheckTrigger("unit:strix", strixTrigger())
	if !ran {
		t.Fatal("intervening-if etb trigger should stay in scope (phantom + wrong-amount checks still apply)")
	}
	for _, f := range findings {
		t.Errorf("%s/%s flagged a correctly skipped intervening-if trigger:\n  expected %s\n  actual   %s",
			f.Event, f.Check, f.Expected, f.Actual)
	}
}

// The fire check still has teeth for an intervening-if trigger: a fire
// with the wrong amount is not "no change" and not the expected delta.
func TestProgression_InterveningIfWrongAmountStillCaught(t *testing.T) {
	tr := strixTrigger()
	allowed := fireExpectation(progressionSpec(), tr)
	if allowed == nil {
		t.Fatal("no expectation")
	}
	// Strix drains 2 on a true condition; gaining 7 is no legal outcome.
	wrong := outcome.NewDelta()
	wrong.LifeBySeat[0] = 7
	for _, exp := range allowed {
		if wrong.Equal(exp) {
			t.Fatal("a wrong-amount delta matched the intervening-if expectation")
		}
	}
}

// Triggers WITHOUT an intervening if keep the strict expectation: a zero
// delta is a missed trigger.
func TestProgression_NoInterveningIfZeroDeltaStillAMiss(t *testing.T) {
	tr := gainLifeTrigger("etb", 3)
	for _, exp := range fireExpectation(progressionSpec(), tr) {
		if exp.Equal(outcome.NewDelta()) {
			t.Fatal("a plain etb trigger must not accept a zero delta as a fire")
		}
	}
	// "do X if Y" (trailing if) is not intervening.
	trailing := &gameast.Triggered{
		Trigger: gameast.Trigger{Event: "etb"},
		Effect: &gameast.Sequence{Items: []gameast.Effect{
			&gameast.GainLife{Amount: intRef(2), Target: gameast.Filter{Base: "you"}},
		}},
		Raw: "when this creature enters, you gain 2 life if you control a black permanent",
	}
	for _, exp := range fireExpectation(progressionSpec(), trailing) {
		if exp.Equal(outcome.NewDelta()) {
			t.Fatal("a trailing 'if' is not an intervening if (CR 603.4)")
		}
	}
}
