package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r13 g1202 / r14 g1302: King of the Oathbreakers' "becomes the
// target of a spell" ability went on the stack (and resolved doing
// nothing) when a spell targeted a permanent that is not King or a Spirit
// its controller controls: S2's Battlemage's Bracers, S1's Queen Marchesa,
// S3's Lyse Hext. It triggers only for King or another Spirit you control.
func TestKingOathbreakersR13_NoTriggerForNonSpiritTargets(t *testing.T) {
	cases := []struct {
		name      string
		ownerSeat int
		types     []string
		wantFires bool
	}{
		{"opponent's non-Spirit creature", 2, []string{"creature", "human", "noble"}, false},
		{"opponent's Spirit", 3, []string{"creature", "spirit"}, false},
		{"your own non-Spirit creature", 0, []string{"creature", "human"}, false},
		{"your own Spirit", 0, []string{"creature", "spirit"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gs := newGame(t, 4)
			gs.Turn, gs.Active, gs.Phase, gs.Step = 26, 1, "main", "precombat_main"
			king := addPerm(gs, 0, kingOathbreakersName, "legendary", "creature", "spirit", "noble")
			king.Card.BasePower, king.Card.BaseToughness = 3, 3
			king.Card.AST = &gameast.CardAST{Name: kingOathbreakersName, Abilities: []gameast.Ability{
				&gameast.Static{Raw: "<long-tail:king_of_the_oathbreakers>", Modification: &gameast.Modification{ModKind: "custom", Args: []interface{}{"king_of_the_oathbreakers"}}},
			}}
			victim := addPerm(gs, tc.ownerSeat, "Target Dummy", tc.types...)
			victim.Card.BasePower, victim.Card.BaseToughness = 2, 2

			mortify := &gameengine.Card{Name: "Mortify", Owner: 1, Types: []string{"instant"}, CMC: 3, ManaCostString: "{1}{W}{B}",
				AST: &gameast.CardAST{Name: "Mortify", Abilities: []gameast.Ability{
					&gameast.Static{Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{
						&gameast.Destroy{Target: gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true}},
					}}, Raw: "destroy target creature or enchantment"},
				}}}
			gs.Seats[1].Hand = append(gs.Seats[1].Hand, mortify)
			gameengine.AddMana(gs, gs.Seats[1], "W", 1, "probe")
			gameengine.AddMana(gs, gs.Seats[1], "B", 2, "probe")
			if err := gameengine.CastSpell(gs, 1, mortify, []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: victim, Seat: tc.ownerSeat}}); err != nil {
				t.Fatalf("cast: %v", err)
			}
			gameengine.DrainStack(gs)
			kingTriggers := 0
			for _, ev := range gs.EventLog {
				if ev.Kind == "triggered_ability" && ev.Source == kingOathbreakersName {
					kingTriggers++
				}
			}
			if tc.wantFires && kingTriggers != 1 {
				t.Fatalf("King put %d triggers on the stack, want 1 (its own Spirit was targeted)", kingTriggers)
			}
			if !tc.wantFires && kingTriggers != 0 {
				t.Fatalf("King put %d triggers on the stack for a target that is not King or a Spirit its controller controls", kingTriggers)
			}
		})
	}
}
