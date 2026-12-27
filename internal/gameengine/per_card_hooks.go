package gameengine

// Per-card dispatch hooks. Populated by the internal/gameengine/per_card
// subpackage's init. When nil, all dispatch is a no-op — this file is
// the clean seam that lets the engine reference the per_card subsystem
// without importing it (which would be cyclic, since per_card imports
// this package).
//
// The engine side-effects of registering a per-card handler:
//
//   - ETBHook fires at the tail of resolvePermanentSpellETB (stack.go),
//     after stock AST ETB triggers have been pushed+resolved. The per-
//     card ETB handler runs as the "snowflake bottom" of the ETB cascade.
//
//   - CastHook fires inside CastSpell (stack.go), AFTER the stack item
//     has been pushed but BEFORE priority opens. Currently unused in
//     batch #1 but kept in the contract for future expansion.
//
//   - ResolveHook fires inside ResolveStackTop (stack.go) just before
//     stock Effect dispatch. If it returns >0 (indicating handlers
//     fired), stock Effect dispatch is SKIPPED — the handler is the
//     authoritative spell effect. Used by Doomsday / Demonic
//     Consultation / Tainted Pact.
//
//   - ActivatedHook fires when an activated ability is resolved. The
//     engine's activated-ability path currently routes through stack.go;
//     callers can invoke the hook directly via InvokeActivatedHook for
//     card-specific activation. Used by Aetherflux / Walking Ballista.
//
//   - TriggerHook fires when the engine emits a named game event
//     ("spell_cast_by_opponent", "noncreature_spell_cast", etc.). Cards
//     whose oracle text is "whenever X happens, do Y" plug in via
//     OnTrigger + the engine calls FireCardTrigger(name, ctx) at the
//     event site. Used by Rhystic Study, Mystic Remora, Aetherflux,
//     Displacer Kitten, Hullbreaker Horror, Cloudstone Curio.
var (
	ETBHook        func(gs *GameState, perm *Permanent)
	CastHook       func(gs *GameState, item *StackItem)
	ResolveHook    func(gs *GameState, item *StackItem) int
	ActivatedHook  func(gs *GameState, src *Permanent, abilityIdx int, ctx map[string]interface{})
	TriggerHook    func(gs *GameState, event string, ctx map[string]interface{})
	HasTriggerHook func(cardName, event string) bool
	HasETBHook     func(cardName string) bool
	// HasETBHandlerHook reports whether any per_card OnETB handler is
	// registered for the card (owned or not).
	HasETBHandlerHook func(cardName string) bool

	// EntryLifePaymentHook supplies printed entry costs for name-only cards.
	EntryLifePaymentHook func(card *Card) int
	// HasActivatedHook reports whether a per_card OnActivated handler is
	// registered for the card. The inline mana-ability path consults it so
	// the generic AST rider pass (e.g. the pain-land self_damage downside)
	// does not double-apply on cards whose per_card handler already deals
	// the rider itself (Ancient Tomb deals its own 2 damage).
	HasActivatedHook func(cardName string) bool

	// PlayerDamagePreventionEffectsHook supplies applicable per-card
	// prevention effects without applying them or changing game state.
	PlayerDamagePreventionEffectsHook func(gs *GameState, src *Permanent, targetSeat int) []PlayerDamagePrevention

	// SnapshotCreatureDeathObserversHook captures card handlers that need the
	// pre-instruction battlefield for simultaneous creature deaths.
	SnapshotCreatureDeathObserversHook func(gs *GameState) CreatureDeathObserver
	// HasActivatedOwnerHook reports whether the card's per_card OnActivated
	// handler declared that it fully implements the activated effects
	// (Registry.OwnsActivatedEffect). The dispatcher then skips the AST
	// effect after the hook so the ability is not applied twice.
	HasActivatedOwnerHook func(cardName string, abilityIdx int) bool
)

// PerCardOwnsActivatedEffect reports whether the per_card handler owns the
// effect of the card's activated ability at abilityIdx. Safe when the hook
// is nil.
func PerCardOwnsActivatedEffect(cardName string, abilityIdx int) bool {
	if HasActivatedOwnerHook == nil {
		return false
	}
	return HasActivatedOwnerHook(cardName, abilityIdx)
}

// PerCardOwnsActivated reports whether a per_card OnActivated handler is
// registered for the card. Safe to call when HasActivatedHook is nil.
func PerCardOwnsActivated(cardName string) bool {
	if HasActivatedHook == nil {
		return false
	}
	return HasActivatedHook(cardName)
}

// PerCardOwnsTrigger reports whether a per_card OnTrigger handler is
// registered for the card under ANY of the given engine events. The
// Judge r63 double-fire gate: a per_card registration is AUTHORITATIVE
// for its (card, event) — the generic AST trigger push for the same
// printed ability must be suppressed or the effect fires twice (#1059
// established the pattern for attack observers; the PROGRESSION sweep
// found the same double on the self-etb / phase / die / self-attack
// dispatch sites). A handler that only PARTIALLY implements the printed
// ability is a bug in that handler — the PROGRESSION checker flags it
// as a missed fire.
func PerCardOwnsTrigger(cardName string, events ...string) bool {
	if HasTriggerHook == nil {
		return false
	}
	for _, ev := range events {
		if HasTriggerHook(cardName, ev) {
			return true
		}
	}
	return false
}

// FireCardTrigger is the engine-side helper for emitting a custom
// game-event trigger to whatever per-card handlers are registered for
// that event. Safe to call with TriggerHook == nil.
//
// Callers pass the canonical event name (conventions below) plus a ctx
// map of event details. Common events emitted by the engine:
//
//   - "spell_cast"                    — any spell (any caster)
//   - "spell_cast_by_opponent"        — opponent of the listener cast
//     (scoping is the HANDLER's job
//     using ctx["caster_seat"])
//   - "noncreature_spell_cast"        — spell type != creature
//   - "creature_spell_cast"           — creature spell
//   - "instant_or_sorcery_cast"       — instant or sorcery
//   - "permanent_etb"                 — permanent entered battlefield
//   - "nonland_permanent_etb"         — non-land permanent entered
//   - "opponent_drew_card"            — opponent drew
//   - "life_gained"                   — any seat gained life
//
// ctx keys by convention:
//
//   - "caster_seat": int                       — who cast the spell
//   - "spell_name":  string                    — display name of spell
//   - "card":        *Card                     — the spell's card
//   - "is_creature": bool                      — was the spell creature?
//   - "perm":        *Permanent                — for ETB events
//   - "amount":      int                       — for life/damage events
func FireCardTrigger(gs *GameState, event string, ctx map[string]interface{}) {
	if gs == nil {
		return
	}
	// Emblems (CR 114) have no permanent to hang a per_card handler on;
	// their triggered abilities are dispatched from the same events.
	fireEmblemTriggers(gs, event, ctx)
	if event == "token_created" {
		// Parsed "whenever you create a token" triggers (token_created_ast.go).
		fireTokenCreatedASTTriggers(gs, ctx)
	}
	if TriggerHook == nil {
		return
	}
	if event == "counter_placed" {
		target, _ := ctx["target_perm"].(*Permanent)
		amount, _ := ctx["amount"].(int)
		if target != nil && amount > 0 {
			if target.Flags == nil {
				target.Flags = map[string]int{}
			}
			const key = "last_counter_placement_turn"
			turn := gs.Turn + 1 // turning a zero-based turn into a nonzero marker
			ctx["first_counter_placement_this_turn"] = target.Flags[key] != turn
			target.Flags[key] = turn
		}
	}
	// CR §603.3b: per-card triggers fired off a single game event must be
	// batched with their AST siblings rather than push-and-resolve one at a
	// time. Open a batch frame around the dispatch so any PushTriggeredAbility
	// calls made by per-card handlers append to the pending slice and get
	// ordered with the rest of the event's triggers at the outermost End.
	// Re-entrant: if the caller already opened a batch, this is a no-op
	// pass-through and the pending triggers flush at the outer End.
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	// A handler may hold a card in no zone mid-operation
	// (instanceid_sweep_hold.go).
	beginSweepHold(gs)
	defer endSweepHold(gs)
	prevEvent := gs.firingCardEvent
	gs.firingCardEvent = event
	defer func() { gs.firingCardEvent = prevEvent }()
	if event == "token_created" {
		// The outermost dispatch ends the token-creation event
		// (token_event_self.go).
		gs.tokenCreatedFiringDepth++
		defer func() {
			gs.tokenCreatedFiringDepth--
			if gs.tokenCreatedFiringDepth == 0 {
				gs.tokenEventCards = gs.tokenEventCards[:0]
			}
		}()
	}
	TriggerHook(gs, event, ctx)
}

// InvokeETBHook calls the ETB hook if installed. Safe to call always.
func InvokeETBHook(gs *GameState, perm *Permanent) {
	if ETBHook == nil {
		return
	}
	ETBHook(gs, perm)
}

// InvokeResolveHook invokes the resolve hook and returns the count fired
// (0 when no per-card handler exists, which tells stack.go to use stock
// Effect dispatch).
func InvokeResolveHook(gs *GameState, item *StackItem) int {
	if ResolveHook == nil {
		return 0
	}
	return ResolveHook(gs, item)
}

// InvokeCastHook calls the cast hook if installed.
func InvokeCastHook(gs *GameState, item *StackItem) {
	if CastHook == nil {
		return
	}
	CastHook(gs, item)
}

// InvokeActivatedHook calls the activated-ability hook if installed.
func InvokeActivatedHook(gs *GameState, src *Permanent, abilityIdx int, ctx map[string]interface{}) {
	if ActivatedHook == nil {
		return
	}
	ActivatedHook(gs, src, abilityIdx, ctx)
}
