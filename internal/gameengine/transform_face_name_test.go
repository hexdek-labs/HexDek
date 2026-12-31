package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// A transformed double-faced permanent has the name of its face that's up
// (CR 712.8). The layer system reported the full "Front // Back" name, so
// Growing Rites of Itlimoc still counted as itself after it flipped, and a
// flipped Gideon shared a name with a face-up Kytheon for the legend rule.
// The card's identity (Card.Name: commander designation, handler keys)
// stays the full oracle name.

func dfcCard(owner int, front, back string, frontTypes, backTypes []string) *Card {
	return &Card{
		Name: front + " // " + back, Owner: owner, Types: frontTypes, FaceLayout: "transform",
		Faces: []CardFace{
			{Name: front, Types: frontTypes, Power: 2, Toughness: 1, AST: &gameast.CardAST{Name: front}},
			{Name: back, Types: backTypes, Power: 0, Toughness: 0, AST: &gameast.CardAST{Name: back}},
		},
		AST: &gameast.CardAST{Name: front},
	}
}

func dfcOnBattlefield(gs *GameState, seat int, c *Card) *Permanent {
	p := &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	InitTransformFaces(p)
	return p
}

func TestTransformName_FaceUpNameAfterFlip(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(712)), nil)
	p := dfcOnBattlefield(gs, 0, dfcCard(0, "Growing Rites of Itlimoc", "Itlimoc, Cradle of the Sun",
		[]string{"legendary", "enchantment"}, []string{"legendary", "land"}))
	if got := GetEffectiveCharacteristics(gs, p).Name; got != "Growing Rites of Itlimoc" {
		t.Fatalf("front face up: name %q", got)
	}
	TransformPermanent(gs, p, "test")
	if got := GetEffectiveCharacteristics(gs, p).Name; got != "Itlimoc, Cradle of the Sun" {
		t.Fatalf("after transforming the name should be the back face's, got %q", got)
	}
	if p.Card.DisplayName() != "Growing Rites of Itlimoc // Itlimoc, Cradle of the Sun" {
		t.Fatalf("the card's identity name must stay the full oracle name, got %q", p.Card.DisplayName())
	}
}

// Sibling (not on the benchmark): Kytheon flipped to Gideon is a different
// name from a face-up Kytheon, so the legend rule keeps both.
func TestTransformName_LegendRuleSeesFaceNames(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(712)), nil)
	mk := func() *Card {
		return dfcCard(1, "Kytheon, Hero of Akros", "Gideon, Battle-Forged",
			[]string{"legendary", "creature"}, []string{"legendary", "planeswalker"})
	}
	a := dfcOnBattlefield(gs, 1, mk())
	TransformPermanent(gs, a, "test")
	b := dfcOnBattlefield(gs, 1, mk())
	StateBasedActions(gs)
	if !onBattlefield(gs, a) || !onBattlefield(gs, b) {
		t.Fatalf("Gideon and Kytheon have different names: the legend rule must keep both (a=%v b=%v)", onBattlefield(gs, a), onBattlefield(gs, b))
	}
}

// Commander identity is unchanged by the face: a transformed commander is
// still its owner's commander, and its combat damage from either face goes
// to one commander-damage total.
func TestTransformName_CommanderIdentityAcrossFaces(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(712)), nil)
	gs.CommanderFormat = true
	c := dfcCard(2, "Kytheon, Hero of Akros", "Gideon, Blackblade Avatar", []string{"legendary", "creature"}, []string{"legendary", "creature"})
	gs.Seats[2].CommanderNames = []string{c.Name}
	p := dfcOnBattlefield(gs, 2, c)
	if !IsCommanderCard(gs, 2, p.Card) {
		t.Fatalf("front face up: should be seat 2's commander")
	}
	applyCombatDamageToPlayer(gs, p, 3, 0)
	TransformPermanent(gs, p, "test")
	if !IsCommanderCard(gs, 2, p.Card) {
		t.Fatalf("transformed: should still be seat 2's commander")
	}
	applyCombatDamageToPlayer(gs, p, 4, 0)
	if got := CommanderDamageFrom(gs.Seats[0], 2, c.Name); got != 7 {
		t.Fatalf("commander damage from both faces should add up to 7 in one total, got %d (%v)", got, gs.Seats[0].CommanderDamage)
	}
}
