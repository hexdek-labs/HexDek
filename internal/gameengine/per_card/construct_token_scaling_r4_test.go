package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r4 (g304 #751-771, g305 #1530-1541): Urza, Lord High Artificer's
// 0/0 Construct ("This creature gets +1/+1 for each artifact you
// control") died at once with three artifacts out; the Saga Construct
// fought as a 1/1 because its size was a snapshot.

func constructTokens(gs *gameengine.GameState, seat int) []*gameengine.Permanent {
	var out []*gameengine.Permanent
	for _, p := range gs.Seats[seat].Battlefield {
		if p.IsToken() && cardHasType(p.Card, "construct") {
			out = append(out, p)
		}
	}
	return out
}

func TestConstructToken_UrzaLordHighArtificerScalesLive(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	addPerm(gs, 0, "Sol Ring", "artifact")
	addPerm(gs, 0, "Arcane Signet", "artifact")
	urza := addPerm(gs, 0, "Urza, Lord High Artificer", "legendary", "creature", "human", "artificer")
	urza.Card.BasePower, urza.Card.BaseToughness = 1, 4
	gameengine.FirePermanentETBTriggers(gs, urza)
	gameengine.DrainStack(gs)
	gameengine.StateBasedActions(gs)

	toks := constructTokens(gs, 0)
	if len(toks) != 1 {
		t.Fatalf("%d Construct tokens on the battlefield after Urza's ETB and SBAs, want 1 (it died as a 0/0)", len(toks))
	}
	tok := toks[0]
	// Sol Ring, Arcane Signet and the Construct itself.
	if p, th := gs.PowerOf(tok), gs.ToughnessOf(tok); p != 3 || th != 3 {
		t.Fatalf("Construct is %d/%d with 3 artifacts, want 3/3", p, th)
	}
	addPerm(gs, 0, "Mind Stone", "artifact")
	gs.InvalidateCharacteristicsCache()
	if p := gs.PowerOf(tok); p != 4 {
		t.Fatalf("Construct power %d after a 4th artifact entered, want 4", p)
	}
}

func TestConstructToken_UrzasSagaChapterTwoScalesLive(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	// Chapter II grants "{2}, {T}: create a Construct" (tape r7: it used
	// to mint the token directly); activate the granted ability.
	saga := urzasSagaPerm(t, gs)
	saga.Counters["lore"] = 2
	urzasSagaLore(gs, saga, map[string]interface{}{})
	gameengine.DrainStack(gs)
	gameengine.AddMana(gs, gs.Seats[0], "C", 2, "probe")
	if err := gameengine.ActivateAbility(gs, 0, saga, 1, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gameengine.DrainStack(gs)
	gameengine.StateBasedActions(gs)
	toks := constructTokens(gs, 0)
	if len(toks) != 1 {
		t.Fatalf("%d Construct tokens after chapter II, want 1", len(toks))
	}
	if p := gs.PowerOf(toks[0]); p != 1 {
		t.Fatalf("Construct power %d with only itself as an artifact, want 1", p)
	}
	addPerm(gs, 0, "Sol Ring", "artifact")
	addPerm(gs, 0, "Mana Vault", "artifact")
	gs.InvalidateCharacteristicsCache()
	if p := gs.PowerOf(toks[0]); p != 3 {
		t.Fatalf("Construct power %d after two more artifacts, want 3 (it was a snapshot)", p)
	}
}
