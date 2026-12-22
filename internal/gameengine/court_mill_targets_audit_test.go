package gameengine

import (
	"slices"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

type courtAuditHat struct {
	GreedyHatStub
	opponentsOnly bool
	pass          bool
}

func (h courtAuditHat) ChooseOptionalMillTarget(gs *GameState, controller int, effect *gameast.Mill, legal []Target) Target {
	if h.opponentsOnly {
		for _, target := range legal {
			if target.Seat != controller {
				return target
			}
		}
		return Target{}
	}
	return h.ChooseTarget(gs, controller, effect.Target, legal)
}

func (h courtAuditHat) ChooseTarget(_ *GameState, _ int, _ gameast.Filter, legal []Target) Target {
	if h.pass || len(legal) == 0 {
		return Target{}
	}
	return legal[0]
}

func TestCourtMillTargets_RespectsPilotPreferenceAndExplicitChoices(t *testing.T) {
	for _, tc := range []struct {
		name     string
		hat      courtAuditHat
		explicit []Target
		want     []int
	}{
		{name: "pilot preference", hat: courtAuditHat{opponentsOnly: true}, want: []int{1, 2, 3}},
		{name: "other pilots", want: []int{0, 1, 2, 3}},
		{name: "zero targets", hat: courtAuditHat{pass: true}},
		{name: "explicit self", hat: courtAuditHat{opponentsOnly: true},
			explicit: []Target{{Kind: TargetKindSeat, Seat: 0}}, want: []int{0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := NewGameStateSeeded(4, 154101, nil)
			gs.Seats[0].Hat = &tc.hat
			item := PushStackItem(gs, &StackItem{
				Controller: 0,
				Targets:    tc.explicit,
				Kind:       "triggered",
				Effect: &gameast.Mill{
					Count:  *gameast.NumInt(2),
					Target: gameast.Filter{Base: "player", Quantifier: "any", Targeted: true},
				},
			})
			got := stackPlayerTargets(item.Targets)
			slices.Sort(got)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("targets = %v, want %v", got, tc.want)
			}
		})
	}
}
