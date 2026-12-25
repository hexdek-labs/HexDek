package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// CR 510.2 / 510.3a: all combat damage in a step is dealt simultaneously,
// and abilities that triggered on it go on the stack only afterwards. A
// "whenever this creature deals combat damage to a player" trigger must
// not resolve between two attackers' damage.
func TestCombatDamageTrigger_ResolvesAfterAllCombatDamage(t *testing.T) {
	gs := NewGameState(2, nil, nil)
	seat := gs.Seats[0]
	seat.Library = append(seat.Library, &Card{Name: "Island", Owner: 0, Types: []string{"land"}})

	trig := &gameast.Triggered{
		Trigger: gameast.Trigger{Event: "deals_combat_damage"},
		Effect:  &gameast.Draw{Count: gameast.NumberOrRef{IsInt: true, Int: 1}, Target: gameast.Filter{Base: "you"}},
		Raw:     "Whenever this creature deals combat damage to a player, draw a card.",
	}
	first := &Permanent{
		Card: &Card{Name: "Trigger Bear", Owner: 0, Types: []string{"creature"},
			BasePower: 2, BaseToughness: 2,
			AST: &gameast.CardAST{Name: "Trigger Bear", Abilities: []gameast.Ability{trig}}},
		Controller: 0, Owner: 0, Flags: map[string]int{},
	}
	second := &Permanent{
		Card:       &Card{Name: "Plain Ox", Owner: 0, Types: []string{"creature"}, BasePower: 3, BaseToughness: 3},
		Controller: 0, Owner: 0, Flags: map[string]int{},
	}
	for _, p := range []*Permanent{first, second} {
		setPermFlag(p, flagAttacking, true)
		setAttackerDefender(p, 1)
		seat.Battlefield = append(seat.Battlefield, p)
	}

	DealCombatDamageStep(gs, []*Permanent{first, second}, map[*Permanent][]*Permanent{}, false)

	if len(seat.Hand) != 1 {
		t.Fatalf("trigger should have drawn one card; hand=%d", len(seat.Hand))
	}
	oxDamage, drawAt := -1, -1
	for i, ev := range gs.EventLog {
		if ev.Kind == "damage" && ev.Source == "Plain Ox" && oxDamage < 0 {
			oxDamage = i
		}
		if ev.Kind == "draw" && drawAt < 0 {
			drawAt = i
		}
	}
	if oxDamage < 0 || drawAt < 0 {
		t.Fatalf("missing events: ox damage at %d, draw at %d", oxDamage, drawAt)
	}
	if drawAt < oxDamage {
		t.Fatalf("combat-damage trigger resolved (event %d) before the second attacker dealt its damage (event %d); CR 510.2", drawAt, oxDamage)
	}
}
