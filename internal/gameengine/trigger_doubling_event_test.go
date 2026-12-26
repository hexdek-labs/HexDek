package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Event-based trigger doublers outside ETB (trigger_doubling.go): Teysa
// Karlov / Drivnod ("If a creature dying causes a triggered ability of a
// permanent you control to trigger, that ability triggers an additional
// time"), Isshin ("a creature attacking") and Wulfgar ("a creature you
// control attacking"). Teysa and Drivnod only set seat flags nothing
// read; Isshin pushed a phantom trigger on every attack.

func withDoublerStatic(p *Permanent, raw string) {
	p.Card.AST = &gameast.CardAST{Name: p.Card.Name, Abilities: []gameast.Ability{
		&gameast.Static{Raw: raw, Modification: &gameast.Modification{ModKind: "if_intervening_tail"}},
	}}
}

const (
	teysaRaw   = "if a creature dying causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time"
	isshinRaw  = "if a creature attacking causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time"
	wulfgarRaw = "if a creature you control attacking causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time"
)

func drawTrig(event, raw string) *gameast.Triggered {
	return &gameast.Triggered{
		Trigger: gameast.Trigger{Event: event},
		Effect:  &gameast.Draw{Count: *gameast.NumInt(1), Target: gameast.Filter{Base: "self"}},
		Raw:     raw,
	}
}

func TestTeysa_DoublesDeathTriggersOnly(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 1
	teysa := addBattlefield(gs, 1, "Teysa Karlov", 2, 4, "legendary", "creature")
	withDoublerStatic(teysa, teysaRaw)
	blood := addBattlefield(gs, 1, "Blood Artist", 0, 1, "creature", "vampire")

	dies := drawTrig("die", "whenever blood artist or another creature dies, target player loses 1 life and you gain 1 life")
	n0 := len(gs.EventLog)
	PushTriggeredAbilityNode(gs, blood, dies)
	if got := triggerFormations(gs, n0, "Blood Artist"); got != 2 {
		t.Fatalf("a death trigger formed %d time(s) under Teysa, want 2", got)
	}

	attack := drawTrig("attack", "whenever this creature attacks, draw a card")
	n0 = len(gs.EventLog)
	PushTriggeredAbilityNode(gs, blood, attack)
	if got := triggerFormations(gs, n0, "Blood Artist"); got != 1 {
		t.Fatalf("an attack trigger formed %d time(s) under Teysa, want 1", got)
	}

	// An opponent's Teysa does nothing for this player's triggers.
	gs2 := newTestGame(t, 4)
	oppTeysa := addBattlefield(gs2, 2, "Teysa Karlov", 2, 4, "legendary", "creature")
	withDoublerStatic(oppTeysa, teysaRaw)
	b2 := addBattlefield(gs2, 1, "Blood Artist", 0, 1, "creature", "vampire")
	n0 = len(gs2.EventLog)
	PushTriggeredAbilityNode(gs2, b2, dies)
	if got := triggerFormations(gs2, n0, "Blood Artist"); got != 1 {
		t.Fatalf("an opponent's Teysa doubled a trigger (%d formations), want 1", got)
	}
}

func TestIsshin_DoublesAttackTriggers(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 3 // an opponent attacks
	isshin := addBattlefield(gs, 1, "Isshin, Two Heavens as One", 3, 4, "legendary", "creature")
	withDoublerStatic(isshin, isshinRaw)
	watcher := addBattlefield(gs, 1, "Watcher", 1, 1, "creature")
	trig := drawTrig("attack", "whenever a creature attacks you, draw a card")
	n0 := len(gs.EventLog)
	PushTriggeredAbilityNode(gs, watcher, trig)
	if got := triggerFormations(gs, n0, "Watcher"); got != 2 {
		t.Fatalf("an attack trigger formed %d time(s) under Isshin, want 2", got)
	}
}

func TestWulfgar_OnlyItsControllersAttacks(t *testing.T) {
	for _, tc := range []struct {
		active int
		want   int
	}{{1, 2}, {3, 1}} {
		gs := newTestGame(t, 4)
		gs.Turn, gs.Active = 5, tc.active
		wulfgar := addBattlefield(gs, 1, "Wulfgar of Icewind Dale", 4, 4, "legendary", "creature")
		withDoublerStatic(wulfgar, wulfgarRaw)
		watcher := addBattlefield(gs, 1, "Watcher", 1, 1, "creature")
		trig := drawTrig("attack", "whenever a creature attacks, draw a card")
		n0 := len(gs.EventLog)
		PushTriggeredAbilityNode(gs, watcher, trig)
		if got := triggerFormations(gs, n0, "Watcher"); got != tc.want {
			t.Errorf("active seat %d: %d formation(s), want %d", tc.active, got, tc.want)
		}
	}
}
