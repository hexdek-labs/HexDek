package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// diabolicIntent mirrors the corpus parse (ast_dataset.jsonl): a
// Static{additional_cost} holding the raw sentence, then the spell body as
// a typed_spell_effect Tutor.
func diabolicIntent() *Card {
	return &Card{
		Name: "Diabolic Intent", Types: []string{"sorcery"}, CMC: 2,
		ManaCostString: "{1}{B}",
		AST: &gameast.CardAST{Name: "Diabolic Intent", Abilities: []gameast.Ability{
			&gameast.Static{
				Modification: &gameast.Modification{ModKind: "additional_cost",
					Args: []interface{}{"as an additional cost to cast this spell, sacrifice a creature"}},
				Raw: "as an additional cost to cast this spell, sacrifice a creature",
			},
			&gameast.Static{
				Modification: &gameast.Modification{ModKind: "typed_spell_effect",
					Args: []interface{}{&gameast.Tutor{
						Query: gameast.Filter{Base: "card", Quantifier: "one"}, Destination: "hand",
						Count: *gameast.NumInt(1), ShuffleAfter: true,
					}}},
				Raw: "search your library for a card, put that card into your hand, then shuffle",
			},
		}},
	}
}

func additionalCostGame(t *testing.T) (*GameState, *Seat) {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(3)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	seat := gs.Seats[0]
	seat.Life = 40
	seat.Library = []*Card{{Name: "Living Death", Owner: 0, Types: []string{"sorcery"}}}
	return gs, seat
}

// Tape g58 #50-#59: Diabolic Intent was cast with no creature on the
// battlefield and found Living Death. It can't be cast without a creature
// to sacrifice.
func TestMandatoryAdditionalCost_SacrificeRequired(t *testing.T) {
	gs, seat := additionalCostGame(t)
	spell := diabolicIntent()
	spell.Owner = 0
	seat.Hand = []*Card{spell}
	AddMana(gs, seat, "B", 2, "Swamp")

	if err := CastSpell(gs, 0, spell, nil); err == nil {
		t.Fatal("Diabolic Intent cast with no creature to sacrifice")
	}
	if len(seat.Hand) != 1 || seat.Hand[0] != spell || seat.Mana.Total() != 2 {
		t.Fatalf("refused cast changed state: hand=%d pool=%d", len(seat.Hand), seat.Mana.Total())
	}
}

func TestMandatoryAdditionalCost_SacrificePaidAtCast(t *testing.T) {
	gs, seat := additionalCostGame(t)
	spell := diabolicIntent()
	spell.Owner = 0
	seat.Hand = []*Card{spell}
	bear := addCreature(gs, 0, "Grizzly Bears", 2, 2)
	AddMana(gs, seat, "B", 2, "Swamp")

	if err := CastSpell(gs, 0, spell, nil); err != nil {
		t.Fatalf("cast failed: %v", err)
	}
	for _, p := range seat.Battlefield {
		if p == bear {
			t.Fatal("the creature was not sacrificed")
		}
	}
	inGY := false
	for _, c := range seat.Graveyard {
		if c == bear.Card {
			inGY = true
		}
	}
	if !inGY {
		t.Error("sacrificed creature is not in the graveyard")
	}
}

func TestMandatoryAdditionalCost_DiscardExcludesTheSpell(t *testing.T) {
	gs, seat := additionalCostGame(t)
	windfall := &Card{
		Name: "Unexpected Windfall", Owner: 0, Types: []string{"instant"}, CMC: 4, ManaCostString: "{2}{R}{R}",
		AST: &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Static{
			Modification: &gameast.Modification{ModKind: "additional_cost",
				Args: []interface{}{"as an additional cost to cast this spell, discard a card"}},
		}}},
	}
	seat.Hand = []*Card{windfall}
	if CanPayMandatoryAdditionalCosts(gs, 0, windfall) {
		t.Fatal("the spell itself counted as the card to discard")
	}
	seat.Hand = append(seat.Hand, &Card{Name: "Mountain", Owner: 0, Types: []string{"land"}})
	if !CanPayMandatoryAdditionalCosts(gs, 0, windfall) {
		t.Fatal("a second card in hand should pay the discard")
	}
}

func TestMandatoryAdditionalCost_Parse(t *testing.T) {
	for _, tc := range []struct {
		raw     string
		options int
	}{
		{"as an additional cost to cast this spell, sacrifice a creature", 1},
		{"As an additional cost to cast this spell, sacrifice an artifact or creature.", 1},
		{"as an additional cost to cast this spell, sacrifice an artifact or discard a card", 2},
		{"as an additional cost to cast this spell, discard a card or pay 3 life", 2},
		{"as an additional cost to cast this spell, pay 5 life or sacrifice a creature or enchantment", 2},
		{"as an additional cost to cast this spell, sacrifice two creatures", 1},
		{"as an additional cost to cast this spell, exile a creature card from your graveyard", 1},
		{"as an additional cost to cast this spell, sacrifice a creature or pay {3}{b}", 0},
		{"as an additional cost to cast this spell, sacrifice a creature that dealt damage this turn", 0},
		{"as an additional cost to cast this spell, you may blight 1", 0},
		{"this ability costs {1} less", 0},
	} {
		c, ok := parseMandatoryCost(tc.raw)
		got := 0
		if ok {
			got = len(c.options)
		}
		if got != tc.options {
			t.Errorf("%q: %d options, want %d", tc.raw, got, tc.options)
		}
	}
	c, _ := parseMandatoryCost("sacrifice an artifact or creature")
	if len(c.options) != 1 || len(c.options[0].types) != 2 {
		t.Errorf("'artifact or creature' should be one sacrifice with two types: %+v", c.options)
	}
}
