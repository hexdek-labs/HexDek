package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Hostage Taker ("You may cast that card for as long as it remains
// exiled"), Praetor's Grasp ("You may play that card ...") and Opposition
// Agent ("You may play those cards ...") pay the card's mana cost. Their
// grants were built with NewFreeCastFromExilePermission (ManaCost 0), so
// the stolen card was cast for free. And CastFromZone only looked in the
// caster's own zone, so a card sitting in its owner's exile could not be
// cast at all ("not_in_zone").

func castStolen(t *testing.T, gs *gameengine.GameState, card *gameengine.Card, mana int) error {
	t.Helper()
	g := gameengine.GetZoneCastGrant(gs, card)
	if g == nil {
		t.Fatalf("setup: no grant on %s", card.Name)
	}
	s := gs.Seats[0]
	s.ManaPool = mana
	gameengine.EnsureTypedPool(s)
	s.Mana.C = mana
	_, err := gameengine.CastFromZone(gs, 0, card, gameengine.ZoneExile, g, nil)
	return err
}

func TestHostageTaker_StolenCardIsNotFree(t *testing.T) {
	for _, mana := range []int{0, 6} {
		gs := newGame(t, 2)
		gs.Turn, gs.Active = 3, 0
		gs.Phase, gs.Step = "precombat_main", ""
		victim := stampCreaturePT(addPerm(gs, 1, "Big Golem", "creature", "artifact"), 4, 4)
		victim.Card.CMC = 6
		ht := stampCreaturePT(addPerm(gs, 0, "Hostage Taker", "creature"), 2, 3)
		gameengine.InvokeETBHook(gs, ht)
		err := castStolen(t, gs, victim.Card, mana)
		if mana == 0 && err == nil {
			t.Fatalf("cast a 6-mana stolen card with no mana")
		}
		if mana == 6 && err != nil {
			t.Fatalf("could not cast the stolen card with 6 mana: %v", err)
		}
		if mana == 6 {
			gameengine.DrainStack(gs)
			var got *gameengine.Permanent
			for _, p := range gs.Seats[0].Battlefield {
				if p.Card == victim.Card {
					got = p
				}
			}
			if got == nil || got.Controller != 0 || got.Card.Owner != 1 {
				t.Fatalf("stolen card should be on seat 0's battlefield, owned by seat 1; got %+v", got)
			}
			for _, c := range gs.Seats[1].Exile {
				if c == victim.Card {
					t.Fatalf("stolen card still in its owner's exile after being cast")
				}
			}
		}
	}
}

func TestPraetorsGrasp_StolenCardIsNotFree(t *testing.T) {
	for _, mana := range []int{0, 5} {
		gs := newGame(t, 2)
		gs.Turn, gs.Active = 3, 0
		gs.Phase, gs.Step = "precombat_main", ""
		bomb := &gameengine.Card{Name: "Thassa's Oracle", Owner: 1, Types: []string{"creature"}, CMC: 5}
		gs.Seats[1].Library = []*gameengine.Card{bomb}
		gs.Seats[1].Hand = []*gameengine.Card{{Name: "h", Owner: 1}}
		grasp := addCard(gs, 0, "Praetor's Grasp", "sorcery")
		gameengine.InvokeResolveHook(gs, &gameengine.StackItem{Controller: 0, Card: grasp})
		err := castStolen(t, gs, bomb, mana)
		if mana == 0 && err == nil {
			t.Fatalf("cast a 5-mana stolen card with no mana")
		}
		if mana == 5 && err != nil {
			t.Fatalf("could not cast the stolen card with 5 mana: %v", err)
		}
	}
}

// The owner can't use the thief's grant.
func TestStolenCardGrant_OwnerCannotCast(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 1
	gs.Phase, gs.Step = "precombat_main", ""
	bomb := &gameengine.Card{Name: "Thassa's Oracle", Owner: 1, Types: []string{"creature"}, CMC: 2}
	gs.Seats[1].Library = []*gameengine.Card{bomb}
	gs.Seats[1].Hand = []*gameengine.Card{{Name: "h", Owner: 1}}
	grasp := addCard(gs, 0, "Praetor's Grasp", "sorcery")
	gameengine.InvokeResolveHook(gs, &gameengine.StackItem{Controller: 0, Card: grasp})
	g := gameengine.GetZoneCastGrant(gs, bomb)
	if g == nil {
		t.Fatalf("setup: no grant")
	}
	gs.Seats[1].ManaPool = 10
	if _, err := gameengine.CastFromZone(gs, 1, bomb, gameengine.ZoneExile, g, nil); err == nil {
		t.Fatalf("the card's owner cast it with the thief's grant")
	}
}
