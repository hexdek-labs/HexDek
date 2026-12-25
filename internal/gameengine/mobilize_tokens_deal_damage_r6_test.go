package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r6 g502 #972/#1152: Avenger of the Fallen's mobilize Warriors were
// created tapped and attacking but dealt no combat damage. They enter after
// the attackers list was gathered (the attack trigger resolves later), so
// the damage step never saw them.
func TestMobilize_WarriorsDealCombatDamage(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	ast := &gameast.CardAST{Name: "Mobilizer", Abilities: []gameast.Ability{
		&gameast.Keyword{Name: "mobilize", Args: []interface{}{2}, Raw: "mobilize 2"},
	}}
	addBattlefieldWithAST(gs, 0, "Mobilizer", 3, 3, ast, "creature")
	life := gs.Seats[1].Life
	CombatPhase(gs)
	warriors := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p != nil && p.IsToken() && cardHasType(p.Card, "warrior") {
			warriors++
		}
	}
	if warriors != 2 {
		t.Fatalf("%d Warrior tokens, want 2 (mobilize 2)", warriors)
	}
	if got := life - gs.Seats[1].Life; got != 5 {
		t.Fatalf("defender lost %d life, want 5 (3 from the Mobilizer + 1 from each Warrior)", got)
	}
}
