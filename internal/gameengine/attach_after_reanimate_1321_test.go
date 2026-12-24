package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// attach_after_reanimate_1321_test.go — #1321. Pre-War Formalwear: "When
// this Equipment enters, return target creature card … from your
// graveyard to the battlefield and attach this Equipment to it." The bare
// attach step defaulted to an OPPONENT's creature (tape g102 #1378), both
// when the return found nothing and instead of the returned creature.

func formalwearGame(t *testing.T, withGraveCreature bool) (*GameState, *Permanent, *Permanent, *Card) {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(13)), nil)
	gs.Active = 0
	eq := &Permanent{Card: &Card{Name: "Pre-War Formalwear", Owner: 0, Types: []string{"artifact", "equipment"}}, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, eq)
	foe := &Permanent{Card: &Card{Name: "Opponent's Bear", Owner: 1, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2}, Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, foe)
	var dead *Card
	if withGraveCreature {
		dead = &Card{Name: "Dead Bear", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2, CMC: 2}
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, dead)
	}
	seq := &gameast.Sequence{Items: []gameast.Effect{
		&gameast.Reanimate{Query: gameast.Filter{Base: "creature", Targeted: true}, FromZone: "your_graveyard", Destination: "battlefield"},
		&gameast.ModificationEffect{ModKind: "attach_to_target"},
	}}
	PushTriggeredAbility(gs, eq, seq)
	for i := 0; i < 10 && len(gs.Stack) > 0; i++ {
		ResolveStackTop(gs)
	}
	return gs, eq, foe, dead
}

func TestAttachAfterReanimate_NothingReturnedNothingAttached(t *testing.T) {
	_, eq, _, _ := formalwearGame(t, false)
	if eq.AttachedTo != nil {
		t.Fatalf("Equipment attached to %s (seat %d) although nothing was returned",
			eq.AttachedTo.Card.DisplayName(), eq.AttachedTo.Controller)
	}
}

func TestAttachAfterReanimate_AttachesToReturnedCreature(t *testing.T) {
	_, eq, _, dead := formalwearGame(t, true)
	if eq.AttachedTo == nil || eq.AttachedTo.Card != dead {
		got := "<nil>"
		if eq.AttachedTo != nil {
			got = eq.AttachedTo.Card.DisplayName()
		}
		t.Fatalf("Equipment attached to %s, want the returned creature", got)
	}
}
