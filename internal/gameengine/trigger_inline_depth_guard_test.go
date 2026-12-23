package gameengine

import (
	"slices"
	"testing"
)

func TestPerCardTriggersWaitForResolutionAndStackInAPNAPOrder(t *testing.T) {
	gs := newTestGameState(4)
	gs.Active = 0
	gs.Phase = "precombat_main"
	source := func(name string, seat int) *Permanent {
		perm := &Permanent{
			Card:       &Card{Name: name, Types: []string{"enchantment"}, Owner: seat},
			Controller: seat,
			Owner:      seat,
			Counters:   map[string]int{},
			Flags:      map[string]int{},
		}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, perm)
		return perm
	}
	parent := source("Parent", 0)
	active := source("Active", 0)
	opponent := source("Opponent", 1)
	nested := source("Nested", 1)

	var order []string
	record := func(gs *GameState, perm *Permanent, ctx map[string]interface{}) {
		order = append(order, perm.Card.Name)
	}
	PushPerCardTrigger(gs, parent, func(gs *GameState, _ *Permanent, _ map[string]interface{}) {
		PushPerCardTrigger(gs, opponent, func(gs *GameState, perm *Permanent, ctx map[string]interface{}) {
			record(gs, perm, ctx)
			PushPerCardTrigger(gs, nested, record, nil)
		}, nil)
		ctx := map[string]interface{}{"value": "at trigger time"}
		PushPerCardTrigger(gs, active, func(gs *GameState, perm *Permanent, ctx map[string]interface{}) {
			record(gs, perm, ctx)
			if ctx["value"] != "at trigger time" {
				t.Errorf("queued trigger context changed: %v", ctx)
			}
		}, ctx)
		ctx["value"] = "after trigger time"
		if len(gs.Stack) != 0 || len(order) != 0 {
			t.Errorf("triggers reached the stack or resolved during parent: %v", order)
		}
		order = append(order, "parent finished")
	}, nil)
	if want := []string{"parent finished", "Opponent", "Nested", "Active"}; !slices.Equal(order, want) {
		t.Errorf("resolution order = %v, want %v", order, want)
	}
	if len(gs.pendingTriggers) != 0 || len(gs.Stack) != 0 {
		t.Error("trigger cascade left pending triggers or stack items")
	}
}

func TestPerCardDeferredTriggerLoopEndsWithoutRecursiveResolution(t *testing.T) {
	gs := newTestGameState(4)
	gs.Active = 0
	gs.Phase = "precombat_main"
	const fireCap = 40
	gs.Flags["_rollout_trigger_cap"] = fireCap

	perm := &Permanent{
		Card:     &Card{Name: "Synthetic Loop", Types: []string{"enchantment"}},
		Counters: map[string]int{},
		Flags:    map[string]int{},
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, perm)

	fires := 0
	running := false
	var loop func(*GameState, *Permanent, map[string]interface{})
	loop = func(gs *GameState, perm *Permanent, _ map[string]interface{}) {
		if running {
			t.Fatal("per-card handler resolved recursively")
		}
		running = true
		defer func() { running = false }()
		fires++
		PushPerCardTrigger(gs, perm, loop, nil)
	}

	PushPerCardTrigger(gs, perm, loop, nil)

	if fires != fireCap || gs.Flags["game_draw"] != 1 || gs.Flags["ended"] != 1 {
		t.Errorf("fires = %d, game_draw = %d, ended = %d, want %d/1/1",
			fires, gs.Flags["game_draw"], gs.Flags["ended"], fireCap)
	}
	if len(gs.Stack) != 0 || len(gs.pendingTriggers) != 0 {
		t.Error("trigger loop left pending triggers or stack items")
	}
	if gs.Flags["_percard_inline_depth"] != 0 || gs.Flags["_draining_pending_triggers"] != 0 {
		t.Error("trigger loop left active resolution guards")
	}
}

// TestPerCardInlineDepthGuardDoesNotAffectSequentialTriggers verifies the
// guard counts NESTED frames only: many sequential (sibling) per-card
// triggers at the same depth — the normal fireTrigger handler-loop shape —
// must all resolve without tripping the cap.
func TestPerCardInlineDepthGuardDoesNotAffectSequentialTriggers(t *testing.T) {
	gs := newTestGameState(4)
	gs.Active = 0
	gs.Phase = "precombat_main"

	card := &Card{
		Name: "Sequential Trigger Source", Types: []string{"creature"},
		CMC: 2, Owner: 0, BasePower: 1, BaseToughness: 1,
	}
	perm := &Permanent{
		Card: card, Controller: 0, Owner: 0,
		Counters: map[string]int{}, Flags: map[string]int{},
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, perm)

	fired := 0
	handler := func(gs *GameState, p *Permanent, ctx map[string]interface{}) {
		fired++
	}
	// 4x the depth cap, sequentially — well within the per-turn count cap.
	n := 4 * maxPerCardInlineResolveDepth
	for i := 0; i < n; i++ {
		PushPerCardTrigger(gs, perm, handler, nil)
	}

	if fired != n {
		t.Errorf("fired %d of %d sequential triggers; depth guard must not throttle siblings", fired, n)
	}
	if gs.Flags["ended"] == 1 {
		t.Error("game ended on sequential triggers; depth guard miscounted siblings as nesting")
	}
	if d := gs.Flags["_percard_inline_depth"]; d != 0 {
		t.Errorf("_percard_inline_depth = %d after sequential triggers; want 0", d)
	}
}
