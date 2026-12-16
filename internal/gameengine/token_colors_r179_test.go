package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// token_colors_r179_test.go — regressions for issue #1097.
//
// resolveCreateToken read gameast.CreateToken.Color only to decide whether
// to append the "creature" type, never writing Card.Colors, and never read
// .Keywords at all. 805 of 2192 structured CreateToken nodes across 787
// cards carry a printed colour; 536 carry keywords.
//
// These assert the OBSERVABLE consequences, not the struct fields: a
// colour-restricted filter must match, and the keyword must be visible to
// the layer-aware reader gs.HasKeywordOf. There are two keyword-authority
// APIs in this repo and they are not equivalent, so asserting the flag was
// written would not prove the grant is readable where it matters.

func tokenColorGame(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(1179)), nil)
	src := &Permanent{
		Card:       &Card{Name: "Token Maker", Owner: 0, Types: []string{"enchantment"}},
		Controller: 0, Owner: 0, Flags: map[string]int{},
		Timestamp: gs.NextTimestamp(),
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	return gs, src
}

func newestToken(gs *GameState, seat int) *Permanent {
	bf := gs.Seats[seat].Battlefield
	for i := len(bf) - 1; i >= 0; i-- {
		for _, ty := range bf[i].Card.Types {
			if ty == "token" {
				return bf[i]
			}
		}
	}
	return nil
}

func TestR179_StructuredTokenCarriesColor(t *testing.T) {
	gs, src := tokenColorGame(t)
	ResolveEffect(gs, src, &gameast.CreateToken{
		Count: *gameast.NumInt(1),
		Types: []string{"creature", "soldier"},
		PT:    &[2]int{1, 1},
		Color: []string{"W"},
	})
	tok := newestToken(gs, 0)
	if tok == nil {
		t.Fatal("no token minted")
	}
	if len(tok.Card.Colors) != 1 || tok.Card.Colors[0] != "W" {
		t.Fatalf("token colours = %v, want [W]", tok.Card.Colors)
	}
	// The consequence that matters: a colour-restricted filter matches it.
	if !matchesPermanent(gameast.Filter{Base: "creature", ColorFilter: []string{"W"}}, tok) {
		t.Error("a white token does not match a white-creature filter")
	}
}

// "colorless" is the ABSENCE of colour, not a sixth colour. 127 of the 805
// coloured nodes say exactly that, so passing it through as a colour string
// would be a wrong answer in the opposite direction.
func TestR179_ColorlessTokenHasNoColors(t *testing.T) {
	gs, src := tokenColorGame(t)
	ResolveEffect(gs, src, &gameast.CreateToken{
		Count: *gameast.NumInt(1),
		Types: []string{"creature", "eldrazi", "spawn"},
		PT:    &[2]int{0, 1},
		Color: []string{"colorless"},
	})
	tok := newestToken(gs, 0)
	if tok == nil {
		t.Fatal("no token minted")
	}
	if len(tok.Card.Colors) != 0 {
		t.Errorf("colorless token got colours %v, want none", tok.Card.Colors)
	}
}

func TestR179_MulticolorTokenCarriesBothColors(t *testing.T) {
	gs, src := tokenColorGame(t)
	ResolveEffect(gs, src, &gameast.CreateToken{
		Count: *gameast.NumInt(1),
		Types: []string{"creature", "spirit"},
		PT:    &[2]int{2, 2},
		Color: []string{"W", "B"},
	})
	tok := newestToken(gs, 0)
	if tok == nil {
		t.Fatal("no token minted")
	}
	if len(tok.Card.Colors) != 2 {
		t.Fatalf("colours = %v, want two", tok.Card.Colors)
	}
	got := map[string]bool{tok.Card.Colors[0]: true, tok.Card.Colors[1]: true}
	if !got["W"] || !got["B"] {
		t.Errorf("colours = %v, want W and B", tok.Card.Colors)
	}
}

// The keyword must be readable through the LAYER-AWARE reader, which is the
// one combat and targeting consult. Asserting Flags["flying"] was set would
// pass even if nothing could see it.
func TestR179_StructuredTokenCarriesKeywords(t *testing.T) {
	gs, src := tokenColorGame(t)
	ResolveEffect(gs, src, &gameast.CreateToken{
		Count: *gameast.NumInt(1),
		Types: []string{"creature", "bird"},
		PT:    &[2]int{1, 1},
		Color:    []string{"W"},
		Keywords: []string{"flying", "vigilance"},
	})
	tok := newestToken(gs, 0)
	if tok == nil {
		t.Fatal("no token minted")
	}
	for _, kw := range []string{"flying", "vigilance"} {
		if !gs.HasKeywordOf(tok, kw) {
			t.Errorf("token lacks %q through the layer-aware reader", kw)
		}
	}
}

// Every token in a multi-token mint gets the characteristics, not just the
// first — the fields are read once outside the loop and must apply to each.
func TestR179_AllTokensInAMintCarryCharacteristics(t *testing.T) {
	gs, src := tokenColorGame(t)
	ResolveEffect(gs, src, &gameast.CreateToken{
		Count: *gameast.NumInt(3),
		Types: []string{"creature", "thopter"},
		PT:    &[2]int{1, 1},
		Color:    []string{"U"},
		Keywords: []string{"flying"},
	})
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		isTok := false
		for _, ty := range p.Card.Types {
			if ty == "token" {
				isTok = true
			}
		}
		if !isTok {
			continue
		}
		n++
		if len(p.Card.Colors) != 1 || p.Card.Colors[0] != "U" {
			t.Errorf("token %d colours = %v, want [U]", n, p.Card.Colors)
		}
		if !gs.HasKeywordOf(p, "flying") {
			t.Errorf("token %d lacks flying", n)
		}
	}
	if n != 3 {
		t.Fatalf("minted %d tokens, want 3", n)
	}
}

// An unrecognised colour string is dropped rather than stored: a value
// nothing can read is the same defect as no colour, and inventing one is
// worse.
func TestR179_UnknownColorStringIsDropped(t *testing.T) {
	if got := normalizeTokenColors([]string{"octarine", "W", "W"}); len(got) != 1 || got[0] != "W" {
		t.Errorf("normalizeTokenColors = %v, want [W] (unknown dropped, duplicate collapsed)", got)
	}
}
