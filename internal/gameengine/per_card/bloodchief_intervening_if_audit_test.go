package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
	"testing"
)

func bloodchiefAuditGame(t *testing.T, seats int) *gameengine.GameState {
	t.Helper()
	gs := newGame(t, seats)
	gs.EventPolicy = gameengine.EventLogFull
	for _, s := range gs.Seats {
		s.Life = 40
	}
	return gs
}

func TestAuditRemaining_BloodchiefDrainInterveningIf(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		before, after, wantLoss int
	}{
		{"false_at_formation", 2, 3, 0}, {"false_at_resolution", 3, 2, 0}, {"true_both", 3, 3, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := bloodchiefAuditGame(t, 2)
			asc := addPerm(gs, 0, "Bloodchief Ascension", "enchantment")
			asc.Counters["quest"] = tc.before
			driver := addPerm(gs, 0, "Audit driver", "enchantment")
			gs.Seats[1].Library = []*gameengine.Card{addCard(gs, 1, "Milled card", "land")}
			// Changing the counter total after milling inside the parent
			// resolution distinguishes event-time from resolution-time checks.
			ran := false
			gameengine.PushPerCardTrigger(gs, driver, func(gs *gameengine.GameState, _ *gameengine.Permanent, _ map[string]interface{}) {
				ran = true
				gameengine.MillBatch(gs, []int{1}, 1, nil)
				if gs.Seats[1].Life != 40 {
					t.Error("drain resolved inside parent ability")
				}
				asc.Counters["quest"] = tc.after
			}, nil)
			if !ran {
				t.Fatal("parent test ability did not resolve")
			}
			if got := 40 - gs.Seats[1].Life; got != tc.wantLoss {
				t.Errorf("opponent life lost=%d, want %d", got, tc.wantLoss)
			}
			if got := gs.Seats[0].Life - 40; got != tc.wantLoss {
				t.Errorf("controller life gained=%d, want %d", got, tc.wantLoss)
			}
		})
	}
}

func TestAuditRemaining_BloodchiefEndStepInterveningIf(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		initialLoss, addedLoss, want int
	}{
		{"false_at_formation", 1, 1, 0}, {"true_at_formation", 2, 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := bloodchiefAuditGame(t, 2)
			asc := addPerm(gs, 0, "Bloodchief Ascension", "enchantment")
			driver := addPerm(gs, 0, "Audit driver", "enchantment")
			gameengine.LoseLife(gs, 1, tc.initialLoss, "audit")
			ran := false
			gameengine.PushPerCardTrigger(gs, driver, func(gs *gameengine.GameState, _ *gameengine.Permanent, _ map[string]interface{}) {
				ran = true
				gameengine.FireCardTrigger(gs, "end_step", map[string]interface{}{"active_seat": 0})
				if tc.addedLoss > 0 {
					gameengine.LoseLife(gs, 1, tc.addedLoss, "audit")
				}
			}, nil)
			if !ran {
				t.Fatal("parent test ability did not resolve")
			}
			if got := asc.Counters["quest"]; got != tc.want {
				t.Errorf("quest counters=%d, want %d", got, tc.want)
			}
		})
	}
}

func TestAuditRemaining_BloodchiefQuestReplacement(t *testing.T) {
	gs := bloodchiefAuditGame(t, 2)
	asc := addPerm(gs, 0, "Bloodchief Ascension", "enchantment")
	season := addPerm(gs, 0, "Doubling Season", "enchantment")
	gameengine.RegisterDoublingSeason(gs, season)
	// Establish that the replacement fixture really doubles quest counters.
	if got := gameengine.PutCountersTriggered(gs, asc, "quest", 1, asc); got != 2 {
		t.Fatalf("replacement fixture put %d, want 2", got)
	}
	asc.Counters["quest"] = 0
	gameengine.LoseLife(gs, 1, 2, "audit")
	gameengine.FireCardTrigger(gs, "end_step", map[string]interface{}{"active_seat": 0})
	if got := asc.Counters["quest"]; got != 2 {
		t.Errorf("quest counters=%d, want 2", got)
	}
}
