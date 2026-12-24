package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// handler_vs_card_1322_test.go — #1322 "per-card handlers that differ from
// the card". Both cards parse correctly; the hand-written handler
// overrode the right AST with the wrong effect.
//
//   - Lord of the Nazgûl: "Whenever you cast an instant or sorcery spell,
//     create a 3/3 black Wraith creature token with menace." The handler
//     amassed Wraiths 1 (a 0/0 Army with a counter) instead.
//   - Generous Plunderer: "At the beginning of your upkeep, you may create
//     a Treasure token." The handler minted a Treasure on ENTERING.

func lordOfTheNazgulPerm(gs *gameengine.GameState) *gameengine.Permanent {
	p := addPerm(gs, 0, "Lord of the Nazgûl", "creature", "legendary")
	p.Card.AST = &gameast.CardAST{Name: "Lord of the Nazgûl", Abilities: []gameast.Ability{
		&gameast.Keyword{Name: "flying", Raw: "flying"},
		&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "cast_filtered"},
			Effect: &gameast.Sequence{Items: []gameast.Effect{
				&gameast.CreateToken{
					Count:    gameast.NumberOrRef{IsInt: true, Int: 1},
					PT:       &[2]int{3, 3},
					Types:    []string{"wraith"},
					Color:    []string{"B"},
					Keywords: []string{"menace"},
				},
			}},
			Raw: "whenever you cast an instant or sorcery spell, create a 3/3 black wraith creature token with menace",
		},
	}}
	return p
}

func TestLordOfTheNazgul_CreatesA33WraithNotAnArmy(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active = 0
	lordOfTheNazgulPerm(gs)
	bolt := addCard(gs, 0, "Lightning Bolt", "instant")
	gameengine.FireCastTriggers(gs, 0, bolt)
	gameengine.DrainStack(gs)

	var wraiths, armies int
	for _, p := range gs.Seats[0].Battlefield {
		if p == nil || p.Card == nil || !p.IsToken() {
			continue
		}
		for _, ty := range p.Card.Types {
			if ty == "army" {
				armies++
			}
		}
		if cardHasType(p.Card, "wraith") && gs.PowerOf(p) == 3 && gs.ToughnessOf(p) == 3 {
			wraiths++
		}
	}
	if armies != 0 {
		t.Fatalf("Lord of the Nazgûl amassed an Army (%d); the card creates a 3/3 Wraith", armies)
	}
	if wraiths != 1 {
		t.Fatalf("want exactly one 3/3 Wraith token, got %d (battlefield=%d)", wraiths, len(gs.Seats[0].Battlefield))
	}
}

func generousPlundererPerm(gs *gameengine.GameState) *gameengine.Permanent {
	p := addPerm(gs, 0, "Generous Plunderer", "creature")
	p.Card.AST = &gameast.CardAST{Name: "Generous Plunderer", Abilities: []gameast.Ability{
		&gameast.Keyword{Name: "menace", Raw: "menace"},
		&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "phase", Phase: "upkeep"},
			Effect: &gameast.Optional_{Body: &gameast.CreateToken{
				Count: gameast.NumberOrRef{IsInt: true, Int: 1},
				Types: []string{"treasure", "artifact", "token"},
			}},
			Raw: "at the beginning of your upkeep, you may create a treasure token",
		},
	}}
	return p
}

func hvcTreasures(gs *gameengine.GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && cardHasType(p.Card, "treasure") {
			n++
		}
	}
	return n
}

func TestGenerousPlunderer_NoTreasureOnEntering(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active = 0
	p := generousPlundererPerm(gs)
	gameengine.InvokeETBHook(gs, p)
	gameengine.DrainStack(gs)
	if n := hvcTreasures(gs, 0); n != 0 {
		t.Fatalf("Generous Plunderer made %d Treasure(s) on entering; the card makes them in your upkeep", n)
	}
}
