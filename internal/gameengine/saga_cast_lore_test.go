package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// CR 714.3a — a Saga enters with a lore counter, so chapter I triggers as
// it enters. The cast path skipped this: a cast Saga sat at 0 lore until
// its controller's next precombat main phase (tape r2 g104: Summon: Titan
// cast T15, chapter I at T19).
func TestSaga_CastSagaEntersWithLoreAndFiresChapterI(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(3)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	seat := gs.Seats[0]
	seat.Life = 20
	saga := &Card{
		Name: "Probe Cast Saga", Owner: 0, Types: []string{"enchantment", "saga"},
		CMC: 2, ManaCostString: "{1}{W}",
		AST: &gameast.CardAST{Name: "Probe Cast Saga", Abilities: []gameast.Ability{
			saChapter("I", &gameast.GainLife{Amount: gameast.NumberOrRef{IsInt: true, Int: 3}, Target: gameast.Filter{Base: "controller"}}),
			saChapter("II", &gameast.GainLife{Amount: gameast.NumberOrRef{IsInt: true, Int: 5}, Target: gameast.Filter{Base: "controller"}}),
			saChapter("III", &gameast.GainLife{Amount: gameast.NumberOrRef{IsInt: true, Int: 7}, Target: gameast.Filter{Base: "controller"}}),
		}},
	}
	seat.Hand = []*Card{saga}
	AddMana(gs, seat, "W", 1, "Plains")
	AddMana(gs, seat, "W", 1, "Plains")
	if err := CastSpell(gs, 0, saga, nil); err != nil {
		t.Fatalf("cast failed: %v", err)
	}
	DrainStack(gs)
	var perm *Permanent
	for _, p := range seat.Battlefield {
		if p.Card == saga {
			perm = p
		}
	}
	if perm == nil {
		t.Fatal("saga did not enter")
	}
	if perm.Counters["lore"] != 1 {
		t.Fatalf("cast saga has %d lore counters, want 1", perm.Counters["lore"])
	}
	if seat.Life != 23 {
		t.Fatalf("chapter I did not fire on entry: life %d, want 23", seat.Life)
	}
}
