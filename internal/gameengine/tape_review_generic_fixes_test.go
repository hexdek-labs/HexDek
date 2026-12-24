package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape g11 #305/#318: Riveteers Overlook ("search your library for a basic
// Swamp, Mountain, or Forest card") found Overgrown Tomb.
func TestTutorFilter_BasicTypeListRequiresBasic(t *testing.T) {
	f := gameast.Filter{Base: "basic swamp, mountain, or forest_card"}
	tomb := &Card{Name: "Overgrown Tomb", Types: []string{"land", "swamp", "forest"}}
	forest := &Card{Name: "Forest", Types: []string{"basic", "land", "forest"}}
	swamp := &Card{Name: "Swamp", Types: []string{"basic", "land", "swamp"}}
	island := &Card{Name: "Island", Types: []string{"basic", "land", "island"}}
	if cardMatchesTutorFilter(tomb, f) {
		t.Error("a nonbasic Swamp Forest matched 'basic Swamp, Mountain, or Forest'")
	}
	if !cardMatchesTutorFilter(forest, f) || !cardMatchesTutorFilter(swamp, f) {
		t.Error("basic Forest / basic Swamp should match")
	}
	if cardMatchesTutorFilter(island, f) {
		t.Error("a basic Island is not in the list")
	}
}

// Tape g7 #1474-#1479: Skullsnatcher ("exile up to two target cards from
// that player's graveyard"; the parser keeps only base "card") exiled one
// card from its own controller's graveyard after hitting an opponent.
func TestExileFromGraveyard_UnqualifiedTargetsOpponentsUpToN(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(1)), nil)
	src := &Permanent{Card: &Card{Name: "Skullsnatcher", Owner: 0}, Controller: 0, Owner: 0}
	mine := &Card{Name: "Reconnaissance Mission", Owner: 0, Types: []string{"enchantment"}}
	gs.Seats[0].Graveyard = []*Card{mine}
	gs.Seats[1].Graveyard = []*Card{
		{Name: "Eerie Interlude", Owner: 1, Types: []string{"instant"}},
		{Name: "Forest", Owner: 1, Types: []string{"land"}},
		{Name: "Island", Owner: 1, Types: []string{"land"}},
	}
	ok := exileFromGraveyard(gs, src, &gameast.Exile{Target: gameast.Filter{
		Base: "card", Quantifier: "up_to_n", Count: gameast.NumInt(2), Targeted: true,
	}})
	if !ok {
		t.Fatal("nothing exiled")
	}
	if len(gs.Seats[0].Graveyard) != 1 {
		t.Error("the controller's own graveyard was exiled from")
	}
	if len(gs.Seats[1].Graveyard) != 1 {
		t.Errorf("opponent graveyard has %d left, want 1 (two exiled)", len(gs.Seats[1].Graveyard))
	}
}

// Tape g7 #436-#441: Murderous Cut cost {B} off a 7-card graveyard and
// exiled nothing. Delve's reduction must be paid by exiling the cards.
func TestDelve_ReductionExilesGraveyardCards(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(1)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	seat := gs.Seats[0]
	seat.Library = []*Card{{Name: "A", Owner: 0}, {Name: "B", Owner: 0}, {Name: "C", Owner: 0}, {Name: "D", Owner: 0}}
	for i := 0; i < 7; i++ {
		seat.Graveyard = append(seat.Graveyard, &Card{Name: "Filler", Owner: 0, Types: []string{"instant"}})
	}
	cruise := &Card{
		Name: "Treasure Cruise", Owner: 0, Types: []string{"sorcery"}, CMC: 8, ManaCostString: "{7}{U}",
		AST: &gameast.CardAST{Name: "Treasure Cruise", Abilities: []gameast.Ability{
			&gameast.Keyword{Name: "delve", Raw: "delve"},
			&gameast.Static{Modification: &gameast.Modification{ModKind: "typed_spell_effect",
				Args: []interface{}{&gameast.Draw{Count: *gameast.NumInt(3), Target: gameast.Filter{Base: "self", Quantifier: "one"}}}}},
		}},
	}
	seat.Hand = []*Card{cruise}
	AddMana(gs, seat, "U", 1, "Island")
	if err := CastSpell(gs, 0, cruise, nil); err != nil {
		t.Fatalf("cast failed: %v", err)
	}
	if len(seat.Exile) != 7 {
		t.Fatalf("delve exiled %d cards, want 7 (it paid {7})", len(seat.Exile))
	}
}
