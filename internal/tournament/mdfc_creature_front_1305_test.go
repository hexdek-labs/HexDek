package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1305 — a creature // land modal DFC cast as its creature resolved as its
// land: the battlefield-entry face cleanup turned any MDFC with a land back
// face over, whichever face was cast. CR 712.13: a resolving double-faced
// spell enters with the face up that was up on the stack. Only playing it
// as a land puts the land face up (CR 712.12). Uses the verbatim prod rows
// in mdfc_land_faces_1305_test.go.

func mdfcCreatureFrontPerm(gs *gameengine.GameState, c *gameengine.Card) *gameengine.Permanent {
	for _, q := range gs.Seats[0].Battlefield {
		if q.Card == c {
			return q
		}
	}
	return nil
}

func TestMDFCCreatureFront_CastCreatureEntersAsTheCreature(t *testing.T) {
	c := mdfcFaceCard(t, "Tangled Florahedron // Tangled Vale")
	gs := mdfcFaceGame(t, &gameengine.Card{Name: "Forest", Types: []string{"land", "forest"}})
	c.Owner = 0
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
	gameengine.AddMana(gs, gs.Seats[0], "G", 2, "test")
	if err := gameengine.CastSpell(gs, 0, c, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	p := mdfcCreatureFrontPerm(gs, c)
	if p == nil {
		t.Fatal("Tangled Florahedron did not enter")
	}
	if !p.IsCreature() || p.IsLand() {
		t.Fatalf("cast as its creature face it entered as %v (%q)", p.Card.Types, p.Card.DisplayName())
	}
	if n := len(p.Card.AST.Abilities); n != 1 {
		t.Fatalf("Tangled Florahedron has %d abilities, want 1 ({T}: Add {G})", n)
	}
}

func TestMDFCCreatureFront_PlayedAsLandEntersAsTheLand(t *testing.T) {
	c := mdfcFaceCard(t, "Tangled Florahedron // Tangled Vale")
	gs := mdfcFaceGame(t, c)
	p := playedPerm(t, gs, c)
	if !p.IsLand() || p.IsCreature() {
		t.Fatalf("played as a land it entered as %v (%q)", p.Card.Types, p.Card.DisplayName())
	}
	if !p.Tapped {
		t.Fatal("Tangled Vale enters tapped")
	}
}
