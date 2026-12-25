package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1322 — Norin the Wary was never exiled: its text is an unparsed
// long-tail custom static with no handler.
func TestNorinTheWary_ExiledOnSpellAndReturnsAtEndStep(t *testing.T) {
	gs := newGame(t, 2)
	norin := addPerm(gs, 0, "Norin the Wary", "legendary", "creature", "human", "warrior")
	norin.Card.BasePower, norin.Card.BaseToughness = 2, 1
	norin.Card.Owner = 0
	gameengine.FireCardTrigger(gs, "spell_cast", map[string]interface{}{"caster_seat": 1})
	gameengine.DrainStack(gs)
	if gameengine.IsEffectivelyOnBattlefield(gs, norin) {
		t.Fatalf("Norin is still on the battlefield after a spell was cast")
	}
	inExile := false
	for _, c := range gs.Seats[0].Exile {
		if c == norin.Card {
			inExile = true
		}
	}
	if !inExile {
		t.Fatalf("Norin is not in exile")
	}
	gs.Phase, gs.Step = "ending", "end"
	gameengine.FireDelayedTriggers(gs, "ending", "end")
	back := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == norin.Card {
			back = true
		}
	}
	if !back {
		t.Errorf("Norin did not return at the next end step")
	}
}

// A creature attacking exiles Norin too.
func TestNorinTheWary_ExiledWhenACreatureAttacks(t *testing.T) {
	gs := newGame(t, 2)
	norin := addPerm(gs, 0, "Norin the Wary", "legendary", "creature", "human", "warrior")
	norin.Card.BasePower, norin.Card.BaseToughness = 2, 1
	attacker := addPerm(gs, 1, "Grizzly Bears", "creature")
	gameengine.FireCardTrigger(gs, "creature_attacks", map[string]interface{}{"attacker_perm": attacker, "attacker_seat": 1})
	gameengine.DrainStack(gs)
	if gameengine.IsEffectivelyOnBattlefield(gs, norin) {
		t.Errorf("Norin is still on the battlefield after a creature attacked")
	}
}
