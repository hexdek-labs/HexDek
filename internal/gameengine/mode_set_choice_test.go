package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// modeSetHat answers ChooseModeSet with fixed picks.
type modeSetHat struct {
	GreedyHatStub
	picks []int
	seen  *ModeSetRequest
}

func (h *modeSetHat) ChooseModeSet(_ *GameState, _ int, req ModeSetRequest) []int {
	h.seen = &req
	return h.picks
}

func orMoreGainChoice() *gameast.Choice {
	self := gameast.Filter{Base: "self"}
	return &gameast.Choice{
		Options: []gameast.Effect{
			&gameast.GainLife{Amount: *gameast.NumInt(1), Target: self},
			&gameast.GainLife{Amount: *gameast.NumInt(10), Target: self},
			&gameast.GainLife{Amount: *gameast.NumInt(100), Target: self},
		},
		Pick:   *gameast.NumStr("1+"),
		OrMore: true,
	}
}

// A "choose one or more" triggered ability with no cast-time choice runs
// every mode its controller picks, not just one (CR 700.2b). Four seats,
// the controller is seat 2.
func TestModeSet_TriggeredOrMoreRunsEveryPickedMode(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(3)), nil)
	h := &modeSetHat{picks: []int{2, 0}}
	gs.Seats[2].Hat = h
	src := &Permanent{Card: &Card{Name: "Source", Owner: 2, Types: []string{"enchantment"}}, Controller: 2, Owner: 2, Flags: map[string]int{}}
	before := gs.Seats[2].Life
	resolveChoice(gs, src, orMoreGainChoice())
	if got := gs.Seats[2].Life - before; got != 101 {
		t.Errorf("gained %d life, want 101 (modes 1 and 3)", got)
	}
	if h.seen == nil || h.seen.Min != 1 || h.seen.Max != 3 || len(h.seen.Legal) != 3 {
		t.Errorf("request %+v, want min 1 max 3 and three legal modes", h.seen)
	}
}

// An answer outside the request (an illegal index, a repeat) is ignored:
// the engine falls back to the minimum.
func TestModeSet_InvalidAnswerFallsBackToMinimum(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(3)), nil)
	gs.Seats[1].Hat = &modeSetHat{picks: []int{1, 1, 7}}
	src := &Permanent{Card: &Card{Name: "Source", Owner: 1, Types: []string{"enchantment"}}, Controller: 1, Owner: 1, Flags: map[string]int{}}
	before := gs.Seats[1].Life
	resolveChoice(gs, src, orMoreGainChoice())
	if got := gs.Seats[1].Life - before; got != 1 {
		t.Errorf("gained %d life, want 1 (the minimum, first mode)", got)
	}
}
