package gameengine

import "testing"

// Academy Manufactor + Doubling Season: one Treasure becomes one of each
// (Manufactor), and each of those is doubled (Doubling Season) — two
// Clues, two Foods, two Treasures, whichever order the replacements are
// applied in. The Manufactor's tokens were minted straight past the token
// doubler chain, so only one of each came out.
func TestAcademyManufactor_TokensGoThroughDoublers(t *testing.T) {
	gs := newTestGame(t, 4)
	addBattlefield(gs, 0, "Academy Manufactor", 1, 3, "artifact", "creature", "assembly-worker")
	ds := addBattlefield(gs, 0, "Doubling Season", 0, 0, "enchantment")
	RegisterDoublingSeason(gs, ds)
	count := func(sub string) int {
		n := 0
		for _, p := range gs.Seats[0].Battlefield {
			if p.IsToken() && cardHasType(p.Card, sub) {
				n++
			}
		}
		return n
	}
	before := gs.Seats[0].Turn.TokensCreated
	CreateTreasureToken(gs, 0)
	if count("treasure") != 2 || count("clue") != 2 || count("food") != 2 {
		t.Fatalf("Manufactor + Doubling Season: treasure=%d clue=%d food=%d, want 2 each",
			count("treasure"), count("clue"), count("food"))
	}
	if got := gs.Seats[0].Turn.TokensCreated - before; got != 6 {
		t.Errorf("token tally rose by %d, want 6", got)
	}
}
