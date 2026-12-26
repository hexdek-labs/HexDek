package gameengine

import "testing"

// Questing Role: "Enchanted creature has all the abilities of Questing
// Beast", which include "can't be blocked by creatures with power 2 or
// less". The Role granted vigilance, deathtouch and haste only, so any
// 1/1 could block the enchanted creature.
func TestQuestingRole_PowerTwoOrLessCantBlock(t *testing.T) {
	gs := newTestGame(t, 4)
	bear := addBattlefield(gs, 2, "Bear", 2, 2, "creature")
	roles := CreateRoleToken(gs, 2, "questing", bear, nil)
	if len(roles) == 0 {
		t.Fatal("no Questing Role created")
	}
	gs.InvalidateCharacteristicsCache()

	small := addBattlefield(gs, 0, "Small Blocker", 2, 5, "creature")
	big := addBattlefield(gs, 0, "Big Blocker", 3, 3, "creature")
	if CanBlockCombatKeywords(gs, bear, small) {
		t.Error("a power-2 creature blocked a creature with the Questing Role")
	}
	if !CanBlockCombatKeywords(gs, bear, big) {
		t.Error("a power-3 creature could not block a creature with the Questing Role")
	}
}
