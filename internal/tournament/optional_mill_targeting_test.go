package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

type selfMillHat struct {
	*hat.YggdrasilHat
	sawController bool
}

func (h *selfMillHat) ChooseOptionalMillTarget(_ *gameengine.GameState, seat int, _ *gameast.Mill, legal []gameengine.Target) gameengine.Target {
	for _, target := range legal {
		if target.Kind == gameengine.TargetKindSeat && target.Seat == seat {
			h.sawController = true
			return target
		}
	}
	return gameengine.Target{}
}

func TestOptionalPlayerMill_PilotCanChooseController(t *testing.T) {
	for _, cardName := range []string{"Singularity Rupture", "Court of Cunning"} {
		t.Run(cardName, func(t *testing.T) {
			gs := gameengine.NewGameStateSeeded(4, 265102, nil)
			gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
			player := gs.Seats[0]
			pilot := &selfMillHat{YggdrasilHat: hat.NewYggdrasilHatWithNoise(nil, 0, 0)}
			player.Hat = pilot
			for seat, state := range gs.Seats {
				for range 12 {
					state.Library = append(state.Library, &gameengine.Card{
						Name: "Island", Owner: seat, Types: []string{"land", "island"},
					})
				}
			}
			want := 2
			if cardName == "Court of Cunning" {
				player.Battlefield = []*gameengine.Permanent{{
					Card: &gameengine.Card{Name: cardName, Types: []string{"enchantment"}},
				}}
				gs.Phase, gs.Step = "beginning", "upkeep"
				gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
			} else {
				want = 6
				card := &gameengine.Card{
					Name: cardName, Types: []string{"sorcery"}, CMC: 6, ManaCostString: "{3}{U}{B}{B}",
					AST: &gameast.CardAST{Abilities: []gameast.Ability{
						&gameast.Activated{Effect: &gameast.Sequence{Items: []gameast.Effect{
							&gameast.Destroy{Target: gameast.Filter{Base: "creature", Quantifier: "all"}},
							&gameast.Mill{
								Count:  *gameast.NumStr("half_target_library_rounded_down"),
								Target: gameast.Filter{Base: "player", Quantifier: "any", Targeted: true},
							},
						}}},
					}},
				}
				player.Hand = []*gameengine.Card{card}
				gameengine.AddMana(gs, player, "C", 3, "fixture")
				gameengine.AddMana(gs, player, "U", 1, "fixture")
				gameengine.AddMana(gs, player, "B", 2, "fixture")
				if err := gameengine.CastSpell(gs, 0, card, nil); err != nil {
					t.Fatalf("cast %s: %v", cardName, err)
				}
			}

			if got := 12 - len(player.Library); !pilot.sawController || got != want {
				t.Errorf("controller offered = %t, milled %d, want %d", pilot.sawController, got, want)
			}
			for _, other := range gs.Seats[1:] {
				if got := len(other.Library); got != 12 {
					t.Errorf("seat %d library size = %d, want 12 after the pilot stopped", other.Idx, got)
				}
			}
		})
	}
}
