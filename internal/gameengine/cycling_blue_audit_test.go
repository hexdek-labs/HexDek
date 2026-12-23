package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

func TestLonelySandbarAudit_RequiresBlueAndUsesDrawPipeline(t *testing.T) {
	gs := NewGameStateSeeded(4, 265102, nil)
	seat := gs.Seats[0]
	sandbar := &Card{Name: "Lonely Sandbar", Types: []string{"land"},
		AST: &gameast.CardAST{Abilities: []gameast.Ability{
			&gameast.Keyword{Name: "cycling", Args: []interface{}{"{U}"}},
		}}}
	seat.Hand = []*Card{sandbar}
	for range 4 {
		seat.Library = append(seat.Library, &Card{Name: "Island", Types: []string{"land"}})
	}
	AddMana(gs, seat, "C", 1, "Scavenger Grounds")
	if err := ActivateCycling(gs, 0, sandbar); err == nil || seat.Hand[0] != sandbar || seat.ManaPool != 1 {
		t.Fatalf("colorless mana should not cycle Sandbar: %v", err)
	}
	AddMana(gs, seat, "U", 1, "Drowned Catacomb")
	if err := ActivateCycling(gs, 0, sandbar); err != nil || len(seat.Hand) != 1 ||
		seat.Hand[0] == sandbar || seat.Turn.CardsDrawn != 1 || seat.Mana.C != 1 {
		t.Fatalf("cycling should spend only the blue mana and draw a card: %v", err)
	}
}

func TestCyclingPayment_BarrenMoorAndMixedCost(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  string
		wantGenericSpent bool
	}{
		{"Barren Moor", "Cycling {B}", false},
		{"Mixed-cost fixture", "Cycling {1}{B}", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := NewGameStateSeeded(4, 265102, nil)
			seat := gs.Seats[0]
			card := &Card{Name: tc.name, AST: &gameast.CardAST{Abilities: []gameast.Ability{
				&gameast.Keyword{Name: "cycling", Raw: tc.raw, Args: []interface{}{float64(1)}},
			}}}
			seat.Hand = []*Card{card}
			seat.Library = []*Card{{Name: "Island"}}
			AddMana(gs, seat, "C", 1, "fixture")
			AddMana(gs, seat, "U", 1, "fixture")
			if err := ActivateCycling(gs, 0, card); err == nil || len(seat.Hand) != 1 ||
				seat.Hand[0] != card || seat.ManaPool != 2 {
				t.Fatalf("wrong-colored payment changed the hand or pool: %v", err)
			}
			AddMana(gs, seat, "B", 1, "fixture")
			if err := ActivateCycling(gs, 0, card); err != nil {
				t.Fatalf("printed cycling payment failed: %v", err)
			}
			wantPool := 2
			if tc.wantGenericSpent {
				wantPool--
			}
			if len(seat.Hand) != 1 || seat.Hand[0].DisplayName() != "Island" ||
				seat.Mana.B != 0 || seat.ManaPool != wantPool {
				t.Fatalf("want one drawn card and %d remaining mana, hand=%v pool=%d", wantPool, seat.Hand, seat.ManaPool)
			}
		})
	}
}
