package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1190 — "You may cast that card for as long as it remains exiled" lasts
// while the card stays in exile, not while the source is on the battlefield,
// and does not come back if the card leaves exile and is exiled again
// (CR 400.7).

func lifetimeGame(t *testing.T) *gameengine.GameState {
	t.Helper()
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	for i := 0; i < 5; i++ {
		gs.Seats[1].Library = append(gs.Seats[1].Library, &gameengine.Card{Name: "Loot", Owner: 1, Types: []string{"sorcery"}, CMC: 2})
	}
	return gs
}

func exiledWithGrant(gs *gameengine.GameState) *gameengine.Card {
	for _, c := range gs.Seats[1].Exile {
		if gameengine.GetZoneCastGrant(gs, c) != nil {
			return c
		}
	}
	return nil
}

func TestExileGrant_OutlivesSourceAndEndsWhenCardLeaves(t *testing.T) {
	for _, name := range []string{"Rev, Tithe Extractor", "Gonti, Canny Acquisitor"} {
		t.Run(name, func(t *testing.T) {
			gs := lifetimeGame(t)
			src := stampCreaturePT(addPerm(gs, 0, name, "creature", "legendary"), 2, 2)
			gameengine.FireCardTrigger(gs, "combat_damage_player", map[string]interface{}{
				"source_seat": 0, "defender_seat": 1, "target_seat": 1,
			})
			gameengine.DrainStack(gs)
			card := exiledWithGrant(gs)
			if card == nil {
				t.Fatalf("setup: no exiled card with a cast permission")
			}

			if !gameengine.DestroyPermanent(gs, src, nil) {
				t.Fatalf("setup: %s not destroyed", name)
			}
			if gameengine.GetZoneCastGrant(gs, card) == nil {
				t.Fatalf("permission ended when %s died; it lasts as long as the card remains exiled", name)
			}

			// Leaves exile, then is exiled again by something else.
			gameengine.MoveCard(gs, card, 1, "exile", "graveyard", "test")
			if gameengine.GetZoneCastGrant(gs, card) != nil {
				t.Fatalf("permission kept after the card left exile")
			}
			gameengine.MoveCard(gs, card, 1, "graveyard", "exile", "test")
			if gameengine.GetZoneCastGrant(gs, card) != nil {
				t.Fatalf("old permission revived when the card was exiled again")
			}
		})
	}
}

// Control: a while-the-source-is-on-the-battlefield grant still ends with
// its source.
func TestExileGrant_WhileSourceOnBattlefieldControl(t *testing.T) {
	gs := lifetimeGame(t)
	src := stampCreaturePT(addPerm(gs, 0, "Grant Source", "creature"), 2, 2)
	a := &gameengine.Card{Name: "A", Owner: 1, Types: []string{"sorcery"}}
	gs.Seats[1].Exile = append(gs.Seats[1].Exile, a)
	gameengine.RegisterZoneCastGrant(gs, a, &gameengine.ZoneCastPermission{
		Zone: "exile", Keyword: "test_while_on_bf", ManaCost: -1, RequireController: 0,
		Duration: "while_source_on_bf", SourceTimestamp: src.Timestamp,
	})
	gameengine.DestroyPermanent(gs, src, nil)
	if gameengine.GetZoneCastGrant(gs, a) != nil {
		t.Fatalf("while_source_on_bf grant survived its source")
	}
}
