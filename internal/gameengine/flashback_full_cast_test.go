package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape review r2 P5/P8:
//   - g104 #1941: Eviscerator's Insight ("as an additional cost to cast
//     this spell, sacrifice an artifact or creature"; flashback {4}{B})
//     was flashed back without the sacrifice.
//   - g102 #1496-#1500: a flashed-back Faithless Looting cast in main phase
//     1 stayed on the stack until end of combat, and cast triggers never
//     saw it.

func insightCard() *Card {
	return &Card{
		Name: "Eviscerator's Insight", Owner: 0, Types: []string{"instant"}, CMC: 2, ManaCostString: "{1}{B}",
		AST: &gameast.CardAST{Name: "Eviscerator's Insight", Abilities: []gameast.Ability{
			&gameast.Static{Raw: "as an additional cost to cast this spell, sacrifice an artifact or creature",
				Modification: &gameast.Modification{ModKind: "additional_cost",
					Args: []interface{}{"as an additional cost to cast this spell, sacrifice an artifact or creature"}}},
			&gameast.Static{Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{
				&gameast.Draw{Count: *gameast.NumInt(2), Target: gameast.Filter{Base: "self", Quantifier: "one"}},
			}}},
			&gameast.Keyword{Name: "flashback", Args: []interface{}{"{4}{b}"}, Raw: "flashback {4}{b}"},
		}},
	}
}

func flashbackGame(t *testing.T) (*GameState, *Seat) {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(5)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	seat := gs.Seats[0]
	for i := 0; i < 5; i++ {
		seat.Library = append(seat.Library, &Card{Name: "Filler", Owner: 0, Types: []string{"land"}})
	}
	return gs, seat
}

func TestFlashback_PaysMandatoryAdditionalCost(t *testing.T) {
	gs, seat := flashbackGame(t)
	fodder := &Permanent{Card: &Card{Name: "Fodder", Owner: 0, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1},
		Controller: 0, Owner: 0, Counters: map[string]int{}, Flags: map[string]int{}}
	seat.Battlefield = append(seat.Battlefield, fodder)
	card := insightCard()
	seat.Graveyard = []*Card{card}
	AddMana(gs, seat, "B", 5, "Swamp")
	res, err := CastFlashback(gs, 0, card, -1)
	if err != nil {
		t.Fatalf("flashback cast failed: %v", err)
	}
	for _, p := range seat.Battlefield {
		if p == fodder {
			t.Fatal("Eviscerator's Insight was flashed back without sacrificing an artifact or creature")
		}
	}
	FinishGraveyardCast(gs, 0, res.StackItem)
	if len(gs.Stack) != 0 {
		t.Fatalf("flashback spell still on the stack after its cast finished (%d items)", len(gs.Stack))
	}
	if len(seat.Hand) != 2 {
		t.Fatalf("drew %d cards, want 2", len(seat.Hand))
	}
}

func TestFlashback_RefusedWhenAdditionalCostUnpayable(t *testing.T) {
	gs, seat := flashbackGame(t)
	card := insightCard()
	seat.Graveyard = []*Card{card}
	AddMana(gs, seat, "B", 5, "Swamp")
	if _, err := CastFlashback(gs, 0, card, -1); err == nil {
		t.Fatal("flashback succeeded with nothing to sacrifice")
	}
	if len(seat.Graveyard) != 1 {
		t.Fatal("refused flashback still moved the card out of the graveyard")
	}
}

// A flashback cast is a cast: "whenever you cast an instant or sorcery
// spell" sees it.
func TestFlashback_FinishFiresCastTriggers(t *testing.T) {
	gs, seat := flashbackGame(t)
	seat.Life = 20
	watcher := &Permanent{Card: &Card{Name: "Cast Watcher", Owner: 0, Types: []string{"enchantment"},
		AST: &gameast.CardAST{Name: "Cast Watcher", Abilities: []gameast.Ability{
			&gameast.Triggered{
				Trigger: gameast.Trigger{Event: "cast_filtered"},
				Effect:  &gameast.GainLife{Amount: gameast.NumberOrRef{IsInt: true, Int: 1}, Target: gameast.Filter{Base: "self"}},
				Raw:     "whenever you cast an instant or sorcery spell, you gain 1 life",
			},
		}}}, Controller: 0, Owner: 0, Counters: map[string]int{}, Flags: map[string]int{}}
	seat.Battlefield = append(seat.Battlefield, watcher)
	looting := &Card{Name: "Faithless Looting", Owner: 0, Types: []string{"sorcery"}, CMC: 1, ManaCostString: "{R}",
		AST: &gameast.CardAST{Name: "Faithless Looting", Abilities: []gameast.Ability{
			&gameast.Static{Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{
				&gameast.Draw{Count: *gameast.NumInt(2), Target: gameast.Filter{Base: "self", Quantifier: "one"}},
			}}},
			&gameast.Keyword{Name: "flashback", Args: []interface{}{"{2}{r}"}, Raw: "flashback {2}{r}"},
		}}}
	seat.Graveyard = []*Card{looting}
	AddMana(gs, seat, "R", 3, "Mountain")
	res, err := CastFlashback(gs, 0, looting, -1)
	if err != nil {
		t.Fatalf("flashback cast failed: %v", err)
	}
	FinishGraveyardCast(gs, 0, res.StackItem)
	if seat.Life != 21 {
		t.Fatalf("cast trigger did not see the flashback cast: life %d, want 21", seat.Life)
	}
	if len(gs.Stack) != 0 {
		t.Fatalf("stack not empty after the cast finished: %d", len(gs.Stack))
	}
}
