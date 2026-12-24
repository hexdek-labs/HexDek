package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// cast_timing_restriction_1291_test.go — #1291. "Cast this spell only
// during combat on an opponent's turn" (Take the Bait) had no consumer, so
// it was cast in its controller's own draw step (tape g45 #1296).

func timingCard(seat int, restriction string) *Card {
	return &Card{Name: "Timing Probe", Owner: seat, Types: []string{"instant"}, CMC: 1,
		AST: &gameast.CardAST{Name: "Timing Probe", Abilities: []gameast.Ability{
			&gameast.Static{Modification: &gameast.Modification{ModKind: "cast_timing_restriction", Args: []interface{}{restriction}}},
		}}}
}

func TestCastTimingRestriction_Evaluated(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(21)), nil)
	c := timingCard(0, "during combat on an opponent's turn")
	set := func(active int, phase, step string) { gs.Active, gs.Phase, gs.Step = active, phase, step }

	set(0, "beginning", "draw")
	if CastTimingRestrictionOK(gs, 0, c) {
		t.Fatal("allowed in its controller's own draw step")
	}
	set(1, "precombat_main", "")
	if CastTimingRestrictionOK(gs, 0, c) {
		t.Fatal("allowed on an opponent's turn outside combat")
	}
	set(0, "combat", "declare_attackers")
	if CastTimingRestrictionOK(gs, 0, c) {
		t.Fatal("allowed during combat on its controller's own turn")
	}
	set(1, "combat", "declare_attackers")
	if !CastTimingRestrictionOK(gs, 0, c) {
		t.Fatal("refused during combat on an opponent's turn")
	}

	blockers := timingCard(0, "during the declare blockers step")
	set(0, "combat", "declare_attackers")
	if CastTimingRestrictionOK(gs, 0, blockers) {
		t.Fatal("declare-blockers spell allowed in declare attackers")
	}
	set(0, "combat", "declare_blockers")
	if !CastTimingRestrictionOK(gs, 0, blockers) {
		t.Fatal("declare-blockers spell refused in declare blockers")
	}
	if !CastTimingRestrictionOK(gs, 0, timingCard(0, "some wording nobody recognises")) {
		t.Fatal("an unrecognised restriction must fail open")
	}
}

func TestCastTimingRestriction_CastSpellRefuses(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(21)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "beginning", "draw"
	c := timingCard(0, "during combat on an opponent's turn")
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
	gs.Seats[0].ManaPool = 5
	EnsureTypedPool(gs.Seats[0])
	err := CastSpell(gs, 0, c, nil)
	if err == nil || !strings.Contains(err.Error(), "cast_timing_restriction") {
		t.Fatalf("CastSpell in its controller's draw step: err=%v, want a cast_timing_restriction refusal", err)
	}
}
