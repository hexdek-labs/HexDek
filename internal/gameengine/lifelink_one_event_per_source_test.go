package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// CR 119.9 treats "whenever you gain life" as "whenever a source causes
// you to gain life", and CR 702.15e makes multiple lifelink sources
// separate life-gain events. The flip side: ONE lifelink source dealing
// combat damage to several recipients at once (trample over a blocker,
// a double block) is ONE life-gain event for the total. The engine used
// to call GainLife once per damage recipient, so "whenever you gain
// life" payoffs (Ajani's Pridemate, Field-Tested Frying Pan, Archangel
// of Thune) triggered once per recipient.

func lifelinkPayoff(gs *GameState, seat int) *Permanent {
	ast := &gameast.CardAST{Name: "Pridemate Probe", Abilities: []gameast.Ability{
		&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "gain_life"},
			Effect:  &gameast.Draw{Count: gameast.NumberOrRef{IsInt: true, Int: 1}, Target: gameast.Filter{Base: "self"}},
			Raw:     "whenever you gain life, draw a card",
		},
	}}
	return addBattlefieldWithAST(gs, seat, "Pridemate Probe", 1, 1, ast, "creature")
}

func lifelinkAttacker(gs *GameState, seat, pow int, kws ...string) *Permanent {
	abs := []gameast.Ability{&gameast.Keyword{Name: "lifelink", Raw: "lifelink"}}
	for _, k := range kws {
		abs = append(abs, &gameast.Keyword{Name: k, Raw: k})
	}
	return addBattlefieldWithAST(gs, seat, "Lifelinker", pow, pow, &gameast.CardAST{Name: "Lifelinker", Abilities: abs}, "creature")
}

func lifelinkSetup(t *testing.T) *GameState {
	gs := newFixtureGame(t)
	for i := 0; i < 10; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Filler", Owner: 0})
	}
	gs.Active = 0
	return gs
}

func TestLifelink_TrampleOverBlockerIsOneLifeGainEvent(t *testing.T) {
	gs := lifelinkSetup(t)
	lifelinkPayoff(gs, 0)
	atk := lifelinkAttacker(gs, 0, 6, "trample")
	blk := addBattlefield(gs, 1, "Wall", 0, 2, "creature")
	SetAttackerDefender(atk, 1)
	life, hand := gs.Seats[0].Life, len(gs.Seats[0].Hand)
	DealCombatDamageStep(gs, []*Permanent{atk}, map[*Permanent][]*Permanent{atk: {blk}}, false)
	DrainStack(gs)
	if got := gs.Seats[0].Life - life; got != 6 {
		t.Errorf("lifelink should gain the full 6, gained %d", got)
	}
	if got := len(gs.Seats[0].Hand) - hand; got != 1 {
		t.Errorf("one lifelink source = one life-gain event; payoff triggered %d times", got)
	}
}

func TestLifelink_DoubleBlockIsOneLifeGainEvent(t *testing.T) {
	gs := lifelinkSetup(t)
	lifelinkPayoff(gs, 0)
	atk := lifelinkAttacker(gs, 0, 4)
	b1 := addBattlefield(gs, 1, "Bear A", 2, 2, "creature")
	b2 := addBattlefield(gs, 1, "Bear B", 2, 2, "creature")
	SetAttackerDefender(atk, 1)
	hand := len(gs.Seats[0].Hand)
	DealCombatDamageStep(gs, []*Permanent{atk}, map[*Permanent][]*Permanent{atk: {b1, b2}}, false)
	DrainStack(gs)
	if got := len(gs.Seats[0].Hand) - hand; got != 1 {
		t.Errorf("double-blocked lifelinker = one life-gain event; payoff triggered %d times", got)
	}
}

func TestLifelink_TwoSourcesAreTwoEvents(t *testing.T) {
	gs := lifelinkSetup(t)
	lifelinkPayoff(gs, 0)
	a1 := lifelinkAttacker(gs, 0, 2)
	a2 := lifelinkAttacker(gs, 0, 3)
	SetAttackerDefender(a1, 1)
	SetAttackerDefender(a2, 1)
	life, hand := gs.Seats[0].Life, len(gs.Seats[0].Hand)
	DealCombatDamageStep(gs, []*Permanent{a1, a2}, map[*Permanent][]*Permanent{a1: nil, a2: nil}, false)
	DrainStack(gs)
	if got := gs.Seats[0].Life - life; got != 5 {
		t.Errorf("want +5 life, got %d", got)
	}
	if got := len(gs.Seats[0].Hand) - hand; got != 2 {
		t.Errorf("two lifelink sources = two events (CR 702.15e); payoff triggered %d times", got)
	}
}
