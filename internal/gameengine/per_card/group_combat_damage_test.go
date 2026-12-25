package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

func groupCDAttacker(gs *gameengine.GameState, seat, defender int, name string, power int) *gameengine.Permanent {
	p := addPerm(gs, seat, name, "creature")
	p.Card.BasePower, p.Card.BaseToughness = power, 4
	p.Flags["attacking"] = 1
	gameengine.SetAttackerDefender(p, defender)
	return p
}

func countStackPushes(gs *gameengine.GameState, source string) int {
	n := 0
	for _, ev := range gs.EventLog {
		if ev.Kind == "stack_push" && ev.Source == source {
			n++
		}
	}
	return n
}

// #1399: Rev, Tithe Extractor put one trigger on the stack per creature
// that dealt combat damage; the extras resolved doing nothing. Through the
// real combat damage step, two creatures hitting one player is one trigger.
func TestRevTitheExtractor_RealCombat_OneTriggerPerPlayer(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	addCombatSource(gs, 0, "Rev, Tithe Extractor")
	gs.Seats[1].Library = []*gameengine.Card{{Name: "Opp Top", Owner: 1}, {Name: "Opp Second", Owner: 1}}
	a := groupCDAttacker(gs, 0, 1, "Attacker A", 2)
	b := groupCDAttacker(gs, 0, 1, "Attacker B", 2)

	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{a, b}, map[*gameengine.Permanent][]*gameengine.Permanent{}, false)

	if got := countStackPushes(gs, "Rev, Tithe Extractor"); got != 1 {
		t.Errorf("Rev went on the stack %d times for one damaged player, want 1", got)
	}
	if got := countTreasuresOnBattlefield(gs, 0); got != 1 {
		t.Errorf("%d Treasures, want 1", got)
	}
}

// Grim Hireling makes two Treasures once per damaged player (its handler
// made one per creature that connected), and again in a second combat.
func TestGrimHireling_RealCombat_TwoTreasuresEachCombat(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	addCombatSource(gs, 0, "Grim Hireling")
	a := groupCDAttacker(gs, 0, 1, "Attacker A", 2)
	b := groupCDAttacker(gs, 0, 1, "Attacker B", 2)
	c := groupCDAttacker(gs, 0, 1, "Attacker C", 2)
	attackers := []*gameengine.Permanent{a, b, c}
	none := map[*gameengine.Permanent][]*gameengine.Permanent{}

	gameengine.DealCombatDamageStep(gs, attackers, none, false)
	if got := countTreasuresOnBattlefield(gs, 0); got != 2 {
		t.Fatalf("first combat: %d Treasures, want 2", got)
	}
	gameengine.DealCombatDamageStep(gs, attackers, none, false)
	if got := countTreasuresOnBattlefield(gs, 0); got != 4 {
		t.Fatalf("second combat: %d Treasures in total, want 4", got)
	}
}

// #1399: Witch-king of Angmar never triggered. When creatures deal combat
// damage to his controller, each opponent sacrifices one of the creatures
// that did, and the Ring tempts him.
func TestWitchKingOfAngmar_OpponentSacrificesAttackerAndRingTempts(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 1
	wk := addCombatSource(gs, 0, "Witch-king of Angmar")
	wk.Tapped = true
	bystander := addCombatSource(gs, 1, "Bystander")
	atk := groupCDAttacker(gs, 1, 0, "Grizzly Bears", 2)

	gameengine.DealCombatDamageStep(gs, []*gameengine.Permanent{atk}, map[*gameengine.Permanent][]*gameengine.Permanent{}, false)

	for _, p := range gs.Seats[1].Battlefield {
		if p == atk {
			t.Fatal("the creature that dealt combat damage was not sacrificed")
		}
	}
	found := false
	for _, p := range gs.Seats[1].Battlefield {
		if p == bystander {
			found = true
		}
	}
	if !found {
		t.Fatal("a creature that dealt no combat damage was sacrificed")
	}
	if lvl := gs.Seats[0].Flags["ring_level"]; lvl < 1 {
		t.Fatalf("the Ring did not tempt Witch-king's controller (ring_level %d)", lvl)
	}
}
