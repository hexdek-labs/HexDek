package tournament

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// #1325 — a card the seat may cast from exile under a ZoneCastGrant
// (impulse draw, "you may cast that card", hideaway) was never cast: the
// driver offered hand cards and graveyard flashback/escape only, and
// CastFromZone had no production caller.

func exileGrantGame(t *testing.T) (*gameengine.GameState, *gameengine.Card) {
	t.Helper()
	gs := gameengine.NewGameState(2, rand.New(rand.NewSource(1)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	seat := gs.Seats[0]
	for i := 0; i < 5; i++ {
		seat.Library = append(seat.Library, &gameengine.Card{Name: "Library Card", Owner: 0, Types: []string{"sorcery"}})
	}
	spell := &gameengine.Card{
		Name: "Exiled Divination", Owner: 0, Types: []string{"sorcery"},
		ManaCostString: "{1}{U}", CMC: 2,
		AST: &gameast.CardAST{Name: "Exiled Divination", Abilities: []gameast.Ability{
			&gameast.Static{Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{
				&gameast.Draw{Count: *gameast.NumInt(2), Target: gameast.Filter{Base: "self"}},
			}}, Raw: "draw two cards"},
		}},
	}
	seat.Exile = append(seat.Exile, spell)
	gameengine.RegisterZoneCastGrant(gs, spell, &gameengine.ZoneCastPermission{
		Zone: gameengine.ZoneExile, Keyword: "impulse_play", ManaCost: -1,
		RequireController: 0, SourceName: "Test Impulse", Duration: "until_end_of_turn", GrantTurn: gs.Turn,
	})
	gameengine.AddMana(gs, seat, "U", 1, "Island")
	gameengine.AddMana(gs, seat, "C", 1, "Wastes")
	return gs, spell
}

func TestExileGrant_CandidateOffered(t *testing.T) {
	gs, spell := exileGrantGame(t)
	list := buildCastableList(gs, 0)
	if !r127Offered(list, "Exiled Divination") {
		t.Fatal("an affordable card castable from exile under a grant must be offered")
	}
	if !spell.CastingZoneGrant {
		t.Error("the candidate must be marked CastingZoneGrant so the driver routes to CastFromZone")
	}
}

func TestExileGrant_UnaffordableNotOffered(t *testing.T) {
	gs, _ := exileGrantGame(t)
	gs.Seats[0].Mana = &gameengine.ColoredManaPool{}
	gs.Seats[0].ManaPool = 0
	if r127Offered(buildCastableList(gs, 0), "Exiled Divination") {
		t.Fatal("offered with no mana")
	}
}

func TestExileGrant_MainPhaseCastsIt(t *testing.T) {
	gs, spell := exileGrantGame(t)
	gs.Seats[0].Hat = hat.NewYggdrasilHatWithNoise(nil, 0, 0)
	gs.Seats[1].Hat = hat.NewYggdrasilHatWithNoise(nil, 0, 0)
	runMainPhase(gs, 0, true)
	if cardInAnyExile(gs, spell) {
		t.Fatalf("the granted card is still in exile after the main phase")
	}
	if len(gs.Seats[0].Hand) != 2 {
		t.Errorf("hand %d after casting the exiled draw-two, want 2", len(gs.Seats[0].Hand))
	}
}
