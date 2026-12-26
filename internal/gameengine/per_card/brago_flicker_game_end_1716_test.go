package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1716 battlefield shape (Sun Titan, Charming Prince, Curious Colossus,
// Meteor Golem — all prod hits from Brago games; reproduced locally with
// seed 680 of a pod using prod's Brago deck). Brago's blink removed each
// permanent from the battlefield and THEN fired its exile triggers, so the
// card sat in no zone while observers ran. An observer whose trigger ended
// the game made the elimination's orphan sweep cease the card, and Brago
// then put it back onto the battlefield with a ceased ID.
func TestBrago_GameEndingExileTriggerDoesNotCeaseTheFlickeredCard_1716(t *testing.T) {
	Reset()
	gs := newGame(t, 4)
	for _, s := range []int{2, 3} {
		gs.Seats[s].Lost = true
		gameengine.HandleSeatElimination(gs, s)
	}
	gs.Seats[0].Life = 0 // last opponent; the next CheckEnd applies the loss

	mk := func(name string, ast *gameast.CardAST, types ...string) *gameengine.Permanent {
		c := &gameengine.Card{Name: name, Owner: 1, Types: types, BasePower: 2, BaseToughness: 2, AST: ast}
		gameengine.MintOGInstanceID(gs, c)
		p := &gameengine.Permanent{
			Card: c, Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(),
			Counters: map[string]int{}, Flags: map[string]int{},
		}
		gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, p)
		return p
	}
	brago := mk("Brago, King Eternal", nil, "creature", "legendary")
	// "Whenever a creature is exiled, you gain 1 life" — any observer on
	// the exile event runs CheckEnd after its trigger is pushed.
	mk("Exile Watcher", &gameast.CardAST{Name: "Exile Watcher", Abilities: []gameast.Ability{
		&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "exiled", Actor: &gameast.Filter{Base: "creature"}},
			Effect: &gameast.GainLife{
				Amount: gameast.NumberOrRef{IsInt: true, Int: 1},
				Target: gameast.Filter{Base: "self"},
			},
			Raw: "whenever a creature is exiled, you gain 1 life",
		},
	}}, "enchantment")
	oracle := mk("Sea Gate Oracle", nil, "creature")

	bragoBlinkOnCombatDamage(gs, brago, map[string]interface{}{
		"source_seat": 1, "source_card": "Brago, King Eternal",
	})

	if gs.Flags["ended"] != 1 {
		t.Fatal("fixture: the exile trigger should have ended the game")
	}
	var back *gameengine.Permanent
	for _, p := range gs.Seats[1].Battlefield {
		if p.Card == oracle.Card {
			back = p
		}
	}
	if back == nil {
		t.Fatal("Sea Gate Oracle did not return to the battlefield")
	}
	if _, ceased := gs.CeasedInstanceIDs[oracle.Card.InstanceID]; ceased {
		t.Errorf("Sea Gate Oracle came back onto the battlefield with a ceased ID")
	}
	for _, v := range gameengine.RunAllInvariants(gs) {
		if v.Name == "ZoneConservation" {
			t.Errorf("end-of-game census: %s", v.Message)
		}
	}
}
