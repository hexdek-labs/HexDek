package progression

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Dingus Staff ("Whenever a creature dies, this artifact deals 2 damage to
// that creature's controller"): since #1599 the engine damages the dying
// creature's controller. The ally_dies check expected the interpreter's
// reading of base "that" (a creature taking marked damage) and reported
// fire / any_controller_fire on every run.
func dingusTrig(target string) *gameast.Triggered {
	return &gameast.Triggered{
		Trigger: gameast.Trigger{Event: "creature_dies"},
		Effect: &gameast.Damage{Amount: gameast.NumberOrRef{IsInt: true, Int: 2},
			Target: gameast.Filter{Base: target, Quantifier: "one"}},
		Raw: "whenever a creature dies, this artifact deals 2 damage to that creature's controller",
	}
}

func TestAllyDies_DingusStaffHitsDyingCreaturesController(t *testing.T) {
	findings, ran := CheckAllyDiesTrigger("Dingus Staff", dingusTrig("that"))
	if !ran {
		t.Fatal("Dingus Staff should be in scope")
	}
	for _, f := range findings {
		t.Errorf("unexpected finding %s/%s: expected %s actual %s", f.Event, f.Check, f.Expected, f.Actual)
	}
}

// The per-seat expectation keeps its teeth: an effect that hits a fixed
// opponent instead of the dying creature's controller fails the own-side
// death.
func TestAllyDies_DingusStaffWrongPlayerIsCaught(t *testing.T) {
	findings, _ := CheckAllyDiesTrigger("Dingus Staff", dingusTrig("opponent"))
	caught := false
	for _, f := range findings {
		if f.Check == "fire" {
			caught = true
		}
	}
	if !caught {
		t.Fatal("damage to a fixed opponent when your own creature died must be reported")
	}
}
