package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1190 — Valakut Exploration and Praetor's Grasp say "you may play that
// card for as long as it remains exiled". Valakut's grant died with
// Valakut; Praetor's Grasp's grant survived the card leaving exile and came
// back when it was exiled again.

func TestValakutExploration_GrantOutlivesValakut_1190(t *testing.T) {
	gs := newGame(t, 2)
	valakut := addPerm(gs, 0, "Valakut Exploration", "enchantment")
	land := addPerm(gs, 0, "Mountain", "land", "basic", "mountain")
	top := addCard(gs, 0, "Lightning Bolt", "instant")
	gs.Seats[0].Library = append([]*gameengine.Card{top}, gs.Seats[0].Library...)
	gameengine.FireCardTrigger(gs, "permanent_etb", map[string]interface{}{
		"perm": land, "controller_seat": 0,
	})
	if gameengine.GetZoneCastGrant(gs, top) == nil {
		t.Fatalf("setup: no grant on the exiled card")
	}
	if !gameengine.DestroyPermanent(gs, valakut, nil) {
		t.Fatalf("setup: Valakut not destroyed")
	}
	if gameengine.GetZoneCastGrant(gs, top) == nil {
		t.Fatalf("permission ended when Valakut left; it lasts as long as the card remains exiled")
	}
	gameengine.MoveCard(gs, top, 0, "exile", "graveyard", "test")
	if gameengine.GetZoneCastGrant(gs, top) != nil {
		t.Fatalf("permission kept after the card left exile")
	}
}

func TestPraetorsGrasp_GrantEndsWhenCardLeavesExile_1190(t *testing.T) {
	gs := newGame(t, 2)
	oracle := &gameengine.Card{Name: "Thassa's Oracle", Owner: 1, Types: []string{"creature"}}
	gs.Seats[1].Library = []*gameengine.Card{oracle}
	gs.Seats[1].Hand = []*gameengine.Card{{Name: "h", Owner: 1}}
	card := addCard(gs, 0, "Praetor's Grasp", "sorcery")
	gameengine.InvokeResolveHook(gs, &gameengine.StackItem{Controller: 0, Card: card})
	if gameengine.GetZoneCastGrant(gs, oracle) == nil {
		t.Fatalf("setup: no grant on the exiled card")
	}
	gameengine.MoveCard(gs, oracle, 1, "exile", "graveyard", "test")
	if gameengine.GetZoneCastGrant(gs, oracle) != nil {
		t.Fatalf("permission kept after the card left exile")
	}
	gameengine.MoveCard(gs, oracle, 1, "graveyard", "exile", "test")
	if gameengine.GetZoneCastGrant(gs, oracle) != nil {
		t.Fatalf("old permission revived when the card was exiled again")
	}
}
