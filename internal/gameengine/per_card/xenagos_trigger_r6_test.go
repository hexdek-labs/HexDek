package per_card

import (
	"testing"
)

// Tape r6 g503: Xenagos, God of Revels' "At the beginning of combat on your
// turn, another target creature you control gains haste and gets +X/+X
// until end of turn, where X is that creature's power" failed every combat
// with devotion_below_seven. Devotion only decides whether Xenagos is a
// creature; the trigger works either way.
func TestXenagos_CombatTriggerIgnoresDevotion(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	xen := addPerm(gs, 0, "Xenagos, God of Revels", "enchantment", "creature", "legendary", "god")
	xen.Card.ManaCostString = "{3}{R}{G}"
	sup := addPerm(gs, 0, "Stitcher's Supplier", "creature", "zombie")
	sup.Card.BasePower, sup.Card.BaseToughness = 2, 2
	xenagosCombatBegin(gs, xen, map[string]interface{}{"active_seat": 0})
	gs.InvalidateCharacteristicsCache()
	if got := gs.PowerOf(sup); got != 4 {
		t.Fatalf("a 2-power creature got +X/+X to %d power, want 4", got)
	}
	if !gs.HasKeywordOf(sup, "haste") {
		t.Fatal("the target didn't gain haste")
	}
}
