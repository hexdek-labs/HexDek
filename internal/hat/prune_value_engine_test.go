package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// A value engine or combo piece skipped the profitability prune, so
// Esper Sentinel (a 1/1 whose value is staying on the battlefield) attacked
// into Derevi (2/3) and died for nothing (MAS full games same-087 turn 40,
// bad_attack). Sibling off the benchmark: Thassa's Oracle as a combo piece.
// Four seats, two of them already out.
func pruneEngineGame(t *testing.T, name string, p, tg int) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	gs := newTestGame(t, 4)
	gs.Active, gs.Phase, gs.Step, gs.Turn = 1, "combat", "declare_attackers", 40
	gs.Seats[0].Life, gs.Seats[1].Life = 28, 23
	gs.Seats[2].Lost, gs.Seats[3].Lost = true, true
	mk := func(seat int, name string, p, tg int, tapped bool) *gameengine.Permanent {
		perm := &gameengine.Permanent{Card: &gameengine.Card{Name: name, Owner: seat, Types: []string{"creature"}, BasePower: p, BaseToughness: tg},
			Controller: seat, Owner: seat, Tapped: tapped, Flags: map[string]int{}, Counters: map[string]int{}}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, perm)
		return perm
	}
	mk(0, "Birds of Paradise", 0, 1, false)
	mk(0, "Derevi, Empyrial Tactician", 2, 3, false)
	mk(0, "Wan Shi Tong, Librarian", 4, 4, false)
	return gs, mk(1, name, p, tg, false)
}

func TestPruneValueEngine_EsperSentinelStaysHome(t *testing.T) {
	gs, s := pruneEngineGame(t, "Esper Sentinel", 1, 1)
	h := NewYggdrasilHatWithNoise(&StrategyProfile{ValueEngineKeys: []string{"Esper Sentinel"}}, 50, 0)
	if got := h.ChooseAttackers(gs, 1, []*gameengine.Permanent{s}); len(got) != 0 {
		t.Fatal("Esper Sentinel would die to a block for nothing; it does not attack")
	}
}

func TestPruneValueEngine_ComboPieceStaysHome(t *testing.T) {
	gs, o := pruneEngineGame(t, "Thassa's Oracle", 1, 3)
	h := NewYggdrasilHatWithNoise(&StrategyProfile{ComboPieces: []ComboPlan{{Pieces: []string{"Thassa's Oracle", "Demonic Consultation"}}}}, 50, 0)
	if got := h.ChooseAttackers(gs, 1, []*gameengine.Permanent{o}); len(got) != 0 {
		t.Fatal("Thassa's Oracle would die to a block for nothing; it does not attack")
	}
}
