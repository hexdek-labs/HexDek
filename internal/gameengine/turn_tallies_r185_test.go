package gameengine

import (
	"math/rand"
	"reflect"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Regressions for the seat-tracker plan slice 1 (docs/seat-tracker-plan-r185.md,
// #1184 #1179 #1185 #1186): every "this turn" tally resets for EVERY seat at
// the start of every game turn, exactly once per game turn.

func newTallyGame4P(t *testing.T) *GameState {
	t.Helper()
	gs := NewGameState(4, rand.New(rand.NewSource(185)), nil)
	for i, s := range gs.Seats {
		s.Life = 40
		for j := 0; j < 20; j++ {
			s.Library = append(s.Library, &Card{Name: "Filler", Owner: i, Types: []string{"land"}})
		}
	}
	return gs
}

// beginTurn mirrors the turn driver: stamp the game turn, make seat active,
// run the untap step.
func beginTurn(gs *GameState, turn, active int) {
	gs.Turn = turn
	gs.Active = active
	gs.Phase, gs.Step = "beginning", "untap"
	UntapAll(gs, active)
	gs.Phase, gs.Step = "precombat_main", ""
}

// Seat 2 gains life, draws, casts, spends mana and loses a creature during
// seat 0's turn. When seat 1's turn begins, none of that is "this turn" for
// seat 2 any more, and what seat 2 does on seat 1's turn counts from zero.
func TestTurnTallies_WaitingSeatResetsAtEveryGameTurn(t *testing.T) {
	gs := newTallyGame4P(t)
	beginTurn(gs, 1, 0)

	GainLife(gs, 2, 3, "test")
	DrawCards(gs, 2, 2, nil)
	IncrementCastCount(gs, 2)
	IncrementCastCount(gs, 2)
	TrackManaSpentThisTurn(gs, 2, 5)
	bear := addCreature(gs, 2, "Grizzly Bears", 2, 2)
	if !DestroyPermanent(gs, bear, nil) {
		t.Fatalf("setup: bear did not die")
	}
	s2 := gs.Seats[2]
	if s2.Turn.LifeGained != 3 || s2.Turn.CardsDrawn != 2 || s2.Turn.SpellsCast != 2 ||
		s2.Turn.ManaSpent != 5 || s2.Turn.CreaturesDied != 1 {
		t.Fatalf("setup: seat 2 turn-1 tallies not recorded: %+v", s2.Turn)
	}

	beginTurn(gs, 2, 1) // seat 1's turn: seat 2 is still waiting

	if got := s2.Turn; got.LifeGained != 0 || got.CardsDrawn != 0 || got.SpellsCast != 0 ||
		got.ManaSpent != 0 || got.CreaturesDied != 0 || len(got.Casts) != 0 {
		t.Fatalf("waiting seat 2 kept turn-1 tallies into turn 2: %+v", got)
	}
	if s2.SpellsCastThisTurn != 0 {
		t.Fatalf("waiting seat 2 SpellsCastThisTurn = %d on turn 2, want 0", s2.SpellsCastThisTurn)
	}
	for _, k := range []string{"life_gained_this_turn", "cards_drawn_this_turn", "spells_cast_this_turn"} {
		if v := s2.Flags[k]; v != 0 {
			t.Fatalf("waiting seat 2 Flags[%q] = %d on turn 2, want 0", k, v)
		}
	}
	if v := gs.Flags["creature_died_this_turn"]; v != 0 {
		t.Fatalf("gs.Flags[creature_died_this_turn] = %d on turn 2, want 0", v)
	}

	// An instant seat 2 casts on seat 1's turn is its FIRST spell this turn.
	IncrementCastCount(gs, 2)
	if s2.Turn.SpellsCast != 1 || s2.SpellsCastThisTurn != 1 {
		t.Fatalf("instant on seat 1's turn: Turn.SpellsCast=%d SpellsCastThisTurn=%d, want 1/1",
			s2.Turn.SpellsCast, s2.SpellsCastThisTurn)
	}
	// Expend: 4 mana spent on seat 1's turn crosses expend 4 from zero.
	if total := TrackManaSpentThisTurn(gs, 2, 4); total != 4 {
		t.Fatalf("expend: seat 2 mana spent this turn = %d after a 4-mana spell on turn 2, want 4", total)
	}

	// Seat 2's own turn: round-scope SpellsCastLastTurn covers every spell
	// since its previous turn start (none yet), i.e. all 3.
	beginTurn(gs, 3, 2)
	if s2.SpellsCastLastTurn != 3 {
		t.Fatalf("seat 2 SpellsCastLastTurn = %d at its turn start, want 3", s2.SpellsCastLastTurn)
	}
	if gs.Seats[1].SpellsCastLastTurn != 0 {
		t.Fatalf("seat 1 (not active) SpellsCastLastTurn changed: %d", gs.Seats[1].SpellsCastLastTurn)
	}
}

// Every TurnCounters field, set non-zero on every seat, is zero for every
// seat after the next game turn's untap. Reflection keeps new fields covered.
func TestTurnTallies_EveryFieldEverySeat(t *testing.T) {
	gs := newTallyGame4P(t)
	beginTurn(gs, 1, 0)
	for _, s := range gs.Seats {
		v := reflect.ValueOf(&s.Turn).Elem()
		for i := 0; i < v.NumField(); i++ {
			f := v.Field(i)
			switch f.Kind() {
			case reflect.Int:
				f.SetInt(7)
			case reflect.Bool:
				f.SetBool(true)
			case reflect.Slice:
				f.Set(reflect.MakeSlice(f.Type(), 1, 1))
			default:
				t.Fatalf("TurnCounters.%s: unhandled kind %s; extend this test", v.Type().Field(i).Name, f.Kind())
			}
		}
		s.SpellsCastThisTurn = 7
		s.DescendedThisTurn = true
	}
	gs.SpellsCastThisTurn = 9

	beginTurn(gs, 2, 1)

	for si, s := range gs.Seats {
		v := reflect.ValueOf(s.Turn)
		for i := 0; i < v.NumField(); i++ {
			f := v.Field(i)
			if f.Kind() == reflect.Slice {
				if f.Len() != 0 {
					t.Errorf("seat %d TurnCounters.%s len=%d after next turn's untap, want 0", si, v.Type().Field(i).Name, f.Len())
				}
				continue
			}
			if !f.IsZero() {
				t.Errorf("seat %d TurnCounters.%s = %v after next turn's untap, want zero", si, v.Type().Field(i).Name, f.Interface())
			}
		}
		if s.SpellsCastThisTurn != 0 || s.DescendedThisTurn {
			t.Errorf("seat %d SpellsCastThisTurn=%d DescendedThisTurn=%v, want 0/false", si, s.SpellsCastThisTurn, s.DescendedThisTurn)
		}
	}
	if gs.SpellsCastThisTurn != 0 {
		t.Errorf("gs.SpellsCastThisTurn = %d, want 0", gs.SpellsCastThisTurn)
	}
}

// Exactly once per game turn: a second untap step in the same turn (an
// additional beginning phase) must not wipe the turn's history, and an extra
// turn for the same seat (new gs.Turn) must reset.
func TestTurnTallies_OncePerGameTurn(t *testing.T) {
	gs := newTallyGame4P(t)
	beginTurn(gs, 1, 0)
	GainLife(gs, 0, 2, "test")
	GainLife(gs, 3, 4, "test")
	IncrementCastCount(gs, 0)

	UntapAll(gs, 0) // additional beginning phase, same game turn
	if gs.Seats[0].Turn.LifeGained != 2 || gs.Seats[3].Turn.LifeGained != 4 || gs.Seats[0].Turn.SpellsCast != 1 || gs.SpellsCastThisTurn != 1 {
		t.Fatalf("second untap in the same turn wiped tallies: seat0 gained=%d cast=%d seat3 gained=%d storm=%d",
			gs.Seats[0].Turn.LifeGained, gs.Seats[0].Turn.SpellsCast, gs.Seats[3].Turn.LifeGained, gs.SpellsCastThisTurn)
	}

	beginTurn(gs, 2, 0) // extra turn for seat 0
	if gs.Seats[0].Turn.LifeGained != 0 || gs.Seats[3].Turn.LifeGained != 0 || gs.SpellsCastThisTurn != 0 {
		t.Fatalf("extra turn did not reset: seat0 gained=%d seat3 gained=%d storm=%d",
			gs.Seats[0].Turn.LifeGained, gs.Seats[3].Turn.LifeGained, gs.SpellsCastThisTurn)
	}
}

// Morbid (evalCondition) and descend read game-turn facts: a death on turn 1
// is not "this turn" on turn 2.
func TestTurnTallies_MorbidAndDescendExpire(t *testing.T) {
	gs := newTallyGame4P(t)
	beginTurn(gs, 1, 0)
	src := addCreature(gs, 0, "Gravetiller Wurm", 4, 4)
	morbid := &gameast.Condition{Kind: "morbid"}
	descended := &gameast.Condition{Kind: "descended_this_turn"}

	bear := addCreature(gs, 0, "Grizzly Bears", 2, 2)
	if !DestroyPermanent(gs, bear, nil) {
		t.Fatalf("setup: bear did not die")
	}
	if !evalCondition(gs, src, morbid) {
		t.Fatalf("morbid false on the turn a creature died")
	}
	if !evalCondition(gs, src, descended) {
		t.Fatalf("descended false on the turn a permanent card hit the graveyard")
	}

	beginTurn(gs, 2, 1)
	if evalCondition(gs, src, morbid) {
		t.Fatalf("morbid still true on turn 2 with no death this turn (#1186)")
	}
	if evalCondition(gs, src, descended) {
		t.Fatalf("descended still true on turn 2")
	}
}

// "Second card each turn": the draw ordinal passed to card_drawn triggers
// restarts every game turn for every seat (#1185).
func TestTurnTallies_DrawOrdinalRestartsEachTurn(t *testing.T) {
	gs := newTallyGame4P(t)
	var ords []int
	for turn := 1; turn <= 3; turn++ {
		beginTurn(gs, turn, (turn-1)%4)
		DrawCards(gs, 0, 2, nil)
		ords = append(ords, gs.Seats[0].Turn.CardsDrawn)
	}
	for i, n := range ords {
		if n != 2 {
			t.Fatalf("turn %d: seat 0 cards drawn this turn = %d after 2 draws, want 2 (all: %v)", i+1, n, ords)
		}
	}
}

// gs.TurnDeaths is the game-wide "creatures died this turn" roll-up: every
// creature, any controller, reset each game turn. "Died under your control"
// stays per seat.
func TestTurnTallies_TurnDeathsRollup(t *testing.T) {
	gs := newTallyGame4P(t)
	beginTurn(gs, 1, 0)
	src := addCreature(gs, 0, "Priest of the Crossing", 1, 1)
	for _, seat := range []int{0, 2, 3} {
		if !DestroyPermanent(gs, addCreature(gs, seat, "Grizzly Bears", 2, 2), nil) {
			t.Fatalf("setup: death on seat %d failed", seat)
		}
	}
	if gs.TurnDeaths != 3 {
		t.Fatalf("gs.TurnDeaths = %d after three deaths, want 3", gs.TurnDeaths)
	}
	if n, ok := whereXCount(gs, src, "x is the number of creatures that died this turn"); !ok || n != 3 {
		t.Fatalf("plain 'creatures that died this turn' X = %d (%v), want 3", n, ok)
	}
	if n, ok := whereXCount(gs, src, "x is the number of creatures that died under your control this turn"); !ok || n != 1 {
		t.Fatalf("'died under your control this turn' X = %d (%v), want 1", n, ok)
	}
	beginTurn(gs, 2, 1)
	if gs.TurnDeaths != 0 {
		t.Fatalf("gs.TurnDeaths = %d on the next turn, want 0", gs.TurnDeaths)
	}
}
