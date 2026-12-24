package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// named_land_tokens_1321_test.go — #1321 (tape g104 #150/#284). Mutable
// Explorer's "create a tapped Mutavault token" made a typeless
// "[token mutavault]" that was not a land, so Culling Ritual ("destroy
// each nonland permanent with mana value 2 or less") destroyed it.

func TestMutavaultToken_IsATappedLand(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(17)), nil)
	src := &Permanent{Card: &Card{Name: "Mutable Explorer", Owner: 0, Types: []string{"creature"}}, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	// Tapped as astload now loads it ("create a tapped Mutavault token").
	ResolveEffect(gs, src, &gameast.CreateToken{Count: gameast.NumberOrRef{IsInt: true, Int: 1}, Types: []string{"mutavault"}, Tapped: true})

	var tok *Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p != src {
			tok = p
		}
	}
	if tok == nil {
		t.Fatal("no token created")
	}
	if !tok.IsLand() {
		t.Fatalf("Mutavault token is not a land (types %v)", tok.Card.Types)
	}
	if tok.IsCreature() {
		t.Fatalf("Mutavault token should not be a creature until animated")
	}
	if tok.Card.DisplayName() != "Mutavault" {
		t.Fatalf("token name %q, want Mutavault", tok.Card.DisplayName())
	}
	if !tok.Tapped {
		t.Fatalf("the card creates a TAPPED Mutavault token")
	}
	if matchesPermanent(gameast.Filter{Base: "permanent", Extra: []string{"nonland"}}, tok) {
		t.Fatalf("a 'nonland permanent' filter matched the Mutavault token (Culling Ritual would destroy it)")
	}
	hasMana := false
	if tok.Card.AST != nil {
		for _, ab := range tok.Card.AST.Abilities {
			if a, ok := ab.(*gameast.Activated); ok {
				if _, ok := a.Effect.(*gameast.AddMana); ok && a.Cost.Tap {
					hasMana = true
				}
			}
		}
	}
	if !hasMana {
		t.Fatalf("Mutavault token has no {T}: Add {C} ability")
	}
}
