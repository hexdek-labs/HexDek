package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

func TestTatoFarmerAudit_OnlyCurrentTurnMilledLand(t *testing.T) {
	gs := NewGameStateSeeded(2, 154101, nil)
	card := &Card{Name: "Tato Farmer", Types: []string{"creature"}, BasePower: 1, BaseToughness: 4,
		AST: &gameast.CardAST{Abilities: []gameast.Ability{
			&gameast.Keyword{Name: "landfall"},
			&gameast.Activated{Cost: gameast.Cost{Tap: true}},
		}},
	}
	farmer := &Permanent{Card: card, Controller: 0, Flags: map[string]int{}, Counters: map[string]int{}}
	gs.Seats[0].Battlefield = []*Permanent{farmer}
	land := &Card{Name: "Island", Owner: 1, Types: []string{"land"}}
	old := &Card{Name: "Forest", Owner: 1, Types: []string{"land"}}
	gs.Seats[1].Graveyard = []*Card{old}
	gs.Seats[1].Library = []*Card{land}
	bad := []Target{{Kind: TargetKindCard, Card: old, Seat: 1, Zone: "graveyard"}}
	if err := ActivateAbility(gs, 0, farmer, 1, bad); err == nil || farmer.Tapped {
		t.Fatal("illegal target must be refused before paying the tap cost")
	}

	MillBatch(gs, []int{1}, 1, nil)
	if err := ActivateAbility(gs, 0, farmer, 1, nil); err != nil {
		t.Fatal(err)
	}
	for _, perm := range gs.Seats[0].Battlefield {
		if perm.Card == land && perm.Tapped && perm.Owner == 1 && perm.Controller == 0 {
			return
		}
	}
	t.Fatal("milled land did not enter tapped under the Farmer controller with ownership intact")
}
