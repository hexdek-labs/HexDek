package gameengine

import (
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Prod OwnerImmutability (2026-12-27, deploys #35-#37): permanents on
// seats 1-3 with Permanent.Owner=0 while Card.Owner was their seat —
// Citizen, Cat Warrior, Goblin, Thopter and Zombie tokens, Regal Behemoth,
// Zacama. The token constructor (and five other raw construction sites)
// built the Permanent without Owner, relying on FirePermanentETBTriggers to
// copy Card.Owner over; the ended-game early return added there for the
// prod hang (#1842) skipped that copy, so anything entering after the game
// ended (a trigger still resolving after the last opponent lost) kept
// Owner=0 and the end-of-game invariant pass flagged it. 4 seats.

func ownerTestGame() *GameState {
	gs := NewGameState(4, rand.New(rand.NewSource(31)), nil)
	gs.Turn, gs.Active = 9, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	return gs
}

// Tokens made for seats 1-3 after the game has ended keep their owner.
func TestOwnerImmutability_TokensMadeAfterTheGameEnded(t *testing.T) {
	gs := ownerTestGame()
	gs.Flags["ended"] = 1
	for seat := 1; seat < 4; seat++ {
		src := addBattlefield(gs, seat, "Token Maker", 1, 1, "creature")
		src.Owner, src.Card.Owner = seat, seat
		pt := [2]int{1, 1}
		ResolveEffect(gs, src, &gameast.CreateToken{Count: *gameast.NumInt(1), PT: &pt, Types: []string{"citizen"}})
	}
	made := 0
	for seat := 1; seat < 4; seat++ {
		for _, p := range gs.Seats[seat].Battlefield {
			if p.IsToken() {
				made++
				if p.Owner != seat || p.Card.Owner != seat {
					t.Errorf("seat %d token: Permanent.Owner=%d Card.Owner=%d, want %d", seat, p.Owner, p.Card.Owner, seat)
				}
			}
		}
	}
	if made != 3 {
		t.Fatalf("%d tokens made, want 3", made)
	}
	if err := checkOwnerImmutability(gs); err != nil {
		t.Error(err)
	}
}

// The chokepoint itself: a permanent built without Owner (the zero value)
// that enters after the game ended still gets its card's owner.
func TestOwnerImmutability_ETBChokepointAlignsOwnerAfterTheGameEnded(t *testing.T) {
	for _, ended := range []bool{false, true} {
		gs := ownerTestGame()
		if ended {
			gs.Flags["ended"] = 1
		}
		for seat := 1; seat < 4; seat++ {
			c := &Card{Name: "Regal Behemoth", Owner: seat, Types: []string{"creature"}, BasePower: 5, BaseToughness: 5}
			p := &Permanent{Card: c, Controller: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
			gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
			FirePermanentETBTriggers(gs, p)
			if p.Owner != seat {
				t.Errorf("ended=%v seat %d: Permanent.Owner=%d after entering, want %d", ended, seat, p.Owner, seat)
			}
		}
		if err := checkOwnerImmutability(gs); err != nil {
			t.Errorf("ended=%v: %v", ended, err)
		}
	}
}

// Guard: every Permanent literal the engine builds around a card names
// its Owner, so no construction site depends on the ETB chokepoint to
// repair a zero-value owner.
func TestOwnerImmutability_EveryEnginePermanentLiteralNamesItsOwner(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	lit := regexp.MustCompile(`&Permanent\{`)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		for _, m := range lit.FindAllStringIndex(s, -1) {
			i, depth := m[1], 1
			for depth > 0 && i < len(s) {
				switch s[i] {
				case '{':
					depth++
				case '}':
					depth--
				}
				i++
			}
			body := s[m[1] : i-1]
			if strings.Contains(body, "Card:") && !strings.Contains(body, "Owner") {
				t.Errorf("%s:%d: &Permanent{...} with a Card but no Owner", f, strings.Count(s[:m[0]], "\n")+1)
			}
		}
	}
}

// Sepulchral Primordial / Living Death style returns: a card from each
// opponent's graveyard put onto the battlefield under seat 0's control
// keeps its owner (control changes, ownership does not), before and
// after the game ends.
func TestOwnerImmutability_ReturnsFromOpponentsGraveyards(t *testing.T) {
	for _, ended := range []bool{false, true} {
		gs := ownerTestGame()
		if ended {
			gs.Flags["ended"] = 1
		}
		var cards []*Card
		for seat := 1; seat < 4; seat++ {
			c := &Card{Name: "Zacama, Primal Calamity", Owner: seat, Types: []string{"legendary", "creature"}, BasePower: 9, BaseToughness: 9}
			gs.Seats[seat].Graveyard = []*Card{c}
			cards = append(cards, c)
		}
		for i, c := range cards {
			if !ReanimateCardUnderControl(gs, c, i+1, 0, false, "Sepulchral Primordial") {
				t.Fatalf("ended=%v: return from seat %d failed", ended, i+1)
			}
		}
		for _, p := range gs.Seats[0].Battlefield {
			if p.Owner != p.Card.Owner || p.Owner == 0 {
				t.Errorf("ended=%v: %s Permanent.Owner=%d Card.Owner=%d", ended, p.Card.Name, p.Owner, p.Card.Owner)
			}
		}
		if err := checkOwnerImmutability(gs); err != nil {
			t.Errorf("ended=%v: %v", ended, err)
		}
	}
}
