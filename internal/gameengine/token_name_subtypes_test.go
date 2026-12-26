package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Lane 17: AST-made tokens were named by joining every type word ("token
// artifact creature construct Token"). A token's name is its subtypes
// plus "Token".
func TestTokenName_SubtypesPlusToken(t *testing.T) {
	gs := newTestGame(t, 4)
	src := addBattlefield(gs, 1, "Urza's Saga", 0, 0, "enchantment", "land")
	pt := [2]int{0, 0}
	ResolveEffect(gs, src, &gameast.CreateToken{
		Count: *gameast.NumInt(1), PT: &pt, Types: []string{"artifact", "creature", "construct"}, Color: []string{"colorless"},
	})
	pt2 := [2]int{1, 1}
	ResolveEffect(gs, src, &gameast.CreateToken{
		Count: *gameast.NumInt(1), PT: &pt2, Types: []string{"white", "human", "soldier"},
	})
	var names []string
	for _, p := range gs.Seats[1].Battlefield {
		if p.IsToken() {
			names = append(names, p.Card.Name)
		}
	}
	want := map[string]bool{"Construct Token": true, "Human Soldier Token": true}
	if len(names) != 2 {
		t.Fatalf("tokens %v", names)
	}
	for _, n := range names {
		if !want[n] {
			t.Fatalf("token named %q, want one of Construct Token / Human Soldier Token (all: %v)", n, names)
		}
	}
}
