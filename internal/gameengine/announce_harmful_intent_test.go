package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Ogre Arsonist: "When this creature enters, destroy target land." With
// no Hat, the announce-time pick used neutral intent, where an own tapped
// land and an opponent's land both score 0 and candidate order chose the
// controller's own land.
func harmfulETBLandBoard(t *testing.T, eff gameast.Effect, raw string) (*GameState, *Permanent, *Permanent, *Permanent) {
	t.Helper()
	gs := newTestGame(t, 2)
	own := addBattlefield(gs, 0, "Own Wastes", 0, 0, "land")
	own.Tapped = true
	opp := addBattlefield(gs, 1, "Opp Wastes", 0, 0, "land")
	src := addBattlefieldWithAST(gs, 0, "Arsonist", 3, 3, &gameast.CardAST{
		Name: "Arsonist",
		Abilities: []gameast.Ability{&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "etb"},
			Effect:  eff,
			Raw:     raw,
		}},
	}, "creature")
	return gs, src, own, opp
}

func annHarmOnBF(gs *GameState, p *Permanent) bool {
	for _, s := range gs.Seats {
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}

func TestAnnounceHarmful_DestroyTargetLandHitsOpponent(t *testing.T) {
	landF := gameast.Filter{Base: "land", Quantifier: "one", Targeted: true}
	gs, src, own, opp := harmfulETBLandBoard(t, &gameast.Destroy{Target: landF}, "when this creature enters, destroy target land")
	FirePermanentETBTriggers(gs, src)
	if !annHarmOnBF(gs, own) {
		t.Fatal("destroy target land destroyed its controller's own land")
	}
	if annHarmOnBF(gs, opp) {
		t.Fatal("opponent's land should have been destroyed")
	}
}

func TestAnnounceHarmful_ExileTargetLandHitsOpponent(t *testing.T) {
	landF := gameast.Filter{Base: "land", Quantifier: "one", Targeted: true}
	gs, src, own, opp := harmfulETBLandBoard(t, &gameast.Exile{Target: landF}, "when this creature enters, exile target land")
	FirePermanentETBTriggers(gs, src)
	if !annHarmOnBF(gs, own) {
		t.Fatal("exile target land exiled its controller's own land")
	}
	if annHarmOnBF(gs, opp) {
		t.Fatal("opponent's land should have been exiled")
	}
}

// Non-harmful effects keep neutral intent.
func TestAnnounceHarmful_IntentTable(t *testing.T) {
	for _, c := range []struct {
		eff  gameast.Effect
		want bool
	}{
		{&gameast.Destroy{}, true},
		{&gameast.Exile{}, true},
		{&gameast.Damage{}, true},
		{&gameast.Bounce{}, true},
		{&gameast.Buff{}, false},
		{&gameast.GrantAbility{}, false},
		{&gameast.UntapEffect{}, false},
		{nil, false},
	} {
		if got := announceIntentHarmful(c.eff); got != c.want {
			t.Errorf("%T: harmful=%v, want %v", c.eff, got, c.want)
		}
	}
}
