package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r7 g603: Howlpack Alpha ("Each other creature you control that's a
// Werewolf or a Wolf gets +1/+1") never pumped its Wolves; the
// each_other_typed_creature_anthem kind had no handler. Same shape:
// Skeleton Crew, Sporecrown Thallid, Kaheera.
func TestEachOtherTypedAnthem_WerewolvesAndWolves(t *testing.T) {
	gs := newTestGame(t, 2)
	alpha := addBattlefield(gs, 0, "Howlpack Alpha", 3, 3, "creature", "werewolf")
	alpha.Card.AST = &gameast.CardAST{Name: "Howlpack Alpha", Abilities: []gameast.Ability{
		&gameast.Static{
			Modification: &gameast.Modification{ModKind: "each_other_typed_creature_anthem", Args: []interface{}{"+1", "+1"}},
			Raw:          "each other creature you control that's a werewolf or a wolf gets +1/+1",
		},
	}}
	wolf := addBattlefield(gs, 0, "Wolf Token", 2, 2, "creature", "wolf")
	ww := addBattlefield(gs, 0, "Ulrich", 4, 4, "creature", "werewolf")
	human := addBattlefield(gs, 0, "Villager", 1, 1, "creature", "human")
	oppWolf := addBattlefield(gs, 1, "Opp Wolf", 2, 2, "creature", "wolf")
	registerASTStaticEffects(gs, alpha)
	gs.InvalidateCharacteristicsCache()
	for _, c := range []struct {
		p    *Permanent
		want int
	}{{wolf, 3}, {ww, 5}, {human, 1}, {oppWolf, 2}, {alpha, 3}} {
		if got := gs.PowerOf(c.p); got != c.want {
			t.Errorf("%s power %d, want %d", c.p.Card.Name, got, c.want)
		}
	}
}

// The anthem is on the back face: it must apply once Mayor of Avabruck
// transforms into Howlpack Alpha, and stop when it transforms back.
func TestEachOtherTypedAnthem_AppliesAfterTransform(t *testing.T) {
	gs := newTestGame(t, 2)
	mayor := addBattlefield(gs, 0, "Mayor of Avabruck", 1, 1, "creature", "human")
	front := &gameast.CardAST{Name: "Mayor of Avabruck"}
	back := &gameast.CardAST{Name: "Howlpack Alpha", Abilities: []gameast.Ability{
		&gameast.Static{
			Modification: &gameast.Modification{ModKind: "each_other_typed_creature_anthem", Args: []interface{}{"+1", "+1"}},
			Raw:          "each other creature you control that's a werewolf or a wolf gets +1/+1",
		},
	}}
	mayor.Card.AST = front
	InitDFCFaces(mayor, front, back, "Mayor of Avabruck", "Howlpack Alpha")
	RegisterContinuousEffectsForPermanent(gs, mayor)
	wolf := addBattlefield(gs, 0, "Wolf Token", 2, 2, "creature", "wolf")
	gs.InvalidateCharacteristicsCache()
	if got := gs.PowerOf(wolf); got != 2 {
		t.Fatalf("front face: Wolf power %d, want 2", got)
	}
	if !TransformPermanent(gs, mayor, "test") {
		t.Fatal("transform failed")
	}
	if got := gs.PowerOf(wolf); got != 3 {
		t.Fatalf("after transforming into Howlpack Alpha: Wolf power %d, want 3", got)
	}
	TransformPermanent(gs, mayor, "test")
	if got := gs.PowerOf(wolf); got != 2 {
		t.Fatalf("after transforming back: Wolf power %d, want 2", got)
	}
}

func TestEachOtherTypedAnthemTypes(t *testing.T) {
	got := eachOtherTypedAnthemTypes("each other creature you control that's a cat, elemental, nightmare, dinosaur, or beast gets +1/+1 and has vigilance")
	want := []string{"cat", "elemental", "nightmare", "dinosaur", "beast"}
	if len(got) != len(want) {
		t.Fatalf("types %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("types %v, want %v", got, want)
		}
	}
}
