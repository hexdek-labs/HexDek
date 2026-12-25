package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r8 g702: Mortify targeted Vanguard of the Restless (a Spirit) with
// King of the Oathbreakers out; Vanguard was destroyed instead of phasing
// out. The King exports as a <long-tail> placeholder.
func TestKingOfTheOathbreakersR8_TargetedSpiritPhasesOut(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 3, 1, "main", "precombat_main"
	king := addPerm(gs, 0, kingOathbreakersName, "legendary", "creature", "spirit", "noble")
	king.Card.BaseToughness = 3
	king.Card.AST = &gameast.CardAST{Name: kingOathbreakersName, Abilities: []gameast.Ability{
		&gameast.Static{Raw: "<long-tail:king_of_the_oathbreakers>", Modification: &gameast.Modification{ModKind: "custom"}},
	}}
	vanguard := addPerm(gs, 0, "Vanguard of the Restless", "creature", "spirit", "soldier")
	vanguard.Card.BasePower, vanguard.Card.BaseToughness = 2, 2

	mortify := &gameengine.Card{Name: "Mortify", Owner: 1, Types: []string{"instant"}, CMC: 3, ManaCostString: "{1}{W}{B}",
		AST: &gameast.CardAST{Name: "Mortify", Abilities: []gameast.Ability{
			&gameast.Static{Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{
				&gameast.Destroy{Target: gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true}},
			}}, Raw: "destroy target creature or enchantment"},
		}}}
	gs.Seats[1].Hand = append(gs.Seats[1].Hand, mortify)
	gameengine.AddMana(gs, gs.Seats[1], "W", 1, "probe")
	gameengine.AddMana(gs, gs.Seats[1], "B", 2, "probe")
	if err := gameengine.CastSpell(gs, 1, mortify, []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: vanguard, Seat: 0}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	gameengine.DrainStack(gs)
	alive := false
	for _, p := range gs.Seats[0].Battlefield {
		if p == vanguard {
			alive = true
		}
	}
	if !alive || !vanguard.PhasedOut {
		t.Fatalf("Vanguard alive=%v phasedOut=%v; it should phase out and survive Mortify", alive, vanguard.PhasedOut)
	}
	gameengine.PhaseIn(gs, vanguard)
	gameengine.DrainStack(gs)
	spirits := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() && cardIsSpiritToken(p.Card) && p.Tapped {
			spirits++
		}
	}
	if spirits != 1 {
		t.Fatalf("phasing in made %d tapped Spirit tokens, want 1", spirits)
	}
}

func cardIsSpiritToken(c *gameengine.Card) bool {
	for _, ty := range c.Types {
		if ty == "spirit" {
			return true
		}
	}
	return false
}
