package tournament

import (
	"slices"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

func TestMothmanLibraryRadiation_ProtectsBruvacBeforeRampantGrowth(t *testing.T) {
	gs, pilot := mothmanLibraryRadiationFixture()
	player := gs.Seats[0]
	bruvac := &gameengine.Card{Name: "Bruvac the Grandiloquent", CMC: 3, ManaCostString: "{2}{U}", Types: []string{"creature"}}
	growth := &gameengine.Card{Name: "Rampant Growth", CMC: 2, ManaCostString: "{1}{G}", Types: []string{"sorcery"}}
	thief := &gameengine.Card{Name: "Soaring Thought-Thief", Types: []string{"creature"}}
	basic := &gameengine.Card{Name: "Forest", Types: []string{"land", "basic", "forest"}, TypeLine: "Basic Land — Forest"}
	player.Library = []*gameengine.Card{bruvac, growth, thief, basic}

	if !pilot.ReserveOpeningMana(gs, 0) {
		t.Fatal("Library must preserve turn-five mana until its draws and ramp choice")
	}
	gameengine.DrawForTurn(gs, 0)
	gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
	drainStack(gs)
	if !slices.Equal(player.Hand, []*gameengine.Card{bruvac, growth}) || player.Life != 34 {
		t.Fatalf("Library should keep Bruvac and Growth for 4 life, hand=%v life=%d", player.Hand, player.Life)
	}
	if !slices.Equal(player.Library, []*gameengine.Card{thief, basic}) {
		t.Fatal("Thought-Thief must be the next card radiation mills")
	}

	gs.Phase, gs.Step = "main", "precombat_main"
	gameengine.FireRadCounterTriggers(gs)
	drainStack(gs)
	if !slices.Contains(player.Graveyard, thief) || player.Life != 33 || player.Flags["rad_counters"] != 0 {
		t.Fatalf("radiation must mill Thought-Thief and remove the rad, life=%d rad=%d", player.Life, player.Flags["rad_counters"])
	}
	if !tryCastOpeningSpell(gs, player) {
		t.Fatal("the pilot should cast Rampant Growth using the retained lands")
	}
	drainStack(gs)
	if !openingAuditHasPermanent(player, basic, true) || !slices.Contains(player.Hand, bruvac) {
		t.Fatal("Rampant Growth must find the tapped basic with Bruvac protected in hand")
	}
}

func TestMothmanLibraryRadiation_SavesLifeWithoutShuffle(t *testing.T) {
	gs, pilot := mothmanLibraryRadiationFixture()
	player := gs.Seats[0]
	bruvac := &gameengine.Card{Name: "Bruvac the Grandiloquent", CMC: 3, ManaCostString: "{2}{U}"}
	thief := &gameengine.Card{Name: "Soaring Thought-Thief"}
	eligible := []*gameengine.Card{bruvac, thief}
	player.Hand = slices.Clone(eligible)
	choices := pilot.ChooseSylvanLibraryCards(gs, 0, eligible)
	if len(choices) != 2 || choices[0].Card != thief || choices[0].PayLife ||
		choices[1].Card != bruvac || choices[1].PayLife {
		t.Fatalf("one rad should mill Thought-Thief and leave Bruvac below it for no life: %+v", choices)
	}
}

func mothmanLibraryRadiationFixture() (*gameengine.GameState, *hat.YggdrasilHat) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	gs.CommanderFormat = true
	gs.Active, gs.Turn = 0, 18
	gs.Phase, gs.Step = "beginning", "draw"
	player := gs.Seats[0]
	player.Life = 38
	player.Flags["rad_counters"] = 1
	player.CommanderNames = []string{"The Wise Mothman"}
	pilot := hat.NewYggdrasilHatWithNoise(nil, 0, 0)
	player.Hat = pilot
	player.Battlefield = []*gameengine.Permanent{
		{Card: &gameengine.Card{Name: "Sylvan Library", Types: []string{"enchantment"}}},
		{Card: &gameengine.Card{Name: "Overgrown Tomb", Types: []string{"land", "forest", "swamp"}}},
		{Card: &gameengine.Card{Name: "Scavenger Grounds", Types: []string{"land"}}},
	}
	return gs, pilot
}
