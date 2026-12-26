package tournament

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// A card the seat may cast from its GRAVEYARD under a ZoneCastGrant
// (Chainer's "you may cast a creature spell from your graveyard this
// turn", Lurrus, Kess, Yawgmoth's Will) was never cast: the driver offered
// grant cards from exile only (#1325) and routed every grant cast to the
// exile zone.

func graveyardGrantGame(t *testing.T) (*gameengine.GameState, *gameengine.Card) {
	t.Helper()
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(1)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	seat := gs.Seats[0]
	for i := 0; i < 5; i++ {
		seat.Library = append(seat.Library, &gameengine.Card{Name: "Library Card", Owner: 0, Types: []string{"sorcery"}})
	}
	spell := &gameengine.Card{
		Name: "Buried Divination", Owner: 0, Types: []string{"sorcery"},
		ManaCostString: "{1}{U}", CMC: 2,
		AST: &gameast.CardAST{Name: "Buried Divination", Abilities: []gameast.Ability{
			&gameast.Static{Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{
				&gameast.Draw{Count: *gameast.NumInt(2), Target: gameast.Filter{Base: "self"}},
			}}, Raw: "draw two cards"},
		}},
	}
	seat.Graveyard = append(seat.Graveyard, spell)
	gameengine.RegisterZoneCastGrant(gs, spell, &gameengine.ZoneCastPermission{
		Zone: gameengine.ZoneGraveyard, Keyword: "cast_from_graveyard", ManaCost: -1,
		RequireController: 0, SourceName: "Test Grant", Duration: "until_end_of_turn", GrantTurn: gs.Turn,
	})
	gameengine.AddMana(gs, seat, "U", 1, "Island")
	gameengine.AddMana(gs, seat, "C", 1, "Wastes")
	return gs, spell
}

func TestGraveyardGrant_CandidateOffered(t *testing.T) {
	gs, spell := graveyardGrantGame(t)
	if !r127Offered(buildCastableList(gs, 0), "Buried Divination") {
		t.Fatal("an affordable card castable from the graveyard under a grant must be offered")
	}
	if !spell.CastingZoneGrant {
		t.Error("the candidate must be marked CastingZoneGrant so the driver routes to CastFromZone")
	}
}

func TestGraveyardGrant_MainPhaseCastsIt(t *testing.T) {
	gs, spell := graveyardGrantGame(t)
	for _, s := range gs.Seats {
		s.Hat = hat.NewYggdrasilHatWithNoise(nil, 0, 0)
	}
	runMainPhase(gs, 0, true)
	// The spell resolves back into the graveyard (the grant has no exile
	// rider), so the draw is the evidence it was cast.
	if len(gs.Seats[0].Hand) != 2 {
		t.Fatalf("hand %d after the main phase, want 2: the graveyard draw-two was not cast", len(gs.Seats[0].Hand))
	}
	_ = spell
}
