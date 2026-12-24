package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// trigger_event_perm_1321_test.go — #1321 / tape review r3. In a trigger
// whose event object is not the source, "it" / "that creature" means the
// event object: Sword of Hours ("whenever equipped creature attacks, put a
// +1/+1 counter on it") put the counter on the Sword, and Fervent Charge
// ("whenever a creature you control attacks, it gets +2/+2") pumped the
// enchantment.

func epGame(t *testing.T) *GameState {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(31)), nil)
	gs.Active = 0
	return gs
}

func epPerm(gs *GameState, seat int, name string, types []string, abs ...gameast.Ability) *Permanent {
	c := &Card{Name: name, Owner: seat, Types: types, BasePower: 2, BaseToughness: 2}
	if len(abs) > 0 {
		c.AST = &gameast.CardAST{Name: name, Abilities: abs}
	}
	p := &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	return p
}

func epAttack(gs *GameState, atk *Permanent) {
	fireClassifiedAttackTriggers(gs, 0, []*Permanent{atk}, map[*Permanent]struct{}{atk: {}})
	for i := 0; i < 20 && len(gs.Stack) > 0; i++ {
		ResolveStackTop(gs)
	}
}

func TestSwordOfHours_CounterGoesOnEquippedCreature(t *testing.T) {
	gs := epGame(t)
	bear := epPerm(gs, 0, "Bear", []string{"creature"})
	sword := epPerm(gs, 0, "Sword of Hours", []string{"artifact", "equipment"}, &gameast.Triggered{
		Trigger: gameast.Trigger{Event: "attack"},
		Effect: &gameast.CounterMod{Op: "put", Count: gameast.NumberOrRef{IsInt: true, Int: 1}, CounterKind: "+1/+1",
			Target: gameast.Filter{Base: "it", Quantifier: "one"}},
		Raw: "whenever equipped creature attacks, put a +1/+1 counter on it",
	})
	sword.AttachedTo = bear
	epAttack(gs, bear)
	if sword.Counters["+1/+1"] != 0 {
		t.Fatalf("the +1/+1 counter went on the Sword")
	}
	if bear.Counters["+1/+1"] != 1 {
		t.Fatalf("equipped creature has %d +1/+1 counters, want 1", bear.Counters["+1/+1"])
	}
}

func TestFerventCharge_PumpsTheAttacker(t *testing.T) {
	gs := epGame(t)
	bear := epPerm(gs, 0, "Bear", []string{"creature"})
	epPerm(gs, 0, "Fervent Charge", []string{"enchantment"}, &gameast.Triggered{
		Trigger: gameast.Trigger{Event: "attack"},
		Effect: &gameast.Buff{Power: 2, Toughness: 2, Duration: "until_end_of_turn",
			Target: gameast.Filter{Base: "that_creature", Quantifier: "one"}},
		Raw: "whenever a creature you control attacks, it gets +2/+2 until end of turn",
	})
	epAttack(gs, bear)
	if got := gs.PowerOf(bear); got != 4 {
		t.Fatalf("attacker power = %d, want 4 (+2/+2 from Fervent Charge)", got)
	}
}
