package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestNuclearFalloutAudit_UsesPrintedAndAnnouncedX(t *testing.T) {
	gs := newGame(t, 4)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	card := &gameengine.Card{Name: nuclearFalloutName, CMC: 2, ManaCostString: "{X}{B}{B}", Types: []string{"sorcery"}}
	gs.Seats[0].Hand = []*gameengine.Card{card}
	for i := range gs.Seats {
		creature := addPerm(gs, i, "Creature", "creature")
		creature.Card.BaseToughness = 8
		creature.Card.BasePower = 8
	}
	gameengine.AddMana(gs, gs.Seats[0], "B", 2, "Swamps")
	gameengine.AddMana(gs, gs.Seats[0], "C", 2, "Lands")
	if err := gameengine.CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	for i, seat := range gs.Seats {
		if seat.Flags["rad_counters"] != 2 || len(seat.Battlefield) != 1 ||
			gs.ToughnessOf(seat.Battlefield[0]) != 4 {
			t.Fatalf("seat %d: expected two rad counters and a creature reduced to 4 toughness", i)
		}
	}
}
