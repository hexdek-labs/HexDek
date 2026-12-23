package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestWiseMothmanETB_ParsedTriggerAwardsRadOnce(t *testing.T) {
	gs := newGame(t, 4)
	card := addCard(gs, 0, "The Wise Mothman", "creature", "legendary")
	card.BasePower, card.BaseToughness = 3, 3
	card.AST = &gameast.CardAST{
		Name: card.Name,
		Abilities: []gameast.Ability{
			&gameast.Triggered{
				Trigger: gameast.Trigger{Event: "etb", Actor: &gameast.Filter{Base: "self"}},
				Effect: &gameast.ModificationEffect{
					ModKind: "parsed_effect_residual",
					Args:    []interface{}{"each player gets a rad counter"},
				},
			},
		},
	}

	gameengine.PushStackItem(gs, &gameengine.StackItem{Card: card, Controller: 0})
	gameengine.ResolveStackTop(gs)

	if got := mothmanTriggerCount(gs); got != 1 {
		t.Errorf("Mothman entry queued %d triggers, want 1", got)
	}
	for i, seat := range gs.Seats {
		if got := seat.Flags["rad_counters"]; got != 1 {
			t.Errorf("seat %d has %d rad counters, want 1", i, got)
		}
	}
}
