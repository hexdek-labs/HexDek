package tournament

import (
	"fmt"
	"slices"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

func TestMothmanOpeningLineAudit_LibraryFarseekAndCycling(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	gs.CommanderFormat = true
	gs.Active, gs.Turn = 0, 5
	player := gs.Seats[0]
	player.Life = 40
	player.CommanderNames = []string{"The Wise Mothman"}
	player.Hat = hat.NewYggdrasilHatWithNoise(nil, 0, 0)

	grounds := &gameengine.Card{Name: "Scavenger Grounds", Types: []string{"land"}}
	tomb := &gameengine.Card{Name: "Overgrown Tomb", Types: []string{"land", "swamp", "forest"}, TypeLine: "Land — Swamp Forest"}
	catacomb := &gameengine.Card{
		Name: "Drowned Catacomb", Types: []string{"land"},
		AST: &gameast.CardAST{Abilities: []gameast.Ability{
			&gameast.Triggered{Raw: "{T}: Add {U} or {B}."},
		}},
	}
	sandbar := &gameengine.Card{
		Name: "Lonely Sandbar", Types: []string{"land"},
		AST: &gameast.CardAST{Abilities: []gameast.Ability{
			&gameast.Keyword{Name: "cycling", Args: []interface{}{"{U}"}},
		}},
	}
	library := &gameengine.Card{Name: "Sylvan Library", CMC: 2, ManaCostString: "{1}{G}", Types: []string{"enchantment"}}
	farseek := &gameengine.Card{Name: "Farseek", CMC: 2, ManaCostString: "{1}{G}", Types: []string{"sorcery"}}
	pool := &gameengine.Card{Name: "Breeding Pool", Types: []string{"land", "forest", "island"}, TypeLine: "Land — Forest Island"}
	grave := &gameengine.Card{Name: "Watery Grave", Types: []string{"land", "swamp", "island"}}
	player.Battlefield = []*gameengine.Permanent{{Card: grounds}}
	player.Hand = []*gameengine.Card{
		{Name: "Bojuka Bog", Types: []string{"land"}},
		{Name: "Riverchurn Monument", CMC: 2, ManaCostString: "{1}{U}", Types: []string{"artifact"}},
		{Name: "Zellix, Sanity Flayer", CMC: 3, ManaCostString: "{2}{U}", Types: []string{"creature"}},
		catacomb,
		{Name: "Black Market Connections", CMC: 3, ManaCostString: "{2}{B}", Types: []string{"enchantment"}},
		tomb, library,
	}
	player.Library = []*gameengine.Card{sandbar, farseek, grave}
	for i := range 12 {
		player.Library = append(player.Library, &gameengine.Card{
			Name: fmt.Sprintf("Forest %d", i), Types: []string{"land", "forest"},
		})
	}
	player.Library = append(player.Library, pool)
	for _, seat := range gs.Seats[1:] {
		seat.Life = 40
	}

	takeTurnImpl(gs, nil)
	if player.Life != 38 || !slices.Contains(player.Hand, sandbar) ||
		!openingAuditHasPermanent(player, tomb, true) ||
		!openingAuditHasPermanent(player, library, false) {
		t.Fatalf("turn two should shock in Tomb, cast Library, and keep Sandbar: life=%d", player.Life)
	}

	gs.Active, gs.Turn = 0, 9
	takeTurnImpl(gs, nil)
	if !openingAuditHasPermanent(player, pool, true) || !openingAuditHasPermanent(player, catacomb, false) ||
		!slices.Contains(player.Graveyard, farseek) || !slices.Contains(player.Hand, sandbar) {
		t.Fatal("turn three should fetch Breeding Pool tapped, leave Catacomb untapped, and hold Sandbar")
	}

	searched, paidWithTombGreen := false, false
	for _, event := range gs.EventLog {
		if event.Kind == "search_library" && event.Source == "Farseek" {
			searched = event.Details["found_card"] == "Breeding Pool" && event.Details["shuffled"] == true
		}
		if event.Kind == "opening_spell_payment" && event.Source == "Farseek" {
			names, _ := event.Details["sources"].([]string)
			colors, _ := event.Details["colors"].([]string)
			i, j := slices.Index(names, "Overgrown Tomb"), slices.Index(names, "Scavenger Grounds")
			paidWithTombGreen = i >= 0 && j >= 0 && colors[i] == "G" && colors[j] == "C" &&
				event.Details["reserved_blue_source"] == "Drowned Catacomb"
		}
	}
	if !searched || !paidWithTombGreen {
		t.Fatal("trace should show the Farseek shuffle, payment, and reserved blue source")
	}

	drawn := player.Library[0]
	gs.Active, gs.Phase, gs.Step = 3, "ending", "end"
	runEndStepCycling(gs)
	if !openingAuditHasPermanent(player, catacomb, true) || !slices.Contains(player.Graveyard, sandbar) ||
		!slices.Contains(player.Hand, drawn) {
		t.Fatal("end step should cycle Sandbar from Catacomb and draw from the shuffled library")
	}
}

func openingAuditHasPermanent(seat *gameengine.Seat, card *gameengine.Card, tapped bool) bool {
	for _, perm := range seat.Battlefield {
		if perm != nil && perm.Card == card && perm.Tapped == tapped {
			return true
		}
	}
	return false
}
