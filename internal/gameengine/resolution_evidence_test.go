package gameengine

import "testing"

func TestResolutionEvidenceLinksEffectsAndQueuedTriggers(t *testing.T) {
	gs := newTestGameState(4)
	parent := &StackItem{Card: &Card{Name: "Parent spell"}}
	child := &StackItem{
		Source: &Permanent{Card: &Card{Name: "Child ability source"}},
	}
	PushStackItem(gs, parent)

	details := map[string]interface{}{"rule": "121"}
	gs.resolvingItems = append(gs.resolvingItems, parent)
	gs.LogEvent(Event{Kind: "draw", Source: "Card drawn", Details: details})
	collectTrigger(gs, child)
	gs.resolvingItems = nil

	PushSimultaneousTriggers(gs, gs.pendingTriggers)
	gs.resolvingItems = append(gs.resolvingItems, child)
	gs.LogEvent(Event{Kind: "damage", Amount: 2})
	gs.resolvingItems = nil
	gs.LogEvent(Event{Kind: "draw", Source: "Draw step"})

	var sawDraw, sawDamage, sawChild bool
	for _, ev := range gs.EventLog {
		switch {
		case ev.Kind == "draw" && ev.Source == "Card drawn":
			sawDraw = true
			if ev.Details["resolution_stack_id"] != parent.ID ||
				ev.Details["resolution_source"] != "Parent spell" ||
				ev.Details["rule"] != "121" {
				t.Errorf("draw evidence = %v", ev.Details)
			}
		case ev.Kind == "draw" && ev.Source == "Draw step":
			if _, ok := ev.Details["resolution_stack_id"]; ok {
				t.Errorf("draw outside resolution inherited an ID: %v", ev.Details)
			}
		case ev.Kind == "stack_push" && ev.Source == "Child ability source":
			sawChild = true
			if ev.Details["triggering_stack_id"] != parent.ID || ev.Details["stack_id"] != child.ID {
				t.Errorf("child stack evidence = %v", ev.Details)
			}
		case ev.Kind == "damage":
			sawDamage = true
			if ev.Details["resolution_stack_id"] != child.ID ||
				ev.Details["resolution_source"] != "Child ability source" {
				t.Errorf("damage evidence = %v", ev.Details)
			}
		}
	}
	if !sawDraw || !sawDamage || !sawChild {
		t.Fatalf("missing draw, damage, or child push: %t, %t, %t", sawDraw, sawDamage, sawChild)
	}
	if len(details) != 1 {
		t.Errorf("logging mutated caller's details: %v", details)
	}
}
