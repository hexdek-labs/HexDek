package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

type proliferateChoiceTestHat struct {
	*hat.YggdrasilHat
	own       *gameengine.Seat
	permanent *gameengine.Permanent
	phased    *gameengine.Permanent
	sawPhased bool
	decline   bool
}

func (h *proliferateChoiceTestHat) ChooseProliferate(_ *gameengine.GameState, _ int, legal []gameengine.ProliferateCandidate) []int {
	var chosen []int
	for i, candidate := range legal {
		h.sawPhased = h.sawPhased || candidate.Permanent == h.phased
		if !h.decline && (candidate.Player == h.own || candidate.Permanent == h.permanent) {
			chosen = append(chosen, i, i)
		}
	}
	return chosen
}

func TestProliferateChoice_WholeObjectsAndDecline(t *testing.T) {
	for _, tc := range []struct {
		name    string
		decline bool
		want    int
	}{
		{"selected", false, 2},
		{"declined", true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := gameengine.NewGameStateSeeded(4, 265102, nil)
			gs.Active = 0
			own := gs.Seats[0]
			own.PoisonCounters, own.Flags["rad_counters"] = 1, 1
			gs.Seats[1].PoisonCounters = 1
			permanent := &gameengine.Permanent{
				Card: &gameengine.Card{Name: "Counter probe", Types: []string{"artifact", "creature"},
					BasePower: 2, BaseToughness: 2},
				Owner: 1, Controller: 1, Counters: map[string]int{"charge": 1, "+1/+1": 1},
			}
			phased := &gameengine.Permanent{
				Card: &gameengine.Card{Name: "Phased probe", Types: []string{"artifact"}},
				Owner: 1, Controller: 1, PhasedOut: true, Counters: map[string]int{"charge": 1},
			}
			gs.Seats[1].Battlefield = []*gameengine.Permanent{permanent, phased}
			pilot := &proliferateChoiceTestHat{
				YggdrasilHat: hat.NewYggdrasilHatWithNoise(nil, 0, 0),
				own: own, permanent: permanent, phased: phased, decline: tc.decline,
			}
			own.Hat = pilot
			gameengine.ResolveEffect(gs, &gameengine.Permanent{Controller: 0, Card: &gameengine.Card{Name: "Test spell"}},
				&gameast.CounterMod{Op: "proliferate"})
			if own.PoisonCounters != tc.want || own.Flags["rad_counters"] != tc.want ||
				permanent.Counters["charge"] != tc.want || permanent.Counters["+1/+1"] != tc.want {
				t.Fatalf("want %d of all chosen counter kinds; player poison=%d rad=%d, permanent=%v",
					tc.want, own.PoisonCounters, own.Flags["rad_counters"], permanent.Counters)
			}
			if pilot.sawPhased || phased.Counters["charge"] != 1 || gs.Seats[1].PoisonCounters != 1 {
				t.Fatal("a phased-out object or an unselected player was affected")
			}
		})
	}
}
