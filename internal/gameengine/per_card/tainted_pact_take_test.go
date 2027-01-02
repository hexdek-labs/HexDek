package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tainted Pact always took the combo line and exiled its controller's
// whole library, which wins only when an empty library wins and otherwise
// decks its controller (MAS full games, self_kill: 22 of 26 decking losses
// came from Tainted Pact). Now the caster takes the first nonland card
// unless an empty library wins: Laboratory Maniac or Jace, Wielder of
// Mysteries in play, or Thassa's Oracle in hand with the mana to cast it.
// Four seats.

func pactGame(t *testing.T) (*gameengine.GameState, *gameengine.StackItem) {
	t.Helper()
	gs := newGame(t, 4)
	gs.Active = 0
	addLibraryWithTypes(gs, 0, "Island", []string{"land"})
	addLibraryWithTypes(gs, 0, "Lightning Bolt", []string{"instant"})
	for _, n := range []string{"C", "D", "E", "F"} {
		addLibraryWithTypes(gs, 0, n, []string{"sorcery"})
	}
	card := addCard(gs, 0, "Tainted Pact", "instant")
	return gs, &gameengine.StackItem{Controller: 0, Card: card}
}

func winCard(name, raw string) *gameengine.Card {
	return &gameengine.Card{Name: name, Owner: 0, Types: []string{"creature"}, CMC: 2,
		AST: &gameast.CardAST{Name: name, Abilities: []gameast.Ability{&gameast.Static{Raw: raw}}}}
}

func TestTaintedPactTake_NoWinTakesFirstNonland(t *testing.T) {
	gs, item := pactGame(t)
	gameengine.InvokeResolveHook(gs, item)
	s := gs.Seats[0]
	if len(s.Library) != 4 {
		t.Fatalf("Tainted Pact stops when it takes a card: library %d, want 4", len(s.Library))
	}
	found := false
	for _, c := range s.Hand {
		if c.DisplayName() == "Lightning Bolt" {
			found = true
		}
	}
	if !found {
		t.Fatalf("the first nonland card (Lightning Bolt) goes to hand; hand=%v", handNames(s.Hand))
	}
	if len(s.Exile) != 1 || s.Exile[0].DisplayName() != "Island" {
		t.Fatalf("the Island before it is exiled; exile=%v", handNames(s.Exile))
	}
}

func TestTaintedPactTake_LabManiacEmptiesLibrary(t *testing.T) {
	for _, name := range []string{"Laboratory Maniac", "Jace, Wielder of Mysteries"} {
		gs, item := pactGame(t)
		c := winCard(name, "if you would draw a card while your library has no cards in it, you win the game instead")
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{Card: c, Controller: 0, Owner: 0, Flags: map[string]int{}})
		gameengine.InvokeResolveHook(gs, item)
		if len(gs.Seats[0].Library) != 0 {
			t.Fatalf("with %s in play, Tainted Pact empties the library; %d left", name, len(gs.Seats[0].Library))
		}
	}
}

func castableOracleGame(t *testing.T) (*gameengine.GameState, *gameengine.StackItem) {
	t.Helper()
	gs, item := pactGame(t)
	gs.Phase, gs.Step = "main", "precombat_main"
	oracle := winCard("Thassa's Oracle", "if x is greater than or equal to the number of cards in your library, you win the game")
	oracle.ManaCostString = "{U}{U}"
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, oracle)
	for i := 0; i < 2; i++ {
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{
			Card: &gameengine.Card{Name: "Island", Owner: 0, Types: []string{"land", "basic", "island"}}, Controller: 0, Owner: 0, Flags: map[string]int{}})
	}
	return gs, item
}

func TestTaintedPactTake_CastableOracleEmptiesLibrary(t *testing.T) {
	gs, item := castableOracleGame(t)
	gameengine.InvokeResolveHook(gs, item)
	if len(gs.Seats[0].Library) != 0 {
		t.Fatalf("with Thassa's Oracle castable, Tainted Pact empties the library; %d left", len(gs.Seats[0].Library))
	}
}

// Cast in another player's turn, Thassa's Oracle (a creature) would wait
// past the caster's draw step, and the empty library loses first: take a
// card instead (MAS full games, self_kill: Tainted Pact still decked its
// caster 8 times).
func TestTaintedPactTake_OracleNotCastableInAnotherTurn(t *testing.T) {
	gs, item := castableOracleGame(t)
	gs.Active = 1
	gameengine.InvokeResolveHook(gs, item)
	if len(gs.Seats[0].Library) == 0 {
		t.Fatal("in another player's turn the Oracle can't be cast now; Tainted Pact takes a card")
	}
}

// Demonic Consultation, the sibling: without an empty-library win it names
// a card still in the library, so the library is not emptied when that
// card is below the top six.
func TestDemonicConsultationName_NoWinNamesALibraryCard(t *testing.T) {
	gs := newGame(t, 4)
	gs.Active = 0
	for _, n := range []string{"Z1", "Z2", "Z3", "Z4", "Z5", "Z6", "Z7", "Z8", "A Tutor Target", "Z9", "Z10"} {
		addLibraryWithTypes(gs, 0, n, []string{"sorcery"})
	}
	card := addCard(gs, 0, "Demonic Consultation", "instant")
	gameengine.InvokeResolveHook(gs, &gameengine.StackItem{Controller: 0, Card: card})
	s := gs.Seats[0]
	if len(s.Library) == 0 {
		t.Fatal("with no empty-library win, Demonic Consultation must not exile the whole library")
	}
	found := false
	for _, c := range s.Hand {
		if c.DisplayName() == "A Tutor Target" {
			found = true
		}
	}
	if !found {
		t.Fatalf("the named card goes to hand; hand=%v", handNames(s.Hand))
	}
}
