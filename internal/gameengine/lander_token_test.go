package gameengine

import "testing"

// Tape r11 g1003 #318: "create a Lander token" (Glacier Godmaw, Seedship
// Agrarian, Galactic Wayfarer + ~15 Edge of Eternities cards) minted a bare
// "lander Token" with no ability. A Lander is a predefined artifact token:
// "{2}, {T}, Sacrifice this token: Search your library for a basic land
// card, put it onto the battlefield tapped, then shuffle."
func TestLanderToken_IsPredefinedAndFetchesABasic(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	gm := addBattlefield(gs, 0, "Glacier Godmaw", 6, 6, "creature")
	gm.Card.AST = buffEOTAST(t, "Glacier Godmaw")
	FirePermanentETBTriggers(gs, gm)
	DrainStack(gs)
	var lander *Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			lander = p
		}
	}
	if lander == nil {
		t.Fatal("no token created")
	}
	if lander.Card.Name != "Lander Token" || !cardHasType(lander.Card, "artifact") {
		t.Fatalf("token is %q %v, want an artifact named Lander Token", lander.Card.Name, lander.Card.Types)
	}
	gs.Seats[0].Library = []*Card{
		{Name: "Opt", Owner: 0, Types: []string{"instant"}},
		{Name: "Forest", Owner: 0, Types: []string{"basic", "land", "forest"}},
	}
	AddMana(gs, gs.Seats[0], "C", 2, "test")
	if err := ActivateAbility(gs, 0, lander, 0, nil); err != nil {
		t.Fatalf("Lander activation failed: %v", err)
	}
	if permanentOnBattlefield(gs, lander) {
		t.Fatal("Lander was not sacrificed")
	}
	var forest *Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.Name == "Forest" {
			forest = p
		}
	}
	if forest == nil || !forest.Tapped {
		t.Fatalf("basic land not fetched tapped: %v", forest)
	}
}
