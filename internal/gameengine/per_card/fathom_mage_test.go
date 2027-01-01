package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestFathomMage_DoubledCountersQueueSeparateDraws(t *testing.T) {
	gs := newGame(t, 2)
	gs.EventPolicy = gameengine.EventLogFull
	gs.Seats[0].Hat = &fathomMageChoiceHat{}
	mage := addPerm(gs, 0, "Fathom Mage", "creature")
	mage.Card.BasePower, mage.Card.BaseToughness = 1, 1
	source := addPerm(gs, 0, "Doubling Season", "enchantment")
	gameengine.RegisterDoublingSeason(gs, source)
	addLibrary(gs, 0, "Island", "Forest", "Swamp")

	gameengine.PushPerCardTrigger(gs, source, func(gs *gameengine.GameState, source *gameengine.Permanent, _ map[string]interface{}) {
		if placed := gameengine.PutCountersTriggered(gs, mage, "+1/+1", 1, source); placed != 2 {
			t.Errorf("placed %d counters, want 2", placed)
		}
		if len(gs.Seats[0].Hand) != 0 {
			t.Error("Fathom Mage drew before the parent ability finished")
		}
	}, nil)

	if got := len(gs.Seats[0].Hand); got != 2 {
		t.Errorf("hand contains %d cards, want 2", got)
	}
	var parentID int
	triggerIDs := map[int]bool{}
	drawIDs := map[int]bool{}
	for _, ev := range gs.EventLog {
		switch {
		case ev.Kind == "stack_push" && ev.Source == "Doubling Season":
			parentID, _ = ev.Details["stack_id"].(int)
		case ev.Kind == "stack_push" && ev.Source == "Fathom Mage":
			id, _ := ev.Details["stack_id"].(int)
			if id == 0 || id == parentID || parentID == 0 || ev.Details["triggering_stack_id"] != parentID {
				t.Errorf("unexpected Fathom Mage stack push: %v", ev.Details)
			}
			triggerIDs[id] = true
		case ev.Kind == "draw" && ev.Source == "Fathom Mage":
			id, _ := ev.Details["resolution_stack_id"].(int)
			if !triggerIDs[id] || drawIDs[id] || ev.Amount != 1 {
				t.Errorf("unexpected Fathom Mage draw: %+v", ev)
			}
			drawIDs[id] = true
		}
	}
	if len(triggerIDs) != 2 || len(drawIDs) != 2 {
		t.Errorf("trigger IDs %v, draw IDs %v, want two linked pairs", triggerIDs, drawIDs)
	}
}

type fathomMageChoiceHat struct {
	testHat
	mode int
}

func (h *fathomMageChoiceHat) ChooseOptionalAction(*gameengine.GameState, int, gameengine.OptionalActionOffer) bool {
	return h.mode == 0
}

type passModeHat struct{ testHat }

func (*passModeHat) ChooseMode(*gameengine.GameState, int, []gameast.Effect) int { return 1 }

func TestFathomMage_EvolveAndOptionalDraw(t *testing.T) {
	for _, tc := range []struct {
		name  string
		hat   gameengine.Hat
		draws int
	}{
		{name: "accept", hat: &fathomMageChoiceHat{}, draws: 1},
		{name: "mode picker would pass", hat: &passModeHat{}, draws: 1},
		{name: "decline", hat: &fathomMageChoiceHat{mode: 1}, draws: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := newGame(t, 2)
			gs.EventPolicy = gameengine.EventLogFull
			gs.Seats[0].Hat = tc.hat
			mage := addPerm(gs, 0, "Fathom Mage", "creature")
			mage.Card.BasePower, mage.Card.BaseToughness = 1, 1
			mage.Card.AST = &gameast.CardAST{
				Name:      "Fathom Mage",
				Abilities: []gameast.Ability{&gameast.Keyword{Name: "evolve"}},
			}
			beast := addPerm(gs, 0, "Test Beast", "creature")
			beast.Card.BasePower, beast.Card.BaseToughness = 3, 3
			addLibrary(gs, 0, "Island", "Forest")

			gameengine.PutCountersTriggered(gs, beast, "+1/+1", 1, beast)
			gameengine.PutCountersTriggered(gs, mage, "charge", 1, beast)
			gameengine.FireObserverETBTriggers(gs, beast)

			if got := mage.Counters["+1/+1"]; got != 1 {
				t.Errorf("evolve placed %d +1/+1 counters, want 1", got)
			}
			if got := len(gs.Seats[0].Hand); got != tc.draws {
				t.Errorf("hand contains %d cards, want %d", got, tc.draws)
			}
			var evolveID, drawID int
			for _, ev := range gs.EventLog {
				if ev.Kind != "stack_push" || ev.Source != "Fathom Mage" {
					continue
				}
				id, _ := ev.Details["stack_id"].(int)
				if evolveID == 0 && id != 0 && ev.Details["triggering_stack_id"] == nil {
					evolveID = id
				} else if drawID == 0 && id != 0 && id != evolveID &&
					ev.Details["triggering_stack_id"] == evolveID {
					drawID = id
				} else {
					t.Fatalf("unexpected Fathom Mage stack item: %v", ev.Details)
				}
			}
			if evolveID == 0 || drawID == 0 {
				t.Fatalf("expected evolve and its child draw trigger, got stack IDs %d/%d", evolveID, drawID)
			}
		})
	}
}

func TestFathomMage_CountersPlacedWhileEntering(t *testing.T) {
	gs := newGame(t, 2)
	gs.Seats[0].Hat = &fathomMageChoiceHat{}
	mage := addPerm(gs, 0, "Fathom Mage", "creature")
	mage.Card.BasePower, mage.Card.BaseToughness = 1, 1
	mage.Card.AST = &gameast.CardAST{
		Name: "Fathom Mage",
		Abilities: []gameast.Ability{
			&gameast.Static{
				Modification: &gameast.Modification{
					ModKind: "etb_with_counters",
					Args:    []interface{}{2, "+1/+1"},
				},
			},
		},
	}
	addLibrary(gs, 0, "Island", "Forest", "Swamp")

	gameengine.FirePermanentETBTriggers(gs, mage)

	if counters, hand := mage.Counters["+1/+1"], len(gs.Seats[0].Hand); counters != 2 || hand != 2 {
		t.Errorf("after entering: counters = %d, hand = %d, want 2 of each", counters, hand)
	}
}

func TestFathomMage_ProliferateReportsActualCounterPlacement(t *testing.T) {
	gs := newGame(t, 2)
	mage := addPerm(gs, 0, "Fathom Mage", "creature")
	mage.Card.BasePower, mage.Card.BaseToughness = 1, 1
	mage.Counters["+1/+1"], mage.Counters["charge"] = 1, 1
	source := addPerm(gs, 0, "Doubling Season", "enchantment")
	gameengine.RegisterDoublingSeason(gs, source)
	addLibrary(gs, 0, "Island", "Forest", "Swamp")

	// Exercise the parsed effect route used by combat-damage proliferate.
	gameengine.ResolveEffect(gs, source, &gameast.CounterMod{Op: "proliferate", CounterKind: "any"})

	if got := mage.Counters["+1/+1"]; got != 3 {
		t.Errorf("+1/+1 counters = %d, want 3 after doubling", got)
	}
	if got := len(gs.Seats[0].Hand); got != 2 {
		t.Errorf("draws = %d, want one for each added +1/+1 counter", got)
	}
}

func TestFathomMage_MothmanMillCounterTriggersDraw(t *testing.T) {
	gs := newGame(t, 2)
	gs.EventPolicy = gameengine.EventLogFull
	mothmanTestCreature(gs, 0, "The Wise Mothman")
	mage := mothmanTestCreature(gs, 0, "Fathom Mage")
	gs.Seats[0].Hat = &mothmanTargetHat{preferred: []*gameengine.Permanent{mage}}
	addLibrary(gs, 0, "Island", "Forest")
	addLibrary(gs, 1, "Nonland to mill")

	gameengine.MillBatch(gs, []int{1}, 1, nil)

	if mage.Counters["+1/+1"] != 1 || len(gs.Seats[0].Hand) != 1 {
		t.Fatalf("expected one Mothman counter and one Fathom Mage draw, got %d/%d",
			mage.Counters["+1/+1"], len(gs.Seats[0].Hand))
	}
	var mothmanID, mageID int
	for _, ev := range gs.EventLog {
		switch {
		case ev.Kind == "stack_push" && ev.Source == "The Wise Mothman":
			mothmanID, _ = ev.Details["stack_id"].(int)
		case ev.Kind == "stack_push" && ev.Source == "Fathom Mage":
			mageID, _ = ev.Details["stack_id"].(int)
			if mothmanID == 0 || ev.Details["triggering_stack_id"] != mothmanID {
				t.Fatalf("Fathom Mage stack item lacks its Mothman parent: %v", ev.Details)
			}
		case ev.Kind == "draw" && ev.Source == "Fathom Mage":
			if mageID == 0 || ev.Details["resolution_stack_id"] != mageID {
				t.Fatalf("draw lacks its Fathom Mage stack attribution: %v", ev.Details)
			}
			return
		}
	}
	t.Fatal("no attributable Fathom Mage draw")
}
