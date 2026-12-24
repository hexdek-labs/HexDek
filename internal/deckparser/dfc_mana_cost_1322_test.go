package deckparser

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1322 (Xenagos) — the AST dataset's mana_cost is "" for a transforming
// double-faced card (the cost lives on the oracle faces), so the card had
// no ManaCostString and contributed nothing to devotion or to any
// colour-aware cost check: Xenagos counted 4 devotion on a board with ten
// red/green pips. The front face's cost is now the card's; the back face
// has none (fixtures from dfc_faces_1305_test.go).
func TestDFCManaCost_FrontFaceCostCountsTowardDevotion(t *testing.T) {
	c := dfcCard(t, "Duskwatch Recruiter // Krallenhorde Howler")
	if c.ManaCostString != "{1}{G}" {
		t.Fatalf("ManaCostString %q, want {1}{G}", c.ManaCostString)
	}
	gs, p := dfcEnter(c)
	if got := gameengine.CountDevotion(gs, 0, "G"); got != 1 {
		t.Errorf("front face devotion to green %d, want 1", got)
	}
	if !gameengine.TransformPermanent(gs, p, "test") {
		t.Fatal("transform failed")
	}
	if got := gameengine.CountDevotion(gs, 0, "G"); got != 0 {
		t.Errorf("back face devotion to green %d, want 0 (a back face has no mana cost)", got)
	}
	if !gameengine.TransformPermanent(gs, p, "test") {
		t.Fatal("transform back failed")
	}
	if got := gameengine.CountDevotion(gs, 0, "G"); got != 1 {
		t.Errorf("front face again: devotion to green %d, want 1", got)
	}
}
