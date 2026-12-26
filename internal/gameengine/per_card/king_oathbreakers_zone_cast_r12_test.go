package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r12 g1102 #1257: S3's rebound Distortion Strike (cast from exile)
// targeted King of the Oathbreakers and no trigger fired: only CastSpell
// announced "becomes the target of a spell"; CastFromZone (rebound,
// flashback, cast-from-exile grants) did not.
func TestKingOathbreakersR12_SpellCastFromExileTargetPhasesOut(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(shadowRiftRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Shadow Rift")
	gs := newGame(t, 4)
	gs.Turn, gs.Active = 34, 3
	gs.Phase, gs.Step = "beginning", "upkeep"
	king := stampCreaturePT(addPerm(gs, 0, "King of the Oathbreakers", "legendary", "creature", "spirit", "noble"), 3, 3)
	withText(king, "whenever king of the oathbreakers or another spirit you control becomes the target of a spell, it phases out")
	addLibrary(gs, 3, "A", "B", "C")
	rift := &gameengine.Card{Name: "Shadow Rift", Owner: 3, Types: []string{"instant"}, AST: ast, CMC: 1, Colors: []string{"U"}}
	gs.Seats[3].Exile = append(gs.Seats[3].Exile, rift)
	perm := gameengine.NewFreeCastFromExilePermission(3, "rebound")
	targets := []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: king, Seat: 0}}
	if _, err := gameengine.CastFromZone(gs, 3, rift, gameengine.ZoneExile, perm, targets); err != nil {
		t.Fatalf("cast from exile: %v", err)
	}
	if !king.PhasedOut {
		t.Fatal("King of the Oathbreakers became the target of a spell cast from exile and did not phase out")
	}
}
