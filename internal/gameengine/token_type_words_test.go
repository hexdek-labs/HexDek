package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// The parser drops "creature" from a token's types and leaves its colour
// words there when the colour field is empty. A 0/0 token that gets
// counters (Gimbal's Gremlin, Fractals) was minted as a NON-creature, and
// "create a 2/2 black Zombie creature token" made a colourless Zombie.
func TestCreateToken_TypeWordsGiveCreatureAndColours(t *testing.T) {
	cases := []struct {
		name         string
		pt           *[2]int
		types, color []string
		wantCreature bool
		wantColors   []string
	}{
		{"0/0 red gremlin", &[2]int{0, 0}, []string{"red", "gremlin", "artifact"}, nil, true, []string{"R"}},
		{"0/0 green and blue fractal", &[2]int{0, 0}, []string{"green", "and", "blue", "fractal"}, nil, true, []string{"G", "U"}},
		{"2/2 black zombie", &[2]int{2, 2}, []string{"black", "zombie"}, nil, true, []string{"B"}},
		{"colour field still wins", &[2]int{1, 1}, []string{"thopter"}, []string{"colorless"}, true, nil},
		{"vehicle token is not a creature", &[2]int{3, 2}, []string{"colorless", "vehicle", "artifact"}, nil, false, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gs := NewGameState(2, rand.New(rand.NewSource(1)), nil)
			src := &Permanent{Card: &Card{Name: "Maker", Owner: 0}, Controller: 0, Owner: 0,
				Counters: map[string]int{}, Flags: map[string]int{}}
			gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
			resolveCreateToken(gs, src, &gameast.CreateToken{Count: *gameast.NumInt(1), PT: tc.pt, Types: tc.types, Color: tc.color})
			var tok *Permanent
			for _, p := range gs.Seats[0].Battlefield {
				if p != src {
					tok = p
				}
			}
			if tok == nil {
				t.Fatal("no token created")
			}
			if tok.IsCreature() != tc.wantCreature {
				t.Fatalf("creature=%v, want %v (types %v)", tok.IsCreature(), tc.wantCreature, tok.Card.Types)
			}
			if len(tok.Card.Colors) != len(tc.wantColors) {
				t.Fatalf("colours %v, want %v", tok.Card.Colors, tc.wantColors)
			}
			for i := range tc.wantColors {
				if tok.Card.Colors[i] != tc.wantColors[i] {
					t.Fatalf("colours %v, want %v", tok.Card.Colors, tc.wantColors)
				}
			}
		})
	}
}
