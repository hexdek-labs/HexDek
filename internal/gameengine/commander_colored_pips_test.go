package gameengine

import "testing"

// Tape g58 #70-#75: Eshki, Temur's Roar ({G}{U}{R}) was cast from the
// command zone off Mountain, Mountain, Kessig Wolf Run (R, R, C). Every
// coloured pip in a commander's cost needs mana of that colour, the same
// as a spell cast from hand.
func TestCastCommanderFromCommandZone_RequiresColoredPips(t *testing.T) {
	gs := newCommanderGame(t, 4, "Eshki, Temur's Roar", "B", "C", "D")
	seat := gs.Seats[0]
	seat.CommandZone[0].ManaCostString = "{G}{U}{R}"
	AddMana(gs, seat, "R", 2, "Mountain")
	AddMana(gs, seat, "C", 1, "Kessig Wolf Run")

	if err := CastCommanderFromCommandZone(gs, 0, "Eshki, Temur's Roar", 3); err == nil {
		t.Fatal("a {G}{U}{R} commander was cast with R, R, C")
	}
	if len(seat.CommandZone) != 1 || seat.Mana.Total() != 3 {
		t.Fatalf("failed cast changed state: command zone %d, pool %d", len(seat.CommandZone), seat.Mana.Total())
	}

	seat.Mana.Clear()
	seat.ManaPool = 0
	AddMana(gs, seat, "G", 1, "Forest")
	AddMana(gs, seat, "U", 1, "Island")
	AddMana(gs, seat, "R", 1, "Mountain")
	if err := CastCommanderFromCommandZone(gs, 0, "Eshki, Temur's Roar", 3); err != nil {
		t.Fatalf("G, U, R should cast a {G}{U}{R} commander: %v", err)
	}
}

// Re-recorded tape g58 #365 (after the gate above): Eshki paid
// breakdown C:2 U:1 from a pool holding G, U, R, C, C, leaving G and R
// floating. The pips must be paid with their colours; only the tax and
// generic part may use colourless.
func TestCastCommanderFromCommandZone_PaysPipsWithTheirColours(t *testing.T) {
	gs := newCommanderGame(t, 4, "Eshki, Temur's Roar", "B", "C", "D")
	seat := gs.Seats[0]
	seat.CommandZone[0].ManaCostString = "{G}{U}{R}"
	AddMana(gs, seat, "G", 1, "Forest")
	AddMana(gs, seat, "U", 1, "Island")
	AddMana(gs, seat, "R", 1, "Mountain")
	AddMana(gs, seat, "C", 2, "Wastes")

	if err := CastCommanderFromCommandZone(gs, 0, "Eshki, Temur's Roar", 3); err != nil {
		t.Fatalf("cast failed: %v", err)
	}
	p := seat.Mana
	if p.G != 0 || p.U != 0 || p.R != 0 || p.C != 2 || seat.ManaPool != 2 {
		t.Fatalf("after paying {G}{U}{R}: G=%d U=%d R=%d C=%d legacy=%d, want only C=2 left",
			p.G, p.U, p.R, p.C, seat.ManaPool)
	}
}
