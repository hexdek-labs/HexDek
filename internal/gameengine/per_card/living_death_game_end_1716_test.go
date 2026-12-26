package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1716 (local pod run, seed 101852: Vorinclex returned by Living Death
// "present in zone battlefield but not in (Minted - Ceased)"). Living Death
// held the exiled creature cards in a local slice, in no zone, while it
// sacrificed every creature. A death trigger that ended the game made the
// elimination's orphan sweep cease the held cards, and Living Death then
// put them onto the battlefield with ceased IDs.
func TestLivingDeath_GameEndingDeathTriggerDoesNotCeaseExiledCards_1716(t *testing.T) {
	Reset()
	gs := newGame(t, 4)
	for _, s := range []int{2, 3} {
		gs.Seats[s].Lost = true
		gameengine.HandleSeatElimination(gs, s)
	}
	gs.Seats[0].Life = 0 // last opponent; the next CheckEnd applies the loss

	perm := func(seat int, name string, ast *gameast.CardAST, types ...string) *gameengine.Permanent {
		c := &gameengine.Card{Name: name, Owner: seat, Types: types, BasePower: 2, BaseToughness: 2, AST: ast}
		gameengine.MintOGInstanceID(gs, c)
		p := &gameengine.Permanent{
			Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(),
			Counters: map[string]int{}, Flags: map[string]int{},
		}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
		return p
	}
	// A creature on the battlefield to be sacrificed, and an enchantment
	// whose "whenever a creature dies" trigger runs CheckEnd.
	perm(1, "Bear", nil, "creature")
	perm(1, "Death Watcher", &gameast.CardAST{Name: "Death Watcher", Abilities: []gameast.Ability{
		&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "creature_dies", Actor: &gameast.Filter{Base: "creature"}},
			Effect: &gameast.GainLife{
				Amount: gameast.NumberOrRef{IsInt: true, Int: 1},
				Target: gameast.Filter{Base: "self"},
			},
			Raw: "whenever a creature dies, you gain 1 life",
		},
	}}, "enchantment")
	dead := &gameengine.Card{Name: "Vorinclex", Owner: 1, Types: []string{"creature"}, BasePower: 6, BaseToughness: 6}
	gameengine.MintOGInstanceID(gs, dead)
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, dead)

	livingDeathResolve(gs, &gameengine.StackItem{Controller: 1, Card: &gameengine.Card{Name: "Living Death", Owner: 1}})

	if gs.Flags["ended"] != 1 {
		t.Fatal("fixture: the death trigger should have ended the game")
	}
	back := false
	for _, p := range gs.Seats[1].Battlefield {
		if p.Card == dead {
			back = true
		}
	}
	if !back {
		t.Fatal("Living Death did not return Vorinclex")
	}
	if _, ceased := gs.CeasedInstanceIDs[dead.InstanceID]; ceased {
		t.Errorf("Vorinclex returned to the battlefield with a ceased ID")
	}
	for _, c := range gs.Seats[1].Exile {
		if c == dead {
			t.Errorf("Vorinclex is still listed in exile after returning")
		}
	}
	for _, v := range gameengine.RunAllInvariants(gs) {
		if v.Name == "ZoneConservation" || v.Name == "CardIdentity" {
			t.Errorf("end-of-game census: %s: %s", v.Name, v.Message)
		}
	}
}
