package tournament

import (
	"slices"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

type radiationOrderHat struct {
	*hat.YggdrasilHat
	radiationFirst bool
	ordered        bool
}

func (h *radiationOrderHat) ChooseBlackMarketModes(*gameengine.GameState, int) ([]string, string) {
	return []string{"draw"}, "test"
}

func (h *radiationOrderHat) OrderTriggers(_ *gameengine.GameState, _ int, triggers []*gameengine.StackItem) []*gameengine.StackItem {
	if len(triggers) != 2 || gameengine.IsRadiationTrigger(triggers[0]) == gameengine.IsRadiationTrigger(triggers[1]) {
		return triggers
	}
	h.ordered = true
	if gameengine.IsRadiationTrigger(triggers[1]) != h.radiationFirst {
		triggers[0], triggers[1] = triggers[1], triggers[0]
	}
	return triggers
}

func TestPrecombatRadiationOrder_BothOrders(t *testing.T) {
	for _, tc := range []struct {
		name           string
		radiationFirst bool
	}{
		{"radiation_first", true},
		{"connections_first", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := gameengine.NewGameStateSeeded(4, 265102, nil)
			gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
			player := gs.Seats[0]
			player.Life = 34
			player.Flags["rad_counters"] = 1
			pilot := &radiationOrderHat{
				YggdrasilHat:   hat.NewYggdrasilHatWithNoise(nil, 0, 0),
				radiationFirst: tc.radiationFirst,
			}
			player.Hat = pilot
			greaves := &gameengine.Card{Name: "Lightning Greaves", Types: []string{"artifact"}}
			windfall := &gameengine.Card{Name: "Windfall", Types: []string{"sorcery"}}
			player.Library = []*gameengine.Card{greaves, windfall}
			player.Battlefield = []*gameengine.Permanent{{
				Card: &gameengine.Card{Name: "Black Market Connections", Types: []string{"enchantment"}},
			}}

			gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
			drew, milled := greaves, windfall
			if tc.radiationFirst {
				drew, milled = windfall, greaves
			}
			if !pilot.ordered || !slices.Contains(player.Hand, drew) || !slices.Contains(player.Graveyard, milled) {
				t.Fatalf("order not honored: ordered=%v hand=%v graveyard=%v", pilot.ordered, player.Hand, player.Graveyard)
			}
			if player.Life != 31 || player.Flags["rad_counters"] != 0 {
				t.Fatalf("want 31 life and no rad, got life=%d rad=%d", player.Life, player.Flags["rad_counters"])
			}
		})
	}
}

func TestPrecombatRadiationOrder_MothmanRecoversWindfall(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 22, "main", "precombat_main"
	player := gs.Seats[0]
	player.Life = 34
	player.Flags["rad_counters"] = 1
	player.CommanderNames = []string{"The Wise Mothman"}
	pilot := hat.NewYggdrasilHatWithNoise(nil, 0, 0)
	player.Hat = pilot
	for range 3 {
		player.Battlefield = append(player.Battlefield, &gameengine.Permanent{
			Card: &gameengine.Card{Name: "Island", Types: []string{"land", "island"}},
		})
	}
	player.Battlefield = append(player.Battlefield, &gameengine.Permanent{
		Card: &gameengine.Card{Name: "Black Market Connections", Types: []string{"enchantment"}},
	})
	for i, count := range []int{7, 4, 6} {
		for range count {
			gs.Seats[i+1].Hand = append(gs.Seats[i+1].Hand, &gameengine.Card{Name: "Forest", Owner: i + 1})
		}
	}
	greaves := &gameengine.Card{Name: "Lightning Greaves", Types: []string{"artifact"}}
	windfall := &gameengine.Card{Name: "Windfall", Types: []string{"sorcery"}, CMC: 3, ManaCostString: "{2}{U}"}
	player.Library = []*gameengine.Card{greaves, windfall}
	pilot.RememberSylvanLibraryReturns(gs, 0, player.Library)

	gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
	if !slices.Contains(player.Hand, windfall) || !slices.Contains(player.Graveyard, greaves) || player.Life != 31 {
		t.Fatalf("pilot should mill Greaves and buy Windfall for two life: hand=%v life=%d", player.Hand, player.Life)
	}
}

type firstMainBatchHat struct {
	*radiationOrderHat
	sources []string
	orders  int
}

func (h *firstMainBatchHat) OrderTriggers(_ *gameengine.GameState, _ int, triggers []*gameengine.StackItem) []*gameengine.StackItem {
	h.orders++
	for _, item := range triggers {
		if gameengine.IsRadiationTrigger(item) {
			h.sources = append(h.sources, "Radiation")
		} else if item.Source != nil {
			h.sources = append(h.sources, item.Source.Card.DisplayName())
		}
	}
	return triggers
}

func TestPrecombatMain_BatchesTypedCardTriggerWithConnectionsAndRadiation(t *testing.T) {
	for _, boundary := range []struct{ phase, step string }{
		{"main", "precombat_main"},
		{"precombat_main", "main"},
	} {
		t.Run(boundary.phase+"/"+boundary.step, func(t *testing.T) {
			gs := gameengine.NewGameStateSeeded(4, 265102, nil)
			gs.Active, gs.Phase, gs.Step = 0, boundary.phase, boundary.step
			player := gs.Seats[0]
			player.Life = 34
			player.Flags["rad_counters"] = 1
			player.Library = []*gameengine.Card{
				{Name: "First library card", Types: []string{"artifact"}},
				{Name: "Second library card", Types: []string{"sorcery"}},
			}
			pilot := &firstMainBatchHat{radiationOrderHat: &radiationOrderHat{
				YggdrasilHat: hat.NewYggdrasilHatWithNoise(nil, 0, 0),
			}}
			player.Hat = pilot
			firstMain := &gameast.Triggered{
				Trigger: gameast.Trigger{Event: "beginning_of_ordinal_step"},
				Effect: &gameast.GainLife{
					Amount: *gameast.NumInt(5),
					Target: gameast.Filter{Base: "controller"},
				},
				Raw: "At the beginning of your first main phase, you gain 5 life.",
			}
			player.Battlefield = []*gameengine.Permanent{
				{Card: &gameengine.Card{
					Name: "Black Market Connections", Types: []string{"enchantment"},
					AST: &gameast.CardAST{Abilities: []gameast.Ability{firstMain}},
				}},
				{Card: &gameengine.Card{
					Name: "Typed first-main fixture", Types: []string{"enchantment"},
					AST: &gameast.CardAST{Abilities: []gameast.Ability{firstMain}},
				}},
			}

			gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)

			slices.Sort(pilot.sources)
			want := []string{"Black Market Connections", "Radiation", "Typed first-main fixture"}
			if pilot.orders != 1 || !slices.Equal(pilot.sources, want) {
				t.Fatalf("got %d order calls for %v, want one order call for %v", pilot.orders, pilot.sources, want)
			}
			if player.Life != 36 || len(player.Hand) != 1 || len(player.Graveyard) != 1 {
				t.Fatalf("expected one draw, one mill, and 36 life; got hand=%v graveyard=%v life=%d",
					player.Hand, player.Graveyard, player.Life)
			}
		})
	}
}
