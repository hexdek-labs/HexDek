package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape g7 #187-#191: Cyclonic Rift cast for {1}{U} on turn 15 resolved as
// an overload ("mode=overload") because the handler treated any cast
// without CostMeta after turn 3 as overloaded. Paying {1}{U} returns ONE
// nonland permanent.
func TestCyclonicRift_NormalCastAfterTurn3_BouncesOne(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn = 15
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	addPerm(gs, 1, "Sol Ring", "artifact")
	addPerm(gs, 1, "Glorious Anthem", "enchantment")
	rift := &gameengine.Card{
		Name: "Cyclonic Rift", Owner: 0, Types: []string{"instant"}, CMC: 2, ManaCostString: "{1}{U}",
		AST: &gameast.CardAST{Name: "Cyclonic Rift", Abilities: []gameast.Ability{
			&gameast.Static{Modification: &gameast.Modification{ModKind: "typed_spell_effect",
				Args: []interface{}{&gameast.Bounce{
					Target: gameast.Filter{Base: "permanent", Quantifier: "one", Targeted: true, Extra: []string{"non-land"}},
					To:     "owners_hand",
				}}}},
			&gameast.Keyword{Name: "overload", Args: []interface{}{"{6}{u}"}},
		}},
	}
	gs.Seats[0].Hand = []*gameengine.Card{rift}
	gameengine.AddMana(gs, gs.Seats[0], "U", 2, "Island")

	if err := gameengine.CastSpell(gs, 0, rift, nil); err != nil {
		t.Fatalf("cast failed: %v", err)
	}
	gameengine.DrainStack(gs)
	if n := len(gs.Seats[1].Battlefield); n != 1 {
		t.Fatalf("opponent has %d permanents after a {1}{U} Rift, want 1 (one bounced)", n)
	}
}
