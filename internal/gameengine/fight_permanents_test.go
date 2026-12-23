package gameengine

import "testing"

// #1136 — FightPermanents is the exported fight primitive per_card
// handlers use (CR 701.14a): simultaneous damage equal to effective power,
// deathtouch and lifelink honored.
func TestFightPermanents_SimultaneousDamageAndRiders(t *testing.T) {
	gs := newFixtureGame(t)
	a := addBattlefield(gs, 0, "Lifelinker", 2, 5, "creature")
	a.Card.Types = append(a.Card.Types, "creature")
	SetKeywordFlags(gs, a, "lifelink")
	b := addBattlefield(gs, 1, "Big", 4, 4, "creature")
	life := gs.Seats[0].Life
	FightPermanents(gs, a, b, a)
	if b.MarkedDamage != 2 || a.MarkedDamage != 4 {
		t.Errorf("marked damage a=%d b=%d, want a=4 b=2", a.MarkedDamage, b.MarkedDamage)
	}
	if gs.Seats[0].Life != life+2 {
		t.Errorf("lifelink fight gained %d, want 2", gs.Seats[0].Life-life)
	}
}
