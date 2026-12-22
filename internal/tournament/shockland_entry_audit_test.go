package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

func TestShocklandEntryAudit_PayOnceAndEnterUntapped(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	player := gs.Seats[0]
	player.Life = 40
	player.Hat = hat.NewYggdrasilHatWithNoise(nil, 0, 0)
	player.Hand = []*gameengine.Card{{
		Name: "Overgrown Tomb", Types: []string{"land", "swamp", "forest", "etb_tapped"},
	}}
	if !tryPlayLand(gs, 0) || player.Life != 38 || len(player.Battlefield) != 1 || player.Battlefield[0].Tapped {
		t.Fatalf("shockland should enter untapped for one payment, got life %d", player.Life)
	}
}

func TestShocklandEntryAudit_RecognizesPrintedEntryPayment(t *testing.T) {
	land := &gameengine.Card{
		Name: "Entry payment probe", Types: []string{"land"},
		AST: &gameast.CardAST{Abilities: []gameast.Ability{
			&gameast.Static{Raw: "As this land enters, you may pay 3 life. If you don't, it enters tapped."},
		}},
	}
	if cost := gameengine.EntryLifePaymentCost(land); cost != 3 {
		t.Fatalf("printed payment = %d, want 3", cost)
	}
}

type entryPaymentProbeHat struct {
	*hat.YggdrasilHat
	asked int
}

func (h *entryPaymentProbeHat) ChooseEntryLifePayment(_ *gameengine.GameState, _ int, _ *gameengine.Permanent, cost int) bool {
	h.asked++
	return cost == 2
}

func TestShocklandEntryAudit_LegalLowLifeAndForcedTapped(t *testing.T) {
	for _, tc := range []struct {
		name      string
		life      int
		forced    bool
		locked    bool
		wantLife  int
		wantTaps  bool
		wantAsked int
	}{
		{"legal at three life", 3, false, false, 1, false, 1},
		{"insufficient life", 1, false, false, 1, true, 0},
		{"life total locked", 3, false, true, 3, true, 0},
		{"forced tapped", 3, true, false, 3, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := gameengine.NewGameStateSeeded(4, 265102, nil)
			gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
			player := gs.Seats[0]
			player.Life = tc.life
			if tc.locked {
				player.Flags["life_cant_change"] = 1
			}
			pilot := &entryPaymentProbeHat{YggdrasilHat: hat.NewYggdrasilHatWithNoise(nil, 0, 0)}
			player.Hat = pilot
			land := &gameengine.Card{Name: "Breeding Pool", Types: []string{"land", "forest", "island", "etb_tapped"}}
			player.Library = []*gameengine.Card{land}
			destination := "battlefield"
			if tc.forced {
				destination = "battlefield_tapped"
			}
			gameengine.MoveCard(gs, land, 0, "library", destination, "entry payment fixture")
			if len(player.Battlefield) != 1 || player.Battlefield[0].Tapped != tc.wantTaps ||
				player.Life != tc.wantLife || pilot.asked != tc.wantAsked {
				t.Fatalf("life=%d, battlefield=%v, choices=%d; want life=%d, tapped=%t, choices=%d",
					player.Life, player.Battlefield, pilot.asked, tc.wantLife, tc.wantTaps, tc.wantAsked)
			}
		})
	}
}
