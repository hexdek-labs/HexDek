package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r8 g702: seat 3 put Curiosity ("Whenever enchanted creature deals
// damage to an opponent, you may draw a card") on seat 0's creature; that
// creature hit seat 3 and seat 3 drew. Seat 3 isn't its own opponent.
func TestCuriosity_OnlyDamageToAnOpponentOfItsController(t *testing.T) {
	gs := newTestGame(t, 3)
	gs.Turn, gs.Active, gs.Phase = 3, 0, "combat"
	guardian := addBattlefield(gs, 0, "Guardian of Faith", 2, 2, "creature")
	cur := addBattlefield(gs, 1, "Curiosity", 0, 0, "enchantment", "aura")
	cur.AttachedTo = guardian
	cur.Card.AST = &gameast.CardAST{Name: "Curiosity", Abilities: []gameast.Ability{
		&gameast.Keyword{Name: "enchant creature", Raw: "enchant creature"},
		&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "deals_damage"},
			Effect: &gameast.Optional_{Body: &gameast.Draw{Count: *gameast.NumInt(1),
				Target: gameast.Filter{Base: "self"}}},
			Raw: "whenever enchanted creature deals damage to an opponent, you may draw a card",
		},
	}}
	fires := func() int {
		n := 0
		for _, ev := range gs.EventLog {
			if ev.Kind == "trigger_fires" && ev.Source == "Curiosity" {
				n++
			}
		}
		return n
	}
	fireAttachedDealerTriggers(gs, guardian, 2, "player", 1, nil, true)
	if n := fires(); n != 0 {
		t.Fatalf("Curiosity triggered %d time(s) when the creature damaged Curiosity's own controller", n)
	}
	fireAttachedDealerTriggers(gs, guardian, 2, "player", 2, nil, true)
	if n := fires(); n != 1 {
		t.Fatalf("Curiosity triggered %d time(s) for damage to its controller's opponent, want 1", n)
	}
}
