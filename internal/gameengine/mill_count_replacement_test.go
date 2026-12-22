package gameengine

import (
	"slices"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

type millCountOrderHat struct {
	GreedyHatStub
	first      string
	chosenSeat int
}

func (h *millCountOrderHat) OrderReplacements(_ *GameState, seat int, candidates []*ReplacementEffect) []*ReplacementEffect {
	if len(candidates) < 2 {
		return candidates
	}
	for i, effect := range candidates {
		if effect.EventType == "would_mill" && effect.SourcePerm != nil &&
			effect.SourcePerm.Card.DisplayName() == h.first {
			h.chosenSeat = seat
			ordered := slices.Clone(candidates)
			ordered[0], ordered[i] = ordered[i], ordered[0]
			return ordered
		}
	}
	return candidates
}

func TestMillCountReplacement_AffectedPlayerChoosesOrder(t *testing.T) {
	paths := []struct {
		name string
		mill func(*testing.T, *GameState, *Permanent)
	}{
		{"ordinary", func(_ *testing.T, gs *GameState, src *Permanent) {
			resolveMill(gs, src, &gameast.Mill{
				Count:  *gameast.NumInt(2),
				Target: gameast.Filter{Base: "opponent", Quantifier: "each"},
			})
		}},
		{"parsed", func(t *testing.T, gs *GameState, src *Permanent) {
			if !resolveResidualByText(gs, src, "each opponent mills two cards") {
				t.Fatal("expected the parsed mill instruction to be recognized")
			}
		}},
	}
	orders := []struct {
		first string
		want  int
	}{
		{"Bruvac the Grandiloquent", 8},
		{"The Water Crystal", 12},
	}
	for _, path := range paths {
		for _, order := range orders {
			t.Run(path.name+"/"+order.first, func(t *testing.T) {
				gs := newTestGame(t, 2)
				addTestPerm(gs, 0, "Bruvac the Grandiloquent", "creature", "legendary")
				addTestPerm(gs, 0, "The Water Crystal", "artifact", "legendary")
				gs.Seats[1].Library = millLib(1, 15)
				hat := &millCountOrderHat{first: order.first, chosenSeat: -1}
				gs.Seats[1].Hat = hat

				path.mill(t, gs, &Permanent{Card: &Card{Name: "Mill spell"}, Controller: 0})

				if got := len(gs.Seats[1].Graveyard); got != order.want {
					t.Errorf("opponent milled %d cards, want %d", got, order.want)
				}
				if hat.chosenSeat != 1 {
					t.Errorf("replacement chooser was seat %d, want affected seat 1", hat.chosenSeat)
				}
			})
		}
	}
}

func TestMillCountReplacement_ZeroMillDoesNotApply(t *testing.T) {
	gs := newTestGame(t, 2)
	addTestPerm(gs, 0, "The Water Crystal", "artifact", "legendary")
	gs.Seats[1].Library = millLib(1, 8)

	resolveMill(gs, &Permanent{Card: &Card{Name: "Mill spell"}, Controller: 0}, &gameast.Mill{
		Count:  *gameast.NumInt(0),
		Target: gameast.Filter{Base: "opponent", Quantifier: "each"},
	})

	if got := len(gs.Seats[1].Graveyard); got != 0 {
		t.Errorf("mill zero moved %d cards, want 0", got)
	}
}
