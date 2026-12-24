package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// attacking_ally_have_kw_1292_test.go — #1292 (Berserkers' Onslaught).
// "Attacking creatures you control have double strike" parsed to an
// attacking_ally_have_kw static with no handler (and an empty layer the
// static gate rejected), so it granted nothing (tape g33 #711).

func TestAttackingAllyHaveKw_GrantsOnlyToYourAttackers(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(27)), nil)
	mk := func(seat int, name string, types []string) *Permanent {
		p := &Permanent{Card: &Card{Name: name, Owner: seat, Types: types, BasePower: 2, BaseToughness: 2},
			Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
		return p
	}
	ench := mk(0, "Berserkers' Onslaught", []string{"enchantment"})
	ench.Card.AST = &gameast.CardAST{Name: "Berserkers' Onslaught", Abilities: []gameast.Ability{
		&gameast.Static{Modification: &gameast.Modification{ModKind: "attacking_ally_have_kw", Args: []interface{}{"double strike"}},
			Raw: "attacking creatures you control have double strike"},
	}}
	RegisterContinuousEffectsForPermanent(gs, ench)

	attacker := mk(0, "Attacker", []string{"creature"})
	homebody := mk(0, "Homebody", []string{"creature"})
	foe := mk(1, "Foe", []string{"creature"})
	attacker.Flags["attacking"] = 1
	foe.Flags["attacking"] = 1
	gs.InvalidateCharacteristicsCache()

	if !keywordActive(gs, attacker, "double strike") {
		t.Fatal("your attacking creature should have double strike")
	}
	if keywordActive(gs, homebody, "double strike") {
		t.Fatal("a non-attacking creature got double strike")
	}
	if keywordActive(gs, foe, "double strike") {
		t.Fatal("an opponent's attacker got double strike")
	}
}
