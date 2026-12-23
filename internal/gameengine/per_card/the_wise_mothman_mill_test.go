package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

type mothmanTargetHat struct {
	testHat
	preferred []*gameengine.Permanent
}

func (h *mothmanTargetHat) ChooseTarget(_ *gameengine.GameState, _ int, _ gameast.Filter, legal []gameengine.Target) gameengine.Target {
	for _, preferred := range h.preferred {
		for _, candidate := range legal {
			if candidate.Permanent == preferred {
				return candidate
			}
		}
	}
	return gameengine.Target{}
}

type mothmanPhaseResponseHat struct {
	testHat
	target *gameengine.Permanent
	saw    bool
}

func (h *mothmanPhaseResponseHat) ChooseResponse(_ *gameengine.GameState, _ int, item *gameengine.StackItem) *gameengine.StackItem {
	if item.Card != nil && item.Card.DisplayName() == "The Wise Mothman" &&
		len(item.Targets) == 1 && item.Targets[0].Permanent == h.target {
		h.saw = true
		h.target.PhasedOut = true
	}
	return nil
}

func mothmanTestCreature(gs *gameengine.GameState, seat int, name string) *gameengine.Permanent {
	p := addPerm(gs, seat, name, "creature")
	p.Card.BasePower, p.Card.BaseToughness = 3, 3
	return p
}

func mothmanTriggerCount(gs *gameengine.GameState) int {
	count := 0
	for _, event := range gs.EventLog {
		if event.Kind == "triggered_ability" && event.Source == "The Wise Mothman" {
			count++
		}
	}
	return count
}

func TestWiseMothmanMill_OneTriggerAndTargetsChosenAtStackPlacement(t *testing.T) {
	gs := newGame(t, 4)
	mothman := mothmanTestCreature(gs, 0, "The Wise Mothman")
	ally := mothmanTestCreature(gs, 0, "Unchosen ally")
	opponent := mothmanTestCreature(gs, 1, "Chosen opponent")
	hat := &mothmanTargetHat{preferred: []*gameengine.Permanent{opponent}}
	gs.Seats[0].Hat = hat
	addLibrary(gs, 1, "Milled spell 1")
	addLibrary(gs, 2, "Milled spell 2")
	addLibrary(gs, 3, "Milled land")
	gs.Seats[3].Library[0].Types = []string{"land"}

	opened := gameengine.BeginTriggerBatch(gs)
	gameengine.MillBatch(gs, []int{1, 2, 3}, 1, nil)
	late := mothmanTestCreature(gs, 0, "Entered before stack placement")
	hat.preferred = append(hat.preferred, late)
	if opponent.Counters["+1/+1"] != 0 {
		t.Error("Mothman resolved before the enclosing batch finished")
	}
	gameengine.EndTriggerBatch(gs, opened)

	if got := mothmanTriggerCount(gs); got != 1 {
		t.Errorf("Mothman trigger count = %d, want 1", got)
	}
	if opponent.Counters["+1/+1"] != 1 || late.Counters["+1/+1"] != 1 {
		t.Errorf("expected one counter each on announced targets, got opponent=%d late=%d",
			opponent.Counters["+1/+1"], late.Counters["+1/+1"])
	}
	if mothman.Counters["+1/+1"] != 0 || ally.Counters["+1/+1"] != 0 {
		t.Error("an unchosen creature received a counter")
	}
}

func TestWiseMothmanMill_DoesNotRetargetAfterAnnouncement(t *testing.T) {
	gs := newGame(t, 2)
	mothman := mothmanTestCreature(gs, 0, "The Wise Mothman")
	chosen := mothmanTestCreature(gs, 0, "Chosen creature")
	gs.Seats[0].Hat = &mothmanTargetHat{preferred: []*gameengine.Permanent{chosen}}
	responder := &mothmanPhaseResponseHat{target: chosen}
	gs.Seats[1].Hat = responder
	addLibrary(gs, 1, "Milled spell")

	gameengine.MillBatch(gs, []int{1}, 1, nil)

	if !responder.saw {
		t.Error("the chosen creature was not on the trigger when priority opened")
	}
	if got := hasEvent(gs, "fizzle"); got != 1 {
		t.Errorf("fizzles = %d, want 1", got)
	}
	if chosen.Counters["+1/+1"] != 0 || mothman.Counters["+1/+1"] != 0 {
		t.Error("the illegal target or a replacement target received a counter")
	}
}

func TestWiseMothmanMill_AllLandsAndNoChosenTargets(t *testing.T) {
	gs := newGame(t, 2)
	mothman := mothmanTestCreature(gs, 0, "The Wise Mothman")
	gameengine.SetKeywordFlags(gs, mothman, "shroud")
	opponent := mothmanTestCreature(gs, 1, "Unchosen opponent")
	addLibrary(gs, 1, "Milled land", "Milled spell")
	gs.Seats[1].Library[0].Types = []string{"land"}

	gameengine.MillBatch(gs, []int{1}, 1, nil)
	if got := mothmanTriggerCount(gs); got != 0 {
		t.Fatalf("a land-only mill caused %d Mothman triggers", got)
	}
	gameengine.MillBatch(gs, []int{1}, 1, nil)
	if got := mothmanTriggerCount(gs); got != 1 {
		t.Errorf("the nonland mill caused %d Mothman triggers, want 1", got)
	}
	if mothman.Counters["+1/+1"] != 0 || opponent.Counters["+1/+1"] != 0 {
		t.Error("a trigger with no chosen targets placed a counter")
	}
}
