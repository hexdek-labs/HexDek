package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// tutor_put_destination_1322_test.go — #1322 (Goblin Engineer). "Search
// your library for an artifact card, put it into your graveyard, then
// shuffle" parses to Tutor{hand} + put_effect "put it into your graveyard".
// Resolved literally the artifact went to hand and the put_effect milled an
// unrelated card (a Plains).

func tutorPutGame(t *testing.T) (*GameState, *Permanent, *Card, *Card) {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(5)), nil)
	plains := &Card{Name: "Plains", Owner: 0, Types: []string{"land", "basic"}}
	ring := &Card{Name: "Sol Ring", Owner: 0, Types: []string{"artifact"}, CMC: 1}
	gs.Seats[0].Library = []*Card{plains, ring}
	src := &Permanent{Card: &Card{Name: "Goblin Engineer", Owner: 0, Types: []string{"creature"}}, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	return gs, src, plains, ring
}

func tpInZone(cs []*Card, c *Card) bool {
	for _, x := range cs {
		if x == c {
			return true
		}
	}
	return false
}

func TestTutorPutIntoGraveyard_GoblinEngineer(t *testing.T) {
	gs, src, plains, ring := tutorPutGame(t)
	tut := &gameast.Tutor{Query: gameast.Filter{Base: "artifact"}, Destination: "hand", Count: gameast.NumberOrRef{IsInt: true, Int: 1}, ShuffleAfter: true}
	seq := &gameast.Sequence{Items: []gameast.Effect{
		&gameast.Optional_{Body: tut},
		&gameast.ModificationEffect{ModKind: "put_effect", Args: []interface{}{"put it into your graveyard"}},
	}}
	ResolveEffect(gs, src, seq)

	if !tpInZone(gs.Seats[0].Graveyard, ring) {
		t.Fatalf("the tutored artifact should be in the graveyard; graveyard=%v hand=%v", tpNames(gs.Seats[0].Graveyard), tpNames(gs.Seats[0].Hand))
	}
	if tpInZone(gs.Seats[0].Hand, ring) {
		t.Fatalf("the tutored artifact went to hand")
	}
	if tpInZone(gs.Seats[0].Graveyard, plains) || !tpInZone(gs.Seats[0].Library, plains) {
		t.Fatalf("an unrelated card was milled (Plains should stay in the library)")
	}
	if tut.Destination != "hand" {
		t.Fatalf("the shared AST was mutated (Destination=%q)", tut.Destination)
	}
}

func TestTutorPutOntoBattlefieldTapped(t *testing.T) {
	gs, src, _, ring := tutorPutGame(t)
	seq := &gameast.Sequence{Items: []gameast.Effect{
		&gameast.Tutor{Query: gameast.Filter{Base: "artifact"}, Destination: "hand", Count: gameast.NumberOrRef{IsInt: true, Int: 1}},
		&gameast.ModificationEffect{ModKind: "put_effect", Args: []interface{}{"put them onto the battlefield tapped"}},
	}}
	ResolveEffect(gs, src, seq)
	var got *Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == ring {
			got = p
		}
	}
	if got == nil || !got.Tapped {
		t.Fatalf("tutored card should be on the battlefield tapped; got %+v hand=%v", got, tpNames(gs.Seats[0].Hand))
	}
}

func tpNames(cs []*Card) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.DisplayName())
	}
	return out
}
