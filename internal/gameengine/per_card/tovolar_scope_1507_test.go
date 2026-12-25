package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1507 / tape r6 g503: Tovolar's per_card triggers went on the stack in
// every other player's upkeep and for other players' creatures' combat
// damage, and its own Wolves' combat damage drew nothing (the event names
// the source "source_perm", the handler read "attacker_perm").

func tovolarGame(t *testing.T, wolves int) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	gs := newGame(t, 2)
	gs.EventPolicy = gameengine.EventLogFull
	gs.Turn = 3
	tov := tovCreature(gs, 0, "Tovolar, Dire Overlord", "creature", "legendary", "human", "werewolf")
	for i := 1; i < wolves; i++ {
		tovCreature(gs, 0, "Wolf", "creature", "wolf")
	}
	addLibrary(gs, 0, "A", "B", "C")
	return gs, tov
}

func tovolarPushes(gs *gameengine.GameState) int {
	n := 0
	for _, e := range gs.EventLog {
		if e.Kind == "stack_push" && strings.Contains(e.Source, "Tovolar") {
			n++
		}
	}
	return n
}

func TestTovolar_NoTriggerInAnotherPlayersUpkeep(t *testing.T) {
	gs, _ := tovolarGame(t, 3)
	gs.Active = 1
	gameengine.FireCardTrigger(gs, "upkeep", map[string]interface{}{"active_seat": 1})
	gameengine.DrainStack(gs)
	if n := tovolarPushes(gs); n != 0 {
		t.Fatalf("Tovolar put %d triggers on the stack in an opponent's upkeep", n)
	}
	if gs.DayNight == gameengine.DayNightNight {
		t.Fatal("an opponent's upkeep made it night")
	}
}

func TestTovolar_NoTriggerWithFewerThanThreeWolves(t *testing.T) {
	gs, _ := tovolarGame(t, 2)
	gs.Active = 0
	gameengine.FireCardTrigger(gs, "upkeep", map[string]interface{}{"active_seat": 0})
	gameengine.DrainStack(gs)
	if n := tovolarPushes(gs); n != 0 {
		t.Fatalf("Tovolar triggered %d times with two Wolves/Werewolves (intervening if false)", n)
	}
}

func TestTovolar_ThreeWolvesMakesItNightOnce(t *testing.T) {
	gs, _ := tovolarGame(t, 3)
	gs.Active = 0
	gameengine.FireCardTrigger(gs, "upkeep", map[string]interface{}{"active_seat": 0})
	gameengine.DrainStack(gs)
	if n := tovolarPushes(gs); n != 1 {
		t.Fatalf("Tovolar triggered %d times in its controller's upkeep, want 1", n)
	}
	if gs.DayNight != gameengine.DayNightNight {
		t.Fatalf("day/night=%q, want night", gs.DayNight)
	}
}

func TestTovolar_OwnWolfDamageDrawsOpponentsDoesNotTrigger(t *testing.T) {
	gs, _ := tovolarGame(t, 1)
	gs.Active = 1
	oppWolf := tovCreature(gs, 1, "Opp Wolf", "creature", "wolf")
	gameengine.FireCardTrigger(gs, "combat_damage_player", map[string]interface{}{
		"source_seat": 1, "defender_seat": 0, "amount": 2,
		"source_perm": oppWolf, "damage_seat": 1,
	})
	gameengine.DrainStack(gs)
	if n := tovolarPushes(gs); n != 0 {
		t.Fatalf("an opponent's Wolf dealing combat damage put %d Tovolar triggers on the stack", n)
	}
	hand := len(gs.Seats[0].Hand)
	gs.Active = 0
	ownWolf := tovCreature(gs, 0, "Own Wolf", "creature", "wolf")
	gameengine.FireCardTrigger(gs, "combat_damage_player", map[string]interface{}{
		"source_seat": 0, "defender_seat": 1, "amount": 2,
		"source_perm": ownWolf, "damage_seat": 0,
	})
	gameengine.DrainStack(gs)
	if got := len(gs.Seats[0].Hand); got != hand+1 {
		t.Fatalf("hand %d -> %d after own Wolf's combat damage, want +1", hand, got)
	}
}

func tovCreature(gs *gameengine.GameState, seat int, name string, types ...string) *gameengine.Permanent {
	p := addPerm(gs, seat, name, types...)
	p.Card.BasePower, p.Card.BaseToughness = 2, 2
	return p
}
