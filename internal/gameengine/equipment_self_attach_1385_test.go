package gameengine

import "testing"

// #1385 — an Equipment attached to itself (CR 301.5c: "An Equipment can't
// equip itself") is an illegal attachment; the §704.5n state-based action
// now unattaches it, whatever path put it there.
func TestSBA_EquipmentAttachedToItselfUnattaches(t *testing.T) {
	gs := newFixtureGame(t)
	sash := addBattlefield(gs, 0, "Lion Sash", 1, 1, "artifact", "creature", "equipment", "cat")
	sash.AttachedTo = sash
	StateBasedActions(gs)
	if sash.AttachedTo != nil {
		t.Fatalf("Lion Sash is still attached to itself after SBAs")
	}
	if !permanentOnBattlefield(gs, sash) {
		t.Errorf("Lion Sash left the battlefield; an unattached Equipment stays")
	}
}
