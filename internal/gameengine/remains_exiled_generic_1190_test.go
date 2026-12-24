package gameengine

import "testing"

// #1190 — the generic "you may play that card for as long as it remains
// exiled" paths (residual text, may_play_exiled while_exiled) made a grant
// with no lifetime: it was reaped when the source left the battlefield, and
// it was never dropped when the card left exile, so re-exiling the card
// revived it (CR 400.7).

func remainsExiledCheck(t *testing.T, grant func(gs *GameState, src *Permanent) bool) {
	t.Helper()
	gs := newFixtureGame(t)
	card := &Card{Name: "Stolen Spell", Owner: 0, Types: []string{"sorcery"}}
	gs.Seats[0].Exile = append(gs.Seats[0].Exile, card)
	src := addBattlefield(gs, 0, "Heist Source", 2, 2, "creature")
	if !grant(gs, src) || GetZoneCastGrant(gs, card) == nil {
		t.Fatalf("setup: no grant on the exiled card")
	}
	if !DestroyPermanent(gs, src, nil) {
		t.Fatalf("setup: source not destroyed")
	}
	if GetZoneCastGrant(gs, card) == nil {
		t.Fatalf("permission ended when the source died; it lasts as long as the card remains exiled")
	}
	gs.Turn += 3
	ExpireZoneCastGrants(gs)
	if GetZoneCastGrant(gs, card) == nil {
		t.Fatalf("permission expired with the turn; it has no turn clock")
	}
	if err := checkZoneCastGrantExpiry(gs); err != nil {
		t.Fatalf("invariant flags a live while-exiled grant: %v", err)
	}
	MoveCard(gs, card, 0, "exile", "graveyard", "test")
	if GetZoneCastGrant(gs, card) != nil {
		t.Fatalf("permission kept after the card left exile")
	}
	MoveCard(gs, card, 0, "graveyard", "exile", "test")
	if GetZoneCastGrant(gs, card) != nil {
		t.Fatalf("old permission revived when the card was exiled again")
	}
}

func TestRemainsExiled_ResidualText_1190(t *testing.T) {
	remainsExiledCheck(t, func(gs *GameState, src *Permanent) bool {
		return resolveResidualByText(gs, src, "you may play that card for as long as it remains exiled")
	})
}

func TestRemainsExiled_MayPlayExiledWhileExiled_1190(t *testing.T) {
	remainsExiledCheck(t, func(gs *GameState, src *Permanent) bool {
		return resolveMayPlayExiled(gs, src, "while_exiled")
	})
}

// Control: the "this turn" wording keeps its turn clock.
func TestRemainsExiled_ThisTurnStillExpires_1190(t *testing.T) {
	gs := newFixtureGame(t)
	card := &Card{Name: "Impulse", Owner: 0, Types: []string{"sorcery"}}
	gs.Seats[0].Exile = append(gs.Seats[0].Exile, card)
	src := addBattlefield(gs, 0, "Impulse Source", 2, 2, "creature")
	resolveResidualByText(gs, src, "you may play that card this turn")
	if g := GetZoneCastGrant(gs, card); g == nil || g.Duration != "until_end_of_turn" {
		t.Fatalf("this-turn grant = %+v, want until_end_of_turn", g)
	}
}
