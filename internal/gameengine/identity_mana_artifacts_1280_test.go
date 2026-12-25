package gameengine

import "testing"

// #1280 — Arcane Signet / Commander's Sphere: "Add one mana of any color
// in your commander's color identity" added one mana of ANY colour, so a
// mono-black deck's Signet paid for white spells.
func TestIdentityMana_ArcaneSignetStaysInIdentity(t *testing.T) {
	for _, name := range []string{"Arcane Signet", "Commander's Sphere"} {
		gs := newFixtureGame(t)
		signet := addBattlefield(gs, 0, name, 0, 0, "artifact")
		stampCommanderIdentity([]*Card{signet.Card}, colorBitMaskB) // mono-black commander
		if n, ok := ApplyArtifactMana(gs, gs.Seats[0], signet); !ok || n != 1 {
			t.Fatalf("%s: tap gave %d (ok=%v), want 1", name, n, ok)
		}
		p := *EnsureTypedPool(gs.Seats[0])
		if p.B != 1 || p.Any != 0 {
			t.Errorf("%s: pool %+v, want exactly {B} (not any colour)", name, p)
		}
	}
}

// With a two-colour identity it picks the colour a card in hand needs.
func TestIdentityMana_ArcaneSignetPicksNeededIdentityColor(t *testing.T) {
	gs := newFixtureGame(t)
	signet := addBattlefield(gs, 0, "Arcane Signet", 0, 0, "artifact")
	stampCommanderIdentity([]*Card{signet.Card}, colorBitMaskB|colorBitMaskG)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, &Card{Name: "Giant Growth", Owner: 0, Types: []string{"instant"}, ManaCostString: "{G}"})
	ApplyArtifactMana(gs, gs.Seats[0], signet)
	if p := *EnsureTypedPool(gs.Seats[0]); p.G != 1 {
		t.Errorf("pool %+v, want {G}", p)
	}
}

// A colourless commander's identity has no colour to choose: no mana.
func TestIdentityMana_ColorlessIdentityMakesNothing(t *testing.T) {
	gs := newFixtureGame(t)
	signet := addBattlefield(gs, 0, "Arcane Signet", 0, 0, "artifact")
	stampCommanderIdentity([]*Card{signet.Card}, 0)
	if _, ok := ApplyArtifactMana(gs, gs.Seats[0], signet); ok {
		t.Errorf("Arcane Signet made mana for a colourless commander")
	}
	if signet.Tapped {
		t.Errorf("Arcane Signet tapped for nothing")
	}
}
