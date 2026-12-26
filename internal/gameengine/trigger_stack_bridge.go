package gameengine

import "maps"

// trigger_stack_bridge.go — Bridge between per-card Go-function trigger
// handlers and the stack system.
//
// Per CR section 603.3, triggered abilities must go on the stack so that
// players have priority to respond (Stifle, Disallow, Angel's Grace,
// etc.). Per-card handlers are Go functions, not gameast.Effect values,
// so they cannot use PushTriggeredAbility directly. This file provides
// the wrapper types and push function that let Go-function handlers
// participate in the stack system.

// TriggerHandlerStackItem represents a per-card triggered ability that
// was pushed to the stack instead of resolving immediately. When the
// stack resolves this item, it calls the handler function.
type TriggerHandlerStackItem struct {
	HandlerFunc func(gs *GameState, perm *Permanent, ctx map[string]interface{})
	SourcePerm  *Permanent
	Ctx         map[string]interface{}
}

// maxPerCardInlineResolveDepth bounds how many PushPerCardTrigger frames
// may nest on the Go call stack at once. The inline resolve below
// (PriorityRound + ResolveStackTop) re-enters StateBasedActions, and an
// SBA↔trigger feedback loop (e.g. §704.5z role-uniqueness destroying a
// Role whose death trigger re-grants a Role) nests a fresh
// PushPerCardTrigger frame per cycle. The sibling guards bound the wrong
// dimension for that failure: maxTriggerFiresPerTurn (stack.go:67) caps
// the COUNT of fires at 1000, but 1000 NESTED cycles overflow the
// goroutine stack first — a Go stack overflow is fatal and not
// recover()-able, so one degenerate game killed the whole server
// (the sba704_5z / sba704_5g / sba704_5j DARKSTAR crash family).
// Legitimate nesting is shallow — fireTrigger's own dispatch-depth cap is
// 8 — so 25 is comfortably above real play and far below stack
// exhaustion. Past the bound the game is aborted as a draw via the same
// machinery as trigger_loop_cap below: never the process.
const maxPerCardInlineResolveDepth = 25

// PushPerCardTrigger pushes a per-card trigger handler onto the stack as
// a proper triggered ability per CR section 603.3, then opens a priority
// round and resolves. Triggers that fire during another item's resolution
// instead join the pending queue until the enclosing resolution finishes.
func PushPerCardTrigger(gs *GameState, perm *Permanent, handler func(*GameState, *Permanent, map[string]interface{}), ctx map[string]interface{}) {
	pushPerCardTrigger(gs, perm, handler, ctx, false, false)
}

// QueuePerCardTrigger lets an OnTriggerCollector add a Go handler to the
// current trigger batch. The batch orders it with other simultaneous triggers.
func QueuePerCardTrigger(gs *GameState, perm *Permanent, handler func(*GameState, *Permanent, map[string]interface{}), ctx map[string]interface{}) {
	pushPerCardTrigger(gs, perm, handler, ctx, true, false)
}

// QueuePerCardTriggerAfterUntap holds an untap-step trigger for the upkeep batch.
func QueuePerCardTriggerAfterUntap(gs *GameState, perm *Permanent, handler func(*GameState, *Permanent, map[string]interface{}), ctx map[string]interface{}) {
	pushPerCardTrigger(gs, perm, handler, ctx, true, true)
}

func pushPerCardTrigger(gs *GameState, perm *Permanent, handler func(*GameState, *Permanent, map[string]interface{}), ctx map[string]interface{}, joinBatch, afterUntap bool) {
	pushPerCardTriggerOnce(gs, perm, handler, ctx, joinBatch, afterUntap)
	// Source-based trigger doublers (Roaming Throne, Katara) and
	// event-based ones (Teysa, Isshin): one more instance per matching
	// doubler (trigger_doubling.go).
	extra := sourceTriggerExtra(gs, perm) + perCardEventTriggerExtra(gs, perm, ctx)
	if extra > 0 && handler != nil {
		withoutSourceTriggerDoubling(gs, func() {
			for i := 0; i < extra; i++ {
				if gs.Flags != nil && gs.Flags["ended"] == 1 {
					return
				}
				pushPerCardTriggerOnce(gs, perm, handler, ctx, joinBatch, afterUntap)
			}
		})
	}
}

func pushPerCardTriggerOnce(gs *GameState, perm *Permanent, handler func(*GameState, *Permanent, map[string]interface{}), ctx map[string]interface{}, joinBatch, afterUntap bool) {
	if gs == nil || perm == nil || handler == nil {
		return
	}
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	if gs.Flags["ended"] == 1 {
		return
	}
	cardName := ""
	if perm.Card != nil {
		cardName = perm.Card.DisplayName()
	}
	// CR §800.4a: an ability controlled by a player who has left the game
	// ceases to exist — it never goes on the stack. A trigger that fires
	// AFTER its controller's elimination sweep (e.g. seat 2's Braid of Fire
	// "your upkeep" trigger firing once seat 2 already died to Glacial
	// Chasm's cumulative upkeep in the same upkeep batch) would otherwise
	// push + resolve and leak its effect to the departed seat. The
	// HandleSeatElimination stack-purge (step 2) only catches items already
	// on the stack at sweep time, so triggers that fire post-sweep slip
	// past it; this gate stops them at formation. r63 depth-frontier seed 7
	// / game 3548 (ResourceConservation: "seat is Lost but has ManaPool=3").
	if SeatHasLeftGame(gs, perm.Controller) {
		// CR §406.7 / §800.4a carve-out: an "exile until ~ leaves the
		// battlefield" RETURN (Banisher Priest / Oblivion Ring family) is
		// not an ability that affects the departed seat — it gives a card
		// back to its OWNER (typically a surviving player). The source has
		// already left the battlefield (this is its LTB dispatch), so the
		// duration has ended and the prisoner must return rather than be
		// orphaned in exile forever. The blanket "controlled ability
		// ceases" gate would otherwise strand it (Loki r63 game 630:
		// Banisher Priest died in the same SBA cycle that eliminated its
		// controller, leaving A-Meria's Outrider in exile permanently).
		// Perform the return directly; the trigger itself still ceases.
		if perm.LinkageKind == LTBReturn && len(perm.LinkedExile) > 0 {
			ReturnLinkedExilesOnSourceLeave(gs, perm)
		}
		gs.LogEvent(Event{
			Kind:   "trigger_ceased",
			Seat:   perm.Controller,
			Source: cardName,
			Details: map[string]interface{}{
				"reason": "controller_left_game",
				"rule":   "800.4a",
			},
		})
		return
	}

	// Recursion-depth guard: count nested PushPerCardTrigger frames.
	// All SBA↔trigger re-entrancy funnels through the inline resolve at
	// the bottom of this function, so frames of this function currently
	// on the call stack measure that recursion exactly. Increment-with-
	// defer keeps sequential sibling triggers (fireTrigger's handler
	// loop) at the same depth; only nesting through ResolveStackTop
	// deepens it.
	gs.Flags["_percard_inline_depth"]++
	defer func() { gs.Flags["_percard_inline_depth"]-- }()
	if gs.Flags["_percard_inline_depth"] > maxPerCardInlineResolveDepth {
		LogLoopGuardFired(gs, "percard_inline_depth_cap", map[string]interface{}{
			"depth": gs.Flags["_percard_inline_depth"], "cap": maxPerCardInlineResolveDepth,
			"card": cardName,
		})
		gs.LogEvent(Event{
			Kind:   "loop_anomaly",
			Seat:   perm.Controller,
			Source: cardName,
			Details: map[string]interface{}{
				"reason": "percard_inline_depth_cap",
				"depth":  gs.Flags["_percard_inline_depth"],
				"cap":    maxPerCardInlineResolveDepth,
				"rule":   "603.3",
			},
		})
		for i, s := range gs.Seats {
			if s != nil && !s.Lost && !s.Won {
				markSeatLostLoopDraw(s)
				gs.LogEvent(Event{Kind: "game_draw", Seat: i, Details: map[string]interface{}{"reason": "percard_inline_depth_cap"}})
			}
		}
		gs.Stack = gs.Stack[:0]
		gs.Flags["game_draw"] = 1
		gs.Flags["ended"] = 1
		return
	}

	gs.Flags["_trigger_fires_this_turn"]++
	if gs.Flags["_trigger_fires_this_turn"] > triggerCapForGame(gs) {
		LogLoopGuardFired(gs, "trigger_loop_cap", map[string]interface{}{
			"fires": gs.Flags["_trigger_fires_this_turn"], "site": "per_card_trigger",
			"card": cardName,
		})
		for i, s := range gs.Seats {
			if s != nil && !s.Lost && !s.Won {
				markSeatLostLoopDraw(s)
				gs.LogEvent(Event{Kind: "game_draw", Seat: i, Details: map[string]interface{}{"reason": "trigger_loop_cap"}})
			}
		}
		gs.Stack = gs.Stack[:0]
		gs.Flags["game_draw"] = 1
		gs.Flags["ended"] = 1
		return
	}

	trigger := &TriggerHandlerStackItem{
		HandlerFunc: handler,
		SourcePerm:  perm,
		Ctx:         ctx,
	}
	item := &StackItem{
		Card:       perm.Card,
		Controller: perm.Controller,
		Kind:       "triggered",
		Source:     perm,
		CostMeta: map[string]interface{}{
			"per_card_trigger": true,
			"trigger_handler":  trigger,
		},
	}

	if afterUntap {
		trigger.Ctx = maps.Clone(ctx)
		gs.untapStepTriggers = append(gs.untapStepTriggers, item)
		return
	}
	if gs.Flags["_resolve_frame_depth"] > 0 || (joinBatch && gs.triggerBatchDepth > 0) {
		trigger.Ctx = maps.Clone(ctx)
		collectTrigger(gs, item)
		logPerCardTrigger(gs, item, cardName)
		return
	}

	// Stack trace: log triggered ability push for CR audit.
	GlobalStackTrace.Log("trigger_push", cardName, perm.Controller, len(gs.Stack), "per_card_trigger")

	PushStackItem(gs, item)

	logPerCardTrigger(gs, item, cardName)

	// Outside a resolution frame, preserve the existing priority and
	// auto-resolution path.
	PriorityRound(gs)
	if len(gs.Stack) > 0 && gs.Stack[len(gs.Stack)-1] == item {
		ResolveStackTop(gs)
	}
}

func logPerCardTrigger(gs *GameState, item *StackItem, cardName string) {
	gs.LogEvent(Event{
		Kind:   "triggered_ability",
		Seat:   item.Controller,
		Source: cardName,
		Details: map[string]interface{}{
			"rule": "603.3",
			"via":  "per_card_trigger",
		},
	})
}

// perCardEventTriggerExtra is eventTriggerExtra for a per_card handler,
// whose cause is the FireCardTrigger event being dispatched.
func perCardEventTriggerExtra(gs *GameState, perm *Permanent, ctx map[string]interface{}) int {
	if gs == nil || gs.firingCardEvent == "" {
		return 0
	}
	cause := triggerCause(gs.firingCardEvent, "")
	switch cause {
	case "die":
		// A creature dying: the dying permanent must have been a creature.
		dying, _ := ctx["perm"].(*Permanent)
		if dying != nil && !dying.IsCreature() && (dying.Card == nil || !cardHasType(dying.Card, "creature")) {
			return 0
		}
	case "":
		return 0
	}
	attacker := -1
	key := "attacker_seat"
	switch cause {
	case "combat_damage_player":
		key = "source_seat"
	case "lifegain":
		key = "seat"
	}
	if s, ok := ctx[key].(int); ok {
		attacker = s
	}
	return eventTriggerExtra(gs, perm, cause, attacker)
}
