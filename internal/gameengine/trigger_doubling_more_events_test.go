package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// More event-based trigger doublers (trigger_doubling.go):
//   Felix Five-Boots       "If a creature you control dealing combat damage
//                           to a player causes a triggered ability ..."
//   Dr. Beverly Crusher    "If you gaining life causes ..."
//   Krang, the All-Powerful "If a player drawing a card causes ..."
// All three printed statics nothing read.

const (
	felixRaw   = "if a creature you control dealing combat damage to a player causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time"
	crusherRaw = "if you gaining life causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time"
	krangRaw   = "if a player drawing a card causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time"
)

func TestFelixFiveBoots_DoublesCombatDamageToPlayerTriggers(t *testing.T) {
	for _, tc := range []struct {
		name   string
		active int
		event  string
		raw    string
		want   int
	}{
		{"own creature hits a player", 1, "combat_damage_player", "whenever this creature deals combat damage to a player, draw a card", 2},
		{"damage to a creature is not doubled", 1, "combat_damage_creature", "whenever this creature deals combat damage to a creature, draw a card", 1},
		{"an attack trigger is not doubled", 1, "attack", "whenever this creature attacks, draw a card", 1},
		{"an opponent's creature hitting a player", 3, "combat_damage_player", "whenever a creature deals combat damage to a player, draw a card", 1},
	} {
		gs := newTestGame(t, 4)
		gs.Turn, gs.Active = 5, tc.active
		felix := addBattlefield(gs, 1, "Felix Five-Boots", 3, 4, "legendary", "creature")
		withDoublerStatic(felix, felixRaw)
		watcher := addBattlefield(gs, 1, "Watcher", 1, 1, "creature")
		n0 := len(gs.EventLog)
		PushTriggeredAbilityNode(gs, watcher, drawTrig(tc.event, tc.raw))
		if got := triggerFormations(gs, n0, "Watcher"); got != tc.want {
			t.Errorf("%s: %d formation(s), want %d", tc.name, got, tc.want)
		}
	}
}

func TestDrBeverlyCrusher_DoublesYourLifeGainTriggers(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 2
	crusher := addBattlefield(gs, 1, "Dr. Beverly Crusher", 2, 3, "legendary", "creature")
	withDoublerStatic(crusher, crusherRaw)
	addBattlefieldWithAST(gs, 1, "Watcher", 1, 1, &gameast.CardAST{Name: "Watcher", Abilities: []gameast.Ability{
		drawTrig("life_gained", "whenever you gain life, draw a card")}}, "creature")
	addBattlefieldWithAST(gs, 1, "Opp Watcher", 1, 1, &gameast.CardAST{Name: "Opp Watcher", Abilities: []gameast.Ability{
		drawTrig("life_gained", "whenever an opponent gains life, draw a card")}}, "creature")

	n0 := len(gs.EventLog)
	GainLife(gs, 1, 3, "test")
	if got := triggerFormations(gs, n0, "Watcher"); got != 2 {
		t.Errorf("you gaining life: \"whenever you gain life\" formed %d time(s), want 2", got)
	}

	n0 = len(gs.EventLog)
	GainLife(gs, 3, 3, "test")
	if got := triggerFormations(gs, n0, "Opp Watcher"); got != 1 {
		t.Errorf("an opponent gaining life is not \"you gaining life\": %d formation(s), want 1", got)
	}
}

func TestKrangAllPowerful_DoublesDrawTriggers(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 2
	krang := addBattlefield(gs, 1, "Krang, the All-Powerful", 4, 4, "legendary", "creature")
	withDoublerStatic(krang, krangRaw)
	watcher := addBattlefield(gs, 1, "Watcher", 1, 1, "creature")
	n0 := len(gs.EventLog)
	PushTriggeredAbilityNode(gs, watcher, drawTrig("card_drawn", "whenever an opponent draws a card, you gain 1 life"))
	if got := triggerFormations(gs, n0, "Watcher"); got != 2 {
		t.Errorf("a draw trigger formed %d time(s) under Krang, want 2", got)
	}
}
