package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// enchant_clause_1321_test.go — #1321. Sheltered by Ghosts ("Enchant
// creature you control"; its ETB exiles "target nonland permanent an
// opponent controls") ended up on an opponent's creature: the enchant
// clause was read from the space-joined text of every ability, so it
// matched the ETB's "an opponent controls", and the ETB attach picker
// ignored the controller restriction entirely.

func shelteredByGhosts(gs *GameState, seat int) *Permanent {
	c := &Card{Name: "Sheltered by Ghosts", Owner: seat, Types: []string{"enchantment", "aura"}, TypeLine: "Enchantment — Aura"}
	c.AST = &gameast.CardAST{Name: c.Name, Abilities: []gameast.Ability{
		&gameast.Keyword{Name: "enchant creature you control", Raw: "enchant creature you control"},
		&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "etb"},
			Effect:  &gameast.Exile{Target: gameast.Filter{Base: "permanent", Targeted: true, OpponentControls: true}},
			Raw:     "when this aura enters, exile target nonland permanent an opponent controls until this aura leaves the battlefield",
		},
	}}
	return &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
}

func ecCreature(gs *GameState, seat int, name string) *Permanent {
	p := &Permanent{Card: &Card{Name: name, Owner: seat, Types: []string{"creature"}, BaseToughness: 2}, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	return p
}

func TestEnchantClause_ReadsTheEnchantKeyword(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(3)), nil)
	aura := shelteredByGhosts(gs, 0)
	if got := parseEnchantControllerClause(aura.Card); got != "you_control" {
		t.Fatalf("enchant controller clause = %q, want you_control", got)
	}
}

func TestEnchantClause_AuraNotAttachedToOpponentsCreature(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(3)), nil)
	ecCreature(gs, 1, "Forbidding Spirit")
	aura := shelteredByGhosts(gs, 0)
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, aura)
	attachAuraOnETB(gs, aura)
	if aura.AttachedTo != nil {
		t.Fatalf("'enchant creature you control' aura attached to %s (seat %d)",
			aura.AttachedTo.Card.DisplayName(), aura.AttachedTo.Controller)
	}
	if auraTargetMatchesEnchantClause(gs, aura, gs.Seats[1].Battlefield[0]) {
		t.Fatalf("an opponent's creature satisfied 'enchant creature you control'")
	}
	mine := ecCreature(gs, 0, "Bear")
	attachAuraOnETB(gs, aura)
	if aura.AttachedTo != mine {
		t.Fatalf("aura should attach to its controller's creature")
	}
}
