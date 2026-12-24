package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r2 g102 #39-#41 / g103 #1660: Urza's Saga entered with TWO lore
// counters (the per-card ETB hook added one on top of the engine's CR
// 714.3a entering counter), so chapter II fired the turn it was played and
// made a 0/0 Construct that died at once.
func TestUrzasSaga_EntersAtChapterOne(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	p := addPerm(gs, 0, "Urza's Saga", "enchantment", "land", "urza's", "saga")
	p.Card.AST = &gameast.CardAST{Name: "Urza's Saga", Abilities: []gameast.Ability{
		&gameast.Static{Raw: "<per-card:urzas_saga>", Modification: &gameast.Modification{ModKind: "custom"}},
	}}
	gameengine.FirePermanentETBTriggers(gs, p)
	gameengine.DrainStack(gs)
	if got := p.Counters["lore"]; got != 1 {
		t.Fatalf("Urza's Saga entered with %d lore counters, want 1", got)
	}
	for _, q := range gs.Seats[0].Battlefield {
		if q.IsToken() {
			t.Fatalf("chapter II ran on entry: made %s", q.Card.DisplayName())
		}
	}
}
