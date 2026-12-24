package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func increasingConfusionCard() *gameengine.Card {
	return &gameengine.Card{
		Name: "Increasing Confusion", CMC: 1, ManaCostString: "{X}{U}", Types: []string{"sorcery"},
		AST: &gameast.CardAST{Abilities: []gameast.Ability{
			&gameast.Keyword{Name: "flashback", Args: []interface{}{"{X}{U}"}},
		}},
	}
}

func TestIncreasingConfusion_CastPaths(t *testing.T) {
	for _, tc := range []struct {
		name string
		want int
	}{
		{"hand", 2},
		{"flashback", 4},
		{"zone cast", 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := newGame(t, 2)
			gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
			card := increasingConfusionCard()
			addLibrary(gs, 0, "Forest")
			addLibrary(gs, 1, "A", "B", "C", "D", "E", "F")
			gameengine.AddMana(gs, gs.Seats[0], "U", 1, "Island")
			gameengine.AddMana(gs, gs.Seats[0], "C", 2, "Test lands")
			targets := []gameengine.Target{{Kind: gameengine.TargetKindSeat, Seat: 1}}

			var err error
			if tc.name == "hand" {
				gs.Seats[0].Hand = []*gameengine.Card{card}
				err = gameengine.CastSpell(gs, 0, card, targets)
			} else {
				gs.Seats[0].Graveyard = []*gameengine.Card{card}
				if tc.name == "flashback" {
					_, err = gameengine.CastFlashback(gs, 0, card, -1)
				} else {
					permission := gameengine.NewFlashbackPermission(gameengine.FlashbackCost(card))
					_, err = gameengine.CastFromZone(gs, 0, card, gameengine.ZoneGraveyard, permission, targets)
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			gameengine.DrainStack(gs)
			if got := gs.Seats[1].Turn.Milled; got != tc.want || len(gs.Seats[0].Library) != 1 {
				t.Fatalf("opponent milled %d and caster has %d library cards, want %d and 1", got, len(gs.Seats[0].Library), tc.want)
			}
			if got := gs.Seats[0].ManaPool; got != 0 {
				t.Fatalf("mana pool = %d, want 0 after paying for X=2", got)
			}
			if tc.name != "hand" && (len(gs.Seats[0].Exile) != 1 || gs.Seats[0].Exile[0] != card) {
				t.Fatal("flashback must exile Increasing Confusion after resolution")
			}
		})
	}
}

func TestIncreasingConfusion_FlashbackRequiresBlue(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	card := increasingConfusionCard()
	gs.Seats[0].Graveyard = []*gameengine.Card{card}
	gameengine.AddMana(gs, gs.Seats[0], "C", 3, "Test lands")

	if _, err := gameengine.CastFlashback(gs, 0, card, -1); err == nil {
		t.Fatal("flashback must require blue")
	}
	if gs.Seats[0].ManaPool != 3 || len(gs.Seats[0].Graveyard) != 1 || len(gs.Stack) != 0 {
		t.Fatal("a rejected flashback must leave mana, graveyard and stack intact")
	}
}
