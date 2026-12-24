package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// combat_damage_player_scope_1322_test.go — #1322 (Ohran Frostfang).
// "Whenever ~ deals combat damage to a player" must not trigger when the
// creature deals combat damage to a creature (it was blocked), and
// "whenever a creature you control deals combat damage to a player" must
// trigger for the controller's OTHER creatures, not only for the card
// itself.

func cdPlayerTriggerPerm(gs *GameState, seat int, name, raw string) *Permanent {
	c := &Card{Name: name, Owner: seat, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2}
	c.AST = &gameast.CardAST{Name: name, Abilities: []gameast.Ability{
		&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "combat_damage_player"},
			Effect:  &gameast.GainLife{Amount: gameast.NumberOrRef{IsInt: true, Int: 1}, Target: gameast.Filter{Base: "controller"}},
			Raw:     raw,
		},
	}}
	p := &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	return p
}

func TestCombatDamagePlayerTrigger_NotOnCreatureDamage(t *testing.T) {
	gs := cdGame(t)
	src := cdPlayerTriggerPerm(gs, 0, "Probe Ninja", "whenever this creature deals combat damage to a player, you gain 1 life")
	blocker := &Permanent{Card: &Card{Name: "Wall", Owner: 1, Types: []string{"creature"}, BaseToughness: 5}, Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, blocker)
	life := gs.Seats[0].Life
	fireCombatDamageTriggers(gs, src, 2, "creature", 1, blocker)
	cdDrain(gs)
	if gs.Seats[0].Life != life {
		t.Fatalf("'deals combat damage to a player' fired on combat damage to a creature (lifeΔ=%d)", gs.Seats[0].Life-life)
	}
	fireCombatDamageTriggers(gs, src, 2, "player", 1, nil)
	cdDrain(gs)
	if gs.Seats[0].Life-life != 1 {
		t.Fatalf("player damage should still trigger once (lifeΔ=%d)", gs.Seats[0].Life-life)
	}
}

func TestCombatDamagePlayerTrigger_AllyObserver(t *testing.T) {
	gs := cdGame(t)
	cdPlayerTriggerPerm(gs, 0, "Probe Frostfang", "whenever a creature you control deals combat damage to a player, you gain 1 life")
	ally := &Permanent{Card: &Card{Name: "Bear", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2}, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, ally)
	foe := &Permanent{Card: &Card{Name: "Foe Bear", Owner: 1, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2}, Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, foe)
	life := gs.Seats[0].Life

	fireCombatDamageTriggers(gs, ally, 2, "player", 1, nil)
	cdDrain(gs)
	if gs.Seats[0].Life-life != 1 {
		t.Fatalf("ally creature hitting a player should trigger the observer once (lifeΔ=%d)", gs.Seats[0].Life-life)
	}
	life = gs.Seats[0].Life
	fireCombatDamageTriggers(gs, ally, 2, "creature", 1, foe)
	fireCombatDamageTriggers(gs, foe, 2, "player", 0, nil)
	cdDrain(gs)
	if gs.Seats[0].Life != life {
		t.Fatalf("observer fired on creature damage or on an opponent's creature (lifeΔ=%d)", gs.Seats[0].Life-life)
	}
}

func TestCombatDamageCreatureTrigger_NotOnPlayerDamage(t *testing.T) {
	gs := cdGame(t)
	src := cdPlayerTriggerPerm(gs, 0, "Probe Basilisk", "whenever this creature deals combat damage to a creature, you gain 1 life")
	src.Card.AST.Abilities[0].(*gameast.Triggered).Trigger.Event = "combat_damage_creature"
	life := gs.Seats[0].Life
	fireCombatDamageTriggers(gs, src, 2, "player", 1, nil)
	cdDrain(gs)
	if gs.Seats[0].Life != life {
		t.Fatalf("'deals combat damage to a creature' fired on player damage (lifeΔ=%d)", gs.Seats[0].Life-life)
	}
}

func TestCombatDamagePlayerTrigger_EquippedCreature(t *testing.T) {
	gs := cdGame(t)
	sword := cdPlayerTriggerPerm(gs, 0, "Probe Sword", "whenever equipped creature deals combat damage to a player, you gain 1 life")
	sword.Card.Types = []string{"artifact", "equipment"}
	bear := &Permanent{Card: &Card{Name: "Bear", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2}, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, bear)
	sword.AttachedTo = bear
	life := gs.Seats[0].Life
	fireCombatDamageTriggers(gs, bear, 2, "player", 1, nil)
	cdDrain(gs)
	if gs.Seats[0].Life-life != 1 {
		t.Fatalf("equipped creature hitting a player should trigger the Equipment once (lifeΔ=%d)", gs.Seats[0].Life-life)
	}
}
