package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Seat-tracker plan slice 1 reader migrations (docs/seat-tracker-plan-r185.md,
// #1184 #1185 #1186). 4-seat boards, real engine paths.

func newTracker4P(t *testing.T) *gameengine.GameState {
	t.Helper()
	gs := newGame(t, 4)
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
		for j := 0; j < 30; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &gameengine.Card{Name: "Filler", Owner: i})
		}
	}
	return gs
}

func startTurn(gs *gameengine.GameState, turn, active int) {
	gs.Turn = turn
	gs.Active = active
	gs.Phase, gs.Step = "beginning", "untap"
	gameengine.UntapAll(gs, active)
	gs.Phase, gs.Step = "precombat_main", ""
}

func cheapSorcery(owner int) *gameengine.Card {
	return &gameengine.Card{
		Name: "Ponder Lite", Owner: owner, Types: []string{"sorcery"}, CMC: 1,
		AST: &gameast.CardAST{Name: "Ponder Lite", Abilities: []gameast.Ability{
			&gameast.Static{Modification: &gameast.Modification{
				ModKind: "typed_spell_effect",
				Args:    []interface{}{&gameast.Draw{Count: *gameast.NumInt(1)}},
			}, Raw: "draw a card"},
		}},
	}
}

func castAndResolve(t *testing.T, gs *gameengine.GameState, seat int) {
	t.Helper()
	c := cheapSorcery(seat)
	gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, c)
	gs.Seats[seat].ManaPool += 1
	if err := gameengine.CastSpell(gs, seat, c, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	gameengine.DrainStack(gs)
}

func countNamed(gs *gameengine.GameState, seat int, sub string) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && strings.Contains(p.Card.DisplayName(), sub) {
			n++
		}
	}
	return n
}

func killCreature(t *testing.T, gs *gameengine.GameState, seat int) {
	t.Helper()
	p := stampCreaturePT(addPerm(gs, seat, "Grizzly Bears", "creature"), 2, 2)
	if !gameengine.DestroyPermanent(gs, p, nil) {
		t.Fatalf("setup: creature on seat %d did not die", seat)
	}
}

// The Council of Four: "Whenever a player casts their second spell during
// their turn, you create a 2/2 white Knight creature token." The cast event
// now carries the caster's spells-this-turn count (#1185 second defect).
func TestCouncilOfFour_KnightOnSecondSpellOfTheirTurn(t *testing.T) {
	gs := newTracker4P(t)
	stampCreaturePT(addPerm(gs, 3, "The Council of Four", "legendary", "creature"), 3, 3)
	startTurn(gs, 1, 0)

	castAndResolve(t, gs, 0)
	if got := countNamed(gs, 3, "Knight"); got != 0 {
		t.Fatalf("Knight after the FIRST spell: %d", got)
	}
	castAndResolve(t, gs, 0)
	if got := countNamed(gs, 3, "Knight"); got != 1 {
		t.Fatalf("Knights after seat 0's second spell on its turn = %d, want 1", got)
	}
	castAndResolve(t, gs, 0)
	// Seat 1 casts two on seat 0's turn: not "during their turn".
	castAndResolve(t, gs, 1)
	castAndResolve(t, gs, 1)
	if got := countNamed(gs, 3, "Knight"); got != 1 {
		t.Fatalf("Knights after a third spell and two off-turn spells = %d, want 1", got)
	}

	// Next game turn, seat 1's own: its count starts from zero, so its
	// second spell this turn makes a Knight.
	startTurn(gs, 2, 1)
	castAndResolve(t, gs, 1)
	castAndResolve(t, gs, 1)
	if got := countNamed(gs, 3, "Knight"); got != 2 {
		t.Fatalf("Knights after seat 1's second spell on its own turn = %d, want 2", got)
	}
}

// The Council of Four draw half: two draws on each of two separate turns of
// the same player trigger it twice (#1185).
func TestCouncilOfFour_SecondDrawEveryTurn(t *testing.T) {
	gs := newTracker4P(t)
	stampCreaturePT(addPerm(gs, 3, "The Council of Four", "legendary", "creature"), 3, 3)
	hand0 := len(gs.Seats[3].Hand)
	startTurn(gs, 1, 0)
	gameengine.DrawCards(gs, 0, 2, nil)
	for turn := 2; turn <= 4; turn++ {
		startTurn(gs, turn, turn-1)
	}
	startTurn(gs, 5, 0)
	gameengine.DrawCards(gs, 0, 2, nil)
	if got := len(gs.Seats[3].Hand) - hand0; got != 2 {
		t.Fatalf("Council controller drew %d over two of seat 0's turns, want 2", got)
	}
}

// Mahadi: "create a Treasure token for each creature that died this turn."
// A death on an earlier turn does not count; deaths of any player's creature
// this turn do (#1184).
func TestMahadi_CountsOnlyThisTurnsDeaths(t *testing.T) {
	gs := newTracker4P(t)
	stampCreaturePT(addPerm(gs, 0, "Mahadi, Emporium Master", "legendary", "creature"), 3, 3)
	startTurn(gs, 1, 1)
	killCreature(t, gs, 1) // dies on seat 1's turn
	startTurn(gs, 2, 0)
	killCreature(t, gs, 2)
	killCreature(t, gs, 0)
	gameengine.FireCardTrigger(gs, "end_step", map[string]interface{}{"active_seat": 0})
	if got := countNamed(gs, 0, "Treasure"); got != 2 {
		t.Fatalf("Mahadi made %d Treasures, want 2 (two deaths this turn, one on the previous turn)", got)
	}
}

// Feast of the Victorious Dead: "if one or more creatures died this turn, you
// gain that much life" — every creature, not only yours.
func TestFeastOfTheVictoriousDead_CountsEveryCreature(t *testing.T) {
	gs := newTracker4P(t)
	addPerm(gs, 0, "Feast of the Victorious Dead", "enchantment")
	startTurn(gs, 1, 0)
	killCreature(t, gs, 2)
	killCreature(t, gs, 3)
	before := gs.Seats[0].Life
	gameengine.FireCardTrigger(gs, "end_step", map[string]interface{}{"active_seat": 0})
	if got := gs.Seats[0].Life - before; got != 2 {
		t.Fatalf("Feast gained %d life after two opponents' creatures died this turn, want 2", got)
	}
}
