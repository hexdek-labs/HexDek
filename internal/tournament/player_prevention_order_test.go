package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

type playerPreventionTestHat struct {
	*hat.YggdrasilHat
	preferMindskinner bool
	ordered           bool
}

func (h *playerPreventionTestHat) OrderReplacements(_ *gameengine.GameState, _ int, legal []*gameengine.ReplacementEffect) []*gameengine.ReplacementEffect {
	if len(legal) < 2 {
		return legal
	}
	h.ordered = true
	for _, effect := range legal {
		if (effect.SourcePerm != nil) == h.preferMindskinner {
			return []*gameengine.ReplacementEffect{effect}
		}
	}
	return legal
}

func TestPlayerPreventionOrder_MindskinnerAndShield(t *testing.T) {
	for _, tc := range []struct {
		name             string
		mindskinnerFirst bool
		wantMill         int
		wantShields      int
	}{
		{"shield first", false, 2, 0},
		{"mindskinner first", true, 3, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := gameengine.NewGameStateSeeded(4, 265102, nil)
			gs.Active = 0
			mindskinner := &gameengine.Permanent{
				Card: &gameengine.Card{Name: "The Mindskinner", Types: []string{"creature", "enchantment"},
					BasePower: 10, BaseToughness: 1},
			}
			gs.Seats[0].Battlefield = []*gameengine.Permanent{mindskinner}
			pilot := &playerPreventionTestHat{
				YggdrasilHat: hat.NewYggdrasilHatWithNoise(nil, 0, 0), preferMindskinner: tc.mindskinnerFirst,
			}
			gs.Seats[1].Hat = pilot
			for i, seat := range gs.Seats[1:] {
				for range 5 {
					seat.Library = append(seat.Library, &gameengine.Card{
						Name: "Island", Owner: i + 1, Types: []string{"land", "island"},
					})
				}
			}
			gameengine.AddPreventionShield(gs, gameengine.PreventionShield{TargetSeat: 1, Amount: 1, OneShot: true})
			src := &gameengine.Permanent{Card: &gameengine.Card{Name: "Test damage"}, Controller: 0}

			if damage := gameengine.PreventDamageToPlayer(gs, 1, 3, src); damage != 0 {
				t.Fatalf("damage remaining = %d, want zero", damage)
			}
			if !pilot.ordered || len(gs.PreventionShields) != tc.wantShields {
				t.Fatalf("ordered = %t, shields = %d, want true and %d", pilot.ordered, len(gs.PreventionShields), tc.wantShields)
			}
			for _, seat := range gs.Seats[1:] {
				if got := len(seat.Graveyard); got != tc.wantMill {
					t.Errorf("seat %d milled %d, want %d", seat.Idx, got, tc.wantMill)
				}
			}
		})
	}
}
