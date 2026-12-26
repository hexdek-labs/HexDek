package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r9 g802 #1350: Ardenn's beginning-of-combat trigger chose the
// phased-out Lyse Hext and attached Swiftfoot Boots to her. A phased-out
// permanent can't be targeted.
func TestArdennR9_SkipsPhasedOutCreature(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 2, "combat", "beginning_of_combat"
	addPerm(gs, 2, "Ardenn, Intrepid Archaeologist", "legendary", "creature")
	lyse := addPerm(gs, 2, "Lyse Hext", "legendary", "creature")
	lyse.Card.BasePower, lyse.Card.BaseToughness = 5, 5
	lyse.PhasedOut = true
	bear := addPerm(gs, 2, "Grizzly Bears", "creature")
	bear.Card.BasePower, bear.Card.BaseToughness = 2, 2
	boots := addPerm(gs, 2, "Swiftfoot Boots", "artifact", "equipment")

	gameengine.FireCardTrigger(gs, "combat_begin", map[string]interface{}{"active_seat": 2})
	gameengine.DrainStack(gs)

	if boots.AttachedTo == lyse {
		t.Fatal("Ardenn attached Swiftfoot Boots to the phased-out Lyse Hext")
	}
	if boots.AttachedTo != bear {
		t.Fatalf("Boots attached to %v, want Grizzly Bears", boots.AttachedTo)
	}
}
