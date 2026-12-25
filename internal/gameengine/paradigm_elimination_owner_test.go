package gameengine

// Prod invariant (20 hits since 2026-12-16, 1-3/day):
//
//	ZoneConservation: InstanceID "h0OG..." (Improvisation Capstone)
//	present in zone "paradigm_exile" but not in (Minted - Ceased)
//
// gs.ParadigmExile is keyed by the seat that RESOLVED the paradigm spell
// (the player who gets the free copies), while the card itself sits in
// its OWNER's exile. When a player casts an opponent's paradigm spell the
// two differ. HandleSeatElimination only dropped the leaver's own bucket:
//   - the owner leaving ceased the card but left it in the caster's
//     bucket (stale-ceased; the prod message: present only in
//     "paradigm_exile");
//   - the caster leaving ceased every card in its bucket, including a
//     surviving opponent's card still sitting in that opponent's exile.

import (
	"math/rand"
	"testing"
)

func paradigmElimGame(t *testing.T) (*GameState, *Card) {
	t.Helper()
	gs := NewGameState(3, rand.New(rand.NewSource(7)), nil)
	capstone := &Card{Name: "Improvisation Capstone", Owner: 0, Types: []string{"sorcery"}, CMC: 4}
	MintOGInstanceID(gs, capstone)
	if capstone.InstanceID == "" {
		t.Fatal("fixture: no InstanceID minted")
	}
	// Seat 1 resolved seat 0's paradigm spell: the card is in its owner's
	// exile, the paradigm registration is under seat 1.
	gs.Seats[0].Exile = append(gs.Seats[0].Exile, capstone)
	RegisterParadigmExile(gs, 1, capstone)
	if err, ok := ZoneConservationStrict(gs); !ok || err != nil {
		t.Fatalf("fixture census not clean: ok=%v err=%v", ok, err)
	}
	return gs, capstone
}

func TestParadigmExile_OwnerEliminated_DropsEntryFromCastersBucket(t *testing.T) {
	gs, capstone := paradigmElimGame(t)
	HandleSeatElimination(gs, 0)
	for _, c := range gs.ParadigmExile[1] {
		if c == capstone {
			t.Error("eliminated owner's card is still registered in another seat's paradigm pool")
		}
	}
	if err, ok := ZoneConservationStrict(gs); !ok || err != nil {
		t.Errorf("census after the owner leaves: ok=%v err=%v", ok, err)
	}
}

// The paradigm copy is cast by the player who resolved the spell, from
// the exile the card actually sits in: its owner's.
func TestParadigmExile_CopyCastFromOwnersExileForOtherCaster(t *testing.T) {
	gs, _ := paradigmElimGame(t)
	gs.Active = 1
	ResolveParadigmCopies(gs, 1)
	saw := false
	for _, ev := range gs.EventLog {
		if ev.Kind == "paradigm_copy_cast" && ev.Seat == 1 {
			saw = true
		}
	}
	if !saw {
		t.Error("seat 1 got no paradigm copy of the spell it resolved (card is in its owner's exile)")
	}
}

func TestParadigmExile_CasterEliminated_DoesNotCeaseSurvivingOwnersCard(t *testing.T) {
	gs, capstone := paradigmElimGame(t)
	HandleSeatElimination(gs, 1)
	if _, ceased := gs.CeasedInstanceIDs[capstone.InstanceID]; ceased {
		t.Error("the caster leaving ceased a card owned by a surviving player (still in its owner's exile)")
	}
	if err, ok := ZoneConservationStrict(gs); !ok || err != nil {
		t.Errorf("census after the caster leaves: ok=%v err=%v", ok, err)
	}
}
