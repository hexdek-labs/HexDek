package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

type auditCounterResponseHat struct {
	GreedyHatStub
	card *Card
}

func (h *auditCounterResponseHat) ChooseResponse(_ *GameState, seat int, _ *StackItem) *StackItem {
	if h.card == nil {
		return nil
	}
	card := h.card
	h.card = nil
	return &StackItem{Card: card, Controller: seat}
}

func TestCounterResponseAudit_HatProposalKeepsCounterEffect(t *testing.T) {
	gs := NewGameStateSeeded(2, 154101, nil)
	counter := makeEmptyCostCounter("Counterspell", 2, 1)
	gs.Seats[1].Hand = []*Card{counter}
	gs.Seats[1].Battlefield = []*Permanent{untappedLand("Island", 1), untappedLand("Island", 1)}
	gs.Seats[1].Hat = &auditCounterResponseHat{card: counter}
	incoming := PushStackItem(gs, &StackItem{Card: &Card{Name: "Spell", Types: []string{"instant"}}})

	PriorityRound(gs)
	if len(gs.Stack) != 2 {
		t.Fatalf("stack depth = %d, want the response above its target", len(gs.Stack))
	}
	ResolveStackTop(gs)
	if !incoming.Countered {
		t.Fatal("the paid counterspell resolved without countering its target")
	}
}

func TestCounterResponseAudit_FierceGuardianshipCost(t *testing.T) {
	gs := NewGameStateSeeded(2, 154101, nil)
	counter := makeEmptyCostCounter("Fierce Guardianship", 3, 0)
	// The free alternative is read from the card's text, not its name.
	counter.AST.Abilities = append(counter.AST.Abilities, &gameast.Static{Raw: "If you control a commander, you may cast this spell without paying its mana cost"})
	commander := &Card{Name: "The Wise Mothman", Types: []string{"creature"}}
	if cost, free := ResponseCounterCost(gs, counter, 0); free || cost != 3 {
		t.Fatalf("without commander: %d/%t, want 3/false", cost, free)
	}
	gs.CommanderFormat = true
	gs.Seats[0].CommanderNames = []string{"The Wise Mothman"}
	gs.Seats[0].Battlefield = []*Permanent{{Card: commander, Controller: 0}}
	if cost, free := ResponseCounterCost(gs, counter, 0); !free || cost != 0 {
		t.Fatalf("with commander: %d/%t, want 0/true", cost, free)
	}
}
