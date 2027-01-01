package gameengine

// P0 zone-change infrastructure: dies/LTB triggers, proper destroy/exile/
// sacrifice/bounce helpers that respect indestructible, replacement effects,
// and commander redirect.
//
// Comp-rules citations (data/rules/MagicCompRules-20260819.txt):
//
//   §700.4    "Dies" = battlefield → graveyard (CR §700.4).
//   §603.6    A trigger fires whenever the specified event occurs.
//   §603.10   Zone-change triggers "look back in time" to the game state
//             just before the event to determine if the trigger fires.
//   §701.8    "Destroy" = battlefield → graveyard (indestructible stops it).
//   §701.21   "Sacrifice" = battlefield → graveyard (ignores indestructible).
//   §614      Replacement effects modify zone changes.
//   §903.9a/b Commander zone redirect.
//
// This file provides:
//
//   DestroyPermanent(gs, perm, source)   — §701.8 destroy
//   ExilePermanent(gs, perm, source)     — §406.3 exile
//   sacrificePermanentImpl(gs, perm, source, reason) — §701.21 sacrifice (internal)
//   BouncePermanent(gs, perm, source, dest) — return to hand
//   FireZoneChangeTriggers(gs, perm, card, fromZone, toZone) — observer triggers

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// ---------------------------------------------------------------------------
// DestroyPermanent — CR §701.8
// ---------------------------------------------------------------------------

// DestroyPermanent handles a destroy effect from a spell or ability (NOT an
// SBA). Per CR §701.8a: "To destroy a permanent, move it from the battlefield
// to its owner's graveyard." Per §702.12b, indestructible permanents can't be
// destroyed. Replacement effects (Rest in Peace, Anafenza, etc.) may redirect
// the destination. Commander redirect (§903.9a/b) is applied via FireZoneChange.
//
// Returns true if the permanent was actually removed from the battlefield.
// DestroyPermanent destroys `perm` via the normal "destroy" event, honoring
// indestructible, shield counters, regeneration (§701.19a), and §614 die
// replacements. Returns true if the permanent was actually put into a
// graveyard (false when prevented/regenerated/redirected).
func DestroyPermanent(gs *GameState, perm *Permanent, source *Permanent) bool {
	return destroyPermanentImpl(gs, perm, source, true)
}

// DestroyPermanentNoRegen is the "can't be regenerated" variant (CR regeneration restriction:
// "If an effect states that a permanent can't be regenerated, … regeneration
// shields … do nothing"). Wrath of God / Damnation / Child of Alara and any
// destruction whose text says "they can't be regenerated" route here so a
// regeneration shield does NOT save the permanent. Indestructible and shield
// counters still apply (those are not regeneration).
func DestroyPermanentNoRegen(gs *GameState, perm *Permanent, source *Permanent) bool {
	return destroyPermanentImpl(gs, perm, source, false)
}

func destroyPermanentImpl(gs *GameState, perm *Permanent, source *Permanent, allowRegen bool) bool {
	if gs == nil || perm == nil {
		return false
	}

	// §122.1c: Shield counter — "If this permanent would be destroyed or
	// dealt damage, remove a shield counter from it instead."
	if perm.Counters != nil && perm.Counters["shield"] > 0 {
		perm.Counters["shield"]--
		if perm.Counters["shield"] <= 0 {
			delete(perm.Counters, "shield")
		}
		gs.LogEvent(Event{
			Kind:   "shield_counter_consumed",
			Seat:   perm.Controller,
			Source: sourceName(source),
			Details: map[string]interface{}{
				"target_card":       perm.Card.DisplayName(),
				"shields_remaining": perm.Counters["shield"],
				"rule":              "122.1c",
			},
		})
		return false
	}

	// §702.12b: indestructible permanents can't be destroyed.
	//
	// r179 — asks the LAYER-AWARE guard. perm.IsIndestructible() alone
	// reads only Flags / GrantedAbilities / counters, so a creature whose
	// indestructible is printed on it as an AST keyword, or granted by a
	// continuous effect, was destroyed anyway. See
	// indestructible_layer_r179.go.
	if isIndestructible(gs, perm) {
		gs.LogEvent(Event{
			Kind:   "destroy_prevented",
			Seat:   perm.Controller,
			Source: sourceName(source),
			Details: map[string]interface{}{
				"target_card": perm.Card.DisplayName(),
				"reason":      "indestructible",
				"rule":        "702.12b",
			},
		})
		return false
	}

	// CR 702.89a — umbra armor replaces the destruction (not regeneration:
	// "can't be regenerated" doesn't stop it; umbra_armor.go).
	if tryUmbraArmor(gs, perm) {
		return false
	}

	// §701.19a: a regeneration shield replaces the destruction — tap,
	// remove from combat, and clear marked damage instead of destroying.
	// Skipped for "can't be regenerated" destruction (regeneration restriction, Wrath of
	// God / Damnation), which routes through DestroyPermanentNoRegen.
	if allowRegen && TryRegenerate(gs, perm) {
		return false
	}

	// §614 "would die" replacement chain — same path as SBA.
	repl := FireDieEvent(gs, perm)
	if repl.Cancelled {
		return false
	}
	destZone := "graveyard"
	if z := repl.String("to_zone"); z != "" {
		destZone = z
	}

	if !gs.removePermanent(perm) {
		return false
	}

	// Unregister replacement + continuous effects for the leaving permanent.
	gs.UnregisterReplacementsForPermanent(perm)
	gs.UnregisterContinuousEffectsForPermanent(perm)

	gs.LogEvent(Event{
		Kind:   "destroy",
		Seat:   controllerSeat(source),
		Target: perm.Controller,
		Source: sourceName(source),
		Details: map[string]interface{}{
			"target_card": perm.Card.DisplayName(),
			"to_zone":     destZone,
			"rule":        "701.8",
		},
	})

	if perm.Controller >= 0 && perm.Controller < len(gs.Seats) && gs.Seats[perm.Controller] != nil {
		gs.Seats[perm.Controller].Turn.PermanentsLeft++
		if destZone == "graveyard" && perm.IsCreature() {
			gs.Seats[perm.Controller].Turn.CreaturesDied++
		}
		if destZone == "exile" {
			gs.Seats[perm.Controller].Turn.ExiledCards++
		}
	}
	if destZone == "graveyard" {
		if gs.Flags == nil {
			gs.Flags = map[string]int{}
		}
		if perm.IsCreature() {
			gs.TurnDeaths++
			if !perm.IsToken() {
				gs.TurnNontokenDeaths++
			}
			gs.Flags["creature_died_this_turn"]++ // mirror for named-var scaling
		}
		gs.Flags["permanents_to_graveyard_this_turn"]++
		// Ixalan descend: a permanent card entering a graveyard counts as
		// descended for its owner. Tokens cease to exist (§704.5d) and
		// don't count.
		if !perm.IsToken() && perm.Card != nil {
			ownerSeat := perm.Card.Owner
			if ownerSeat >= 0 && ownerSeat < len(gs.Seats) && gs.Seats[ownerSeat] != nil {
				gs.Seats[ownerSeat].DescendedThisTurn = true
				gs.Seats[ownerSeat].Turn.Descended = true
				gs.Flags[descendedKey(ownerSeat)] = 1
			}
		}
	}

	detachAll(gs, perm)
	// r60: drop any `while_source_on_bf` ZoneCastGrants sourced from this
	// permanent's Timestamp. Without this, graveyard / exile cast grants
	// from Yawgmoth's Agenda, Karador, Maestros Ascendancy, Lurrus, etc.
	// survive their host's death and trip the ZoneCastGrantExpiry invariant.
	ExpireSourceGrants(gs, perm.Timestamp)
	gs.ExpireSourceBoundPolicies(perm)

	// Tokens cease to exist — skip zone write (§704.5d cleanup).
	markPermanentCeaseIfToken(gs, perm)
	if !perm.IsToken() {
		finalZone := FireZoneChange(gs, perm, perm.Card, perm.Card.Owner, "battlefield", destZone)
		fireZoneChangeTriggers(gs, perm, perm.Card, "battlefield", finalZone, nil)
	} else {
		fireZoneChangeTriggers(gs, perm, perm.Card, "battlefield", destZone, nil)
	}

	// Phase 8: dissolve any Mutate / Meld merge — each constituent card
	// routes individually to destZone per CR §702.139d / §712.3.
	UnmergeOnLeavePlay(gs, perm, destZone)

	return true
}

// ---------------------------------------------------------------------------
// ExilePermanent — §406.3
// ---------------------------------------------------------------------------

// ExilePermanent removes a permanent from the battlefield and places it in
// exile. Replacement effects may redirect. Commander redirect applies.
// Unlike destroy, exile is NOT stopped by indestructible.
func ExilePermanent(gs *GameState, perm *Permanent, source *Permanent) bool {
	return exilePermanent(gs, perm, source, nil)
}

func exilePermanent(gs *GameState, perm *Permanent, source *Permanent, instruction *exileInstruction) bool {
	if gs == nil || perm == nil {
		return false
	}

	// Run the would_be_exiled replacement chain.
	repl := fireExileEvent(gs, perm, source)
	if repl.Cancelled {
		return false
	}
	destZone := "exile"
	if z := repl.String("to_zone"); z != "" {
		destZone = z
	}

	if !gs.removePermanent(perm) {
		return false
	}

	gs.UnregisterReplacementsForPermanent(perm)
	gs.UnregisterContinuousEffectsForPermanent(perm)

	gs.LogEvent(Event{
		Kind:   "exile",
		Seat:   controllerSeat(source),
		Target: perm.Controller,
		Source: sourceName(source),
		Details: map[string]interface{}{
			"target_card": perm.Card.DisplayName(),
			"to_zone":     destZone,
			"rule":        "406.3",
		},
	})

	if perm.Controller >= 0 && perm.Controller < len(gs.Seats) && gs.Seats[perm.Controller] != nil {
		gs.Seats[perm.Controller].Turn.PermanentsLeft++
		gs.Seats[perm.Controller].Turn.ExiledCards++
	}

	detachAll(gs, perm)
	ExpireSourceGrants(gs, perm.Timestamp)
	gs.ExpireSourceBoundPolicies(perm)

	markPermanentCeaseIfToken(gs, perm)
	if !perm.IsToken() {
		finalZone := FireZoneChange(gs, perm, perm.Card, perm.Card.Owner, "battlefield", destZone)
		fireZoneChangeTriggers(gs, perm, perm.Card, "battlefield", finalZone, instruction)
		if finalZone == "exile" {
			recordExiledWith(gs, perm.Card) // CR §607.2a (exiled_with.go)
		}
	} else {
		fireZoneChangeTriggers(gs, perm, perm.Card, "battlefield", destZone, instruction)
	}

	// Phase 8: dissolve any Mutate / Meld merge — each constituent card
	// routes individually to destZone per CR §702.139d / §712.3.
	UnmergeOnLeavePlay(gs, perm, destZone)

	return true
}

// fireExileEvent builds and dispatches a would_be_exiled event.
func fireExileEvent(gs *GameState, perm *Permanent, src *Permanent) *ReplEvent {
	ev := NewReplEvent("would_be_exiled")
	ev.TargetPerm = perm
	ev.Source = src
	if perm != nil {
		ev.TargetSeat = perm.Controller
	}
	ev.Payload["to_zone"] = "exile"
	FireEvent(gs, ev)
	return ev
}

// ---------------------------------------------------------------------------
// sacrificePermanentImpl — CR §701.21 (internal, called by SacrificePermanent)
// ---------------------------------------------------------------------------

// sacrificePermanentImpl handles sacrifice. Per CR §701.21a: "To sacrifice a
// permanent, its controller moves it from the battlefield directly to its
// owner's graveyard." §701.21a: sacrifice ignores indestructible.
// Replacement effects (Rest in Peace, etc.) still apply.
func sacrificePermanentImpl(gs *GameState, perm *Permanent, source *Permanent, reason string) bool {
	if gs == nil || perm == nil {
		return false
	}
	// NOTE: sacrifice does NOT check indestructible (CR §701.21a).

	// r179 (#1117) — "can't be sacrificed" IS honoured, and needs its own
	// gate precisely because the line above means it cannot reuse the
	// indestructible one. Sacrifice deliberately bypasses indestructible
	// and regeneration; a sacrifice RESTRICTION is a different thing and
	// has to be checked separately.
	//
	// Jon Irenicus, Shattered One wrote this flag on the creature it
	// gifts to an opponent and nothing read it, so the restriction the
	// card exists to impose was unenforced — the opponent could sacrifice
	// the gift freely. Worse, the handler logged "cant_be_sacrificed:
	// true" in its event map, so a log reader saw confirmation that it
	// had been applied.
	if perm.Flags != nil && perm.Flags["cant_be_sacrificed"] > 0 {
		gs.LogEvent(Event{
			Kind:   "sacrifice_prevented",
			Seat:   perm.Controller,
			Source: sourceName(source),
			Details: map[string]interface{}{
				"target_card": perm.Card.DisplayName(),
				"reason":      "cant_be_sacrificed",
			},
		})
		return false
	}

	// §614 "would die" replacement chain — sacrifice is still a "dies" event.
	repl := FireDieEvent(gs, perm)
	if repl.Cancelled {
		return false
	}
	destZone := "graveyard"
	if z := repl.String("to_zone"); z != "" {
		destZone = z
	}

	if !gs.removePermanent(perm) {
		return false
	}

	gs.UnregisterReplacementsForPermanent(perm)
	gs.UnregisterContinuousEffectsForPermanent(perm)

	cardName := "<unknown>"
	if perm.Card != nil {
		cardName = perm.Card.DisplayName()
	}
	gs.LogEvent(Event{
		Kind:   "sacrifice",
		Seat:   perm.Controller,
		Target: perm.Controller,
		Source: cardName,
		Details: map[string]interface{}{
			"target_card":  cardName,
			"to_zone":      destZone,
			"reason":       reason,
			"rule":         "701.21",
			"was_creature": perm.IsCreature(),
		},
	})

	if perm.Controller >= 0 && perm.Controller < len(gs.Seats) && gs.Seats[perm.Controller] != nil {
		gs.Seats[perm.Controller].Turn.Sacrificed++
		gs.Seats[perm.Controller].Turn.PermanentsLeft++
		if destZone == "graveyard" && perm.IsCreature() {
			gs.Seats[perm.Controller].Turn.CreaturesDied++
			gs.TurnDeaths++
			if !perm.IsToken() {
				gs.TurnNontokenDeaths++
			}
			if gs.Flags == nil {
				gs.Flags = map[string]int{}
			}
			gs.Flags["creature_died_this_turn"]++ // mirror for named-var scaling
		}
		if destZone == "graveyard" {
			if gs.Flags == nil {
				gs.Flags = map[string]int{}
			}
			gs.Flags["permanents_to_graveyard_this_turn"]++
			// Ixalan descend: sacrificed permanent entering graveyard.
			if !perm.IsToken() && perm.Card != nil {
				ownerSeat := perm.Card.Owner
				if ownerSeat >= 0 && ownerSeat < len(gs.Seats) && gs.Seats[ownerSeat] != nil {
					gs.Seats[ownerSeat].DescendedThisTurn = true
					gs.Seats[ownerSeat].Turn.Descended = true
					gs.Flags[descendedKey(ownerSeat)] = 1
				}
			}
		}
		if destZone == "exile" {
			gs.Seats[perm.Controller].Turn.ExiledCards++
		}
	}

	detachAll(gs, perm)
	ExpireSourceGrants(gs, perm.Timestamp)
	gs.ExpireSourceBoundPolicies(perm)

	markPermanentCeaseIfToken(gs, perm)
	if !perm.IsToken() {
		finalZone := FireZoneChange(gs, perm, perm.Card, perm.Card.Owner, "battlefield", destZone)
		FireZoneChangeTriggers(gs, perm, perm.Card, "battlefield", finalZone)
	} else {
		FireZoneChangeTriggers(gs, perm, perm.Card, "battlefield", destZone)
	}

	// Emit sacrifice-type events for per-card triggers (Crime Novelist,
	// Nuka-Cola Vending Machine, etc.). Runs AFTER zone-change triggers
	// so the permanent is fully processed before sacrifice-specific
	// triggers fire.
	if perm.Card != nil {
		tl := strings.ToLower(strings.Join(perm.Card.Types, " "))
		sacCtx := map[string]interface{}{
			"perm":            perm,
			"card":            perm.Card,
			"controller_seat": perm.Controller,
			"card_name":       cardName,
		}
		if strings.Contains(tl, "artifact") {
			FireCardTrigger(gs, "artifact_sacrificed", sacCtx)
		}
		if strings.Contains(tl, "food") {
			FireCardTrigger(gs, "food_sacrificed", sacCtx)
		}
		if strings.Contains(tl, "creature") {
			FireCardTrigger(gs, "creature_sacrificed", sacCtx)
		}
		sacCtx["to_zone"] = destZone
		FireCardTrigger(gs, "permanent_sacrificed", sacCtx)
		// AST "whenever you sacrifice a <filter>" payoffs — the per_card
		// fan-out above reaches only bespoke handlers; the AST walk reaches
		// every parsed sacrifice trigger (r63 PROGRESSION saturation finding).
		FireSacrificeASTTriggers(gs, perm.Controller, perm)
	}

	// Phase 8: dissolve any Mutate / Meld merge — each constituent card
	// routes individually to destZone per CR §702.139d / §712.3.
	UnmergeOnLeavePlay(gs, perm, destZone)

	return true
}

// ---------------------------------------------------------------------------
// BouncePermanent — return to hand / library
// ---------------------------------------------------------------------------

// BouncePermanent returns a permanent to its owner's hand (or library top/
// bottom if dest is specified). Not a destroy; does not check indestructible.
// Replacement effects and commander redirect apply.
func BouncePermanent(gs *GameState, perm *Permanent, source *Permanent, dest string) bool {
	if gs == nil || perm == nil {
		return false
	}
	if dest == "" {
		dest = "hand"
	}

	if !gs.removePermanent(perm) {
		return false
	}

	gs.UnregisterReplacementsForPermanent(perm)
	gs.UnregisterContinuousEffectsForPermanent(perm)

	gs.LogEvent(Event{
		Kind:   "bounce",
		Seat:   controllerSeat(source),
		Target: perm.Controller,
		Source: sourceName(source),
		Details: map[string]interface{}{
			"target_card": perm.Card.DisplayName(),
			"to":          dest,
			"rule":        "701.8",
		},
	})

	if perm.Controller >= 0 && perm.Controller < len(gs.Seats) && gs.Seats[perm.Controller] != nil {
		gs.Seats[perm.Controller].Turn.PermanentsLeft++
	}

	detachAll(gs, perm)
	ExpireSourceGrants(gs, perm.Timestamp)
	gs.ExpireSourceBoundPolicies(perm)

	markPermanentCeaseIfToken(gs, perm)
	if !perm.IsToken() {
		finalZone := FireZoneChange(gs, perm, perm.Card, perm.Card.Owner, "battlefield", dest)
		FireZoneChangeTriggers(gs, perm, perm.Card, "battlefield", finalZone)
	} else {
		FireZoneChangeTriggers(gs, perm, perm.Card, "battlefield", dest)
	}

	// Phase 8: dissolve any Mutate / Meld merge — each constituent card
	// routes individually to the bounce destination per CR §702.139d /
	// §712.3.
	UnmergeOnLeavePlay(gs, perm, dest)

	return true
}

// ---------------------------------------------------------------------------
// FireZoneChangeTriggers — observer-pattern zone-change triggers
// ---------------------------------------------------------------------------

// FireZoneChangeTriggers scans ALL permanents on the battlefield for triggered
// abilities that match the given zone change. This handles "observer" triggers
// like Blood Artist ("whenever a creature dies"), Grave Pact ("whenever a
// creature you control dies"), and Dictate of Erebos.
//
// It also fires self-triggers from the permanent that just changed zones
// (looking back in time per CR §603.10).
//
// Parameters:
//   - perm:     the permanent that changed zones (may no longer be on battlefield)
//   - card:     the card for that permanent
//   - fromZone: the source zone ("battlefield", "hand", "library", etc.)
//   - toZone:   the final destination zone ("graveyard", "exile", "hand", etc.)
func FireZoneChangeTriggers(gs *GameState, perm *Permanent, card *Card, fromZone, toZone string) {
	fireZoneChangeTriggers(gs, perm, card, fromZone, toZone, nil)
}

func fireZoneChangeTriggers(gs *GameState, perm *Permanent, card *Card, fromZone, toZone string, instruction *exileInstruction) {
	if gs == nil {
		return
	}

	// Ride-along legality validator (phase 3): observe every
	// mover-routed zone change (replacement-application sanity reads
	// battlefield->graveyard arrivals). nil-receiver no-op when off.
	gs.Legality.ObserveZoneChange(gs, perm, card, fromZone, toZone)
	fireWickedRoleLeaves(gs, perm, fromZone, toZone)
	// An Equipment leaving the battlefield becomes unattached from what it
	// equipped (CR 701.3d; equipment_unattached.go).
	if perm != nil && fromZone == "battlefield" && toZone != "battlefield" && perm.AttachedTo != nil &&
		perm.Card != nil && cardHasSubtype(perm.Card, "equipment") && permanentOnBattlefield(gs, perm.AttachedTo) {
		fireBecomesUnattached(gs, perm, perm.AttachedTo)
	}

	// InstanceID Phase 6 — subsystem activation registry per
	// docs/instanceid-system-v2-r60.md §9. Fired before the observer
	// trigger chain so per_card handlers that read MonarchActive /
	// DayNightActive / etc. observe the awakened state on the same
	// tick. Derive the activating seat from the permanent's controller
	// or the card's owner.
	if card != nil {
		seat := -1
		if perm != nil {
			seat = perm.Controller
		} else if card.Owner >= 0 {
			seat = card.Owner
		}
		CheckSubsystemActivation(gs, SubsystemEvent{
			Card:     card,
			Seat:     seat,
			FromZone: fromZone,
			ToZone:   toZone,
		})
	}

	// CR §702.95e — a soulbond pairing ends when either creature leaves the
	// battlefield. Break it here (the LTB chokepoint every battlefield exit —
	// death, exile, bounce, flicker — funnels through), while `perm` still
	// carries its flags, so the surviving partner becomes unpaired again.
	if perm != nil && fromZone == "battlefield" && toZone != "battlefield" {
		UnpairOnLeave(gs, perm)
	}

	// Determine which trigger events match this zone change.
	events := zoneChangeToTriggerEvents(fromZone, toZone)
	// "Creatures entering or dying don't cause abilities to trigger"
	// (Hushbringer): a creature's death triggers nothing — its own "when
	// this dies", observers, "one or more creatures die", undying/persist.
	diesStopped := fromZone == "battlefield" && toZone == "graveyard" && creatureDyingTriggersStopped(gs, perm, card)
	if diesStopped {
		kept := events[:0]
		for _, ev := range events {
			if ev != "die" && ev != "dies" {
				kept = append(kept, ev)
			}
		}
		events = kept
		gs.LogEvent(Event{Kind: "trigger_evaluated", Seat: -1, Target: -1, Source: card.DisplayName(),
			Details: map[string]interface{}{"event": "creature_dies", "skipped": "dying_triggers_stopped"}})
	}
	if len(events) == 0 {
		return
	}

	// CR §603.3b: a single zone change fans out to many simultaneous
	// triggers — self-trigger + observer triggers across all seats + per-card
	// "creature_dies"/"permanent_ltb"/"card_exiled"/"zone_change"/
	// "land_to_graveyard". They must be batched and ordered APNAP + controller-
	// choice rather than each push-and-resolving inline before the next is
	// placed.
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))

	// 1. Fire self-triggers: scan the dying/leaving permanent's own abilities
	//    for matching triggers. Per CR §603.10 we look at the state just before
	//    the zone change (i.e. the permanent's abilities as they were).
	fireSelfZoneChangeTriggers(gs, perm, events, toZone)

	// 2. Fire observer triggers: scan all permanents on the battlefield for
	//    triggered abilities that watch for this zone-change event.
	fireObserverZoneChangeTriggers(gs, perm, card, events, fromZone, toZone)
	// "Whenever an enchantment you control is put into a graveyard from the
	// battlefield" (ally_type_to_graveyard.go).
	if fromZone == "battlefield" && toZone == "graveyard" {
		fireAllyTypeToGraveyardTriggers(gs, perm, card)
	}

	// 3. Fire the per-card hook trigger system for "creature_dies" / "permanent_ltb".
	// CR §700.4: "dies" = "is put into a graveyard from the battlefield."
	if fromZone == "battlefield" && toZone == "graveyard" {
		if !diesStopped && perm != nil && (perm.IsCreature() || (card != nil && cardHasType(card, "creature"))) {
			FireCardTrigger(gs, "creature_dies", map[string]interface{}{
				"perm":            perm,
				"card":            card,
				"controller_seat": perm.Controller,
				"to_zone":         toZone,
			})
			// "Whenever one or more [other] creatures die" (dies_group_triggers.go).
			fireDiesGroupTriggers(gs, perm)
			// CR §702.46 — Soulshift: return a Spirit from graveyard to hand.
			CheckSoulshift(gs, perm)
			// CR §702.92 / §702.93 — Persist / Undying return-on-death. Each
			// runs its own LKI counter check; undying is checked first, so a
			// creature with BOTH returns exactly once (the sibling then finds
			// the card already gone from the graveyard and no-ops).
			CheckUndying(gs, perm)
			CheckPersist(gs, perm)
			// CR 702.43a — Modular: move the +1/+1 counters onto an
			// artifact creature.
			CheckModularDeath(gs, perm)
			// CR §702.135 — Afterlife: on death (battlefield→graveyard
			// specifically), create N 1/1 W/B Spirit flyers. Uses the dying
			// card's printed N (LKI). Benign token creation, mirrors the
			// undying/persist dies-chokepoint wiring.
			if n := AfterlifeN(perm.Card); n > 0 {
				TriggerAfterlife(gs, perm, n)
			}
			// CR §702.152b — blitz "When this creature dies, draw a card."
			// Keyed on the blitz flag (ApplyBlitz), fires from this canonical
			// dies-chokepoint so it triggers on any death (combat / removal /
			// the §702.152 end-step sacrifice) exactly once.
			CheckBlitzDeathDraw(gs, perm)
		}
	} else if fromZone == "battlefield" && toZone != "graveyard" {
		// A creature left the battlefield but a §614 replacement redirected
		// the destination away from graveyard (Rest in Peace → exile,
		// Anafenza → exile, Leyline of the Void → exile, Tergrid →
		// hand/library, commander §903.9b → command_zone, etc.). Per CR
		// §700.4 "dies" means battlefield → graveyard specifically, so the
		// dies trigger is correctly NOT fired. But the dispatcher still
		// saw and acknowledged the death event — emit a trigger_evaluated
		// marker so the TriggerCompleteness invariant has a follow-up
		// event. Without this, the invariant flags every
		// destroy-under-RIP as "trigger-bearer on battlefield, no
		// subsequent trigger event found" (Loki r60 round 3 game 4512
		// Gerrard cluster).
		isCreature := false
		if perm != nil && perm.IsCreature() {
			isCreature = true
		} else if card != nil && cardHasType(card, "creature") {
			isCreature = true
		}
		if isCreature {
			seat := -1
			if perm != nil {
				seat = perm.Controller
			} else if card != nil {
				seat = card.Owner
			}
			name := ""
			if card != nil {
				name = card.DisplayName()
			}
			gs.LogEvent(Event{
				Kind:   "trigger_evaluated",
				Seat:   seat,
				Target: -1,
				Source: name,
				Details: map[string]interface{}{
					"event":   "creature_dies",
					"skipped": "destination_not_graveyard",
					"to_zone": toZone,
					"rule":    "700.4",
				},
			})
		}
	}
	if fromZone == "battlefield" && perm != nil {
		FireCardTrigger(gs, "permanent_ltb", map[string]interface{}{
			"perm":            perm,
			"card":            card,
			"controller_seat": perm.Controller,
			"to_zone":         toZone,
		})
		// §406.7 / ExileLinkageIntegrity (r63 STATE_INTEGRITY frontier,
		// seed-1337 Heliod orphan): a source that stamped a recast /
		// permanent-exile tag onto cards in exile — Transcendent Dragon's
		// counter-and-exile, Smirking Spelljacker, River Song's Diary,
		// Knowledge Pool, all of which write card.ExiledByTimestamp
		// directly and never form an LTBReturn link — leaves those tags
		// DANGLING when it leaves the battlefield via a normal LTB path.
		// The card is correctly, permanently exiled (nothing returns),
		// but the orphaned-linked-exile backstop reads the stale
		// timestamp as a missed LTB return and fires every tick from
		// then on. The §800.4a elimination path already calls
		// ClearLinkedExileTagsForSource (zone_cast.go); mirror it on the
		// normal LTB exit. LTBReturn sources (Banisher Priest family,
		// Hostage Taker) own their return semantics via
		// ReturnLinkedExile — skip them so a GENUINELY-missed return
		// still trips the invariant rather than being silently swept.
		if perm.LinkageKind != LTBReturn {
			ClearLinkedExileTagsForSource(gs, perm.Timestamp)
		}
		// §406.7 LTB-return safety net (r63 firespot, Loki game 630). The
		// permanent_ltb trigger above is the normal return path for the
		// Banisher Priest / Oblivion Ring family. But that per-card trigger
		// can fail to run its return when the source's controller is leaving
		// the game in the SAME SBA cycle: the trigger is pushed to the stack
		// as a controller-owned item, then §800.4a purges it (or the
		// self-dispatch identity check misses) before it resolves — orphaning
		// the prisoner (owned by a SURVIVING player) in exile forever. Since
		// PushPerCardTrigger resolves inline, by this point a successful
		// return has already drained LinkedExile; a STILL-populated
		// LTBReturn slice means the return was lost. Perform it directly so
		// the card goes back to its owner instead of being stranded.
		// A source whose exile the AST path linked (exile_until_leaves.go:
		// "until this leaves the battlefield", or Journey to Nowhere's
		// linked return) gives the cards back now (CR 610.3, 610.3c).
		if perm.LinkageKind == LTBReturn && len(perm.LinkedExile) > 0 &&
			perm.Flags != nil && perm.Flags[flagLinkedExileReturnOnLeave] > 0 {
			ReturnLinkedExile(gs, perm, "battlefield")
		}
		if perm.LinkageKind == LTBReturn && len(perm.LinkedExile) > 0 {
			ReturnLinkedExilesOnSourceLeave(gs, perm)
		}
	}

	// 4. Fire "card_exiled" when a permanent is exiled from the battlefield.
	//    Non-battlefield→exile is handled in MoveCard (zone_move.go).
	//    Used by The War Doctor, Syr Vondam Sunstar Exemplar.
	if toZone == "exile" && card != nil {
		exileSeat := -1
		if perm != nil {
			exileSeat = perm.Controller
		} else if card.Owner >= 0 {
			exileSeat = card.Owner
		}
		FireCardTrigger(gs, "card_exiled", map[string]interface{}{
			"seat":      exileSeat,
			"card":      card.DisplayName(),
			"from_zone": fromZone,
			"source":    "effect",
		})
	}

	// 5. Notify per-card observers of the zone change. MoveCard can also
	// emit a reason-specific zone_change for a non-battlefield move. The
	// owner and token fields identify this notification for observers that
	// count physical cards arriving in a graveyard.
	if card != nil {
		zcSeat := -1
		if perm != nil {
			zcSeat = perm.Controller
		} else if card.Owner >= 0 {
			zcSeat = card.Owner
		}
		FireCardTrigger(gs, "zone_change", map[string]interface{}{
			"seat":       zcSeat,
			"owner_seat": card.Owner,
			"is_token":   perm != nil && perm.IsToken(),
			"card":       card.DisplayName(),
			"card_data":  card,
			"from_zone":  fromZone,
			"to_zone":    toZone,
			"source":     "effect",
		})
	}

	if toZone == "exile" && (fromZone == "graveyard" || fromZone == "battlefield") &&
		card != nil && (perm == nil || !perm.IsToken()) {
		if instruction == nil {
			exileInstruction{count: 1}.fire(gs)
		} else {
			instruction.count++
		}
	}

	// 6. Fire "land_to_graveyard" for any land card entering a graveyard from
	//    any zone (CR §702 Gitrog Monster pattern: "whenever one or more land
	//    cards are put into your graveyard from anywhere").
	//    owner_seat is available only when perm != nil (permanent leaving
	//    battlefield) or when called via MoveCard (nil perm, card carries
	//    Owner). We derive the seat from perm.Controller when perm != nil,
	//    otherwise fall through — callers using MoveCard pass ownerSeat
	//    explicitly via FireZoneChangeTriggers' perm==nil path; in that case
	//    card.Owner holds the seat index.
	if toZone == "graveyard" && card != nil && cardHasType(card, "land") {
		ownerSeat := -1
		if perm != nil {
			ownerSeat = perm.Controller
		} else if card.Owner >= 0 {
			ownerSeat = card.Owner
		}
		FireCardTrigger(gs, "land_to_graveyard", map[string]interface{}{
			"card":       card,
			"owner_seat": ownerSeat,
			"from_zone":  fromZone,
			"to_zone":    toZone,
		})
	}

	// CR §712.4 / §711.4: a transforming DFC has only its FRONT-face
	// characteristics in every zone other than the battlefield. A flipped
	// (back-face-up) permanent leaving the battlefield must revert to its
	// front face in the destination zone. Done LAST so the self / observer
	// / per-card LTB triggers above still saw the back-face last-known
	// information (CR §603.10). No-op for non-transformed permanents.
	if perm != nil && fromZone == "battlefield" && toZone != "battlefield" {
		RevertTransformedDFCToFrontFace(gs, perm)
		revertModalMergedAST(perm.Card) // #1305
		revertBorrowedActivated(perm)
		// A copy effect ends as the permanent leaves (CR 707.2, 400.7): the
		// card that arrives is the real card, not the copy it was showing
		// (becomes_copy.go, clones).
		revertCopyCardOnLeave(gs, perm, toZone)
	}
}

// revertCopyCardOnLeave puts perm's real card in place of the copy card in
// the zone it went to.
func revertCopyCardOnLeave(gs *GameState, perm *Permanent, toZone string) {
	if gs == nil || perm == nil || perm.OriginalCard == nil || perm.Card == nil || perm.OriginalCard == perm.Card || perm.IsToken() {
		return
	}
	owner := perm.OriginalCard.Owner
	if owner < 0 || owner >= len(gs.Seats) || gs.Seats[owner] == nil {
		return
	}
	s := gs.Seats[owner]
	var zone *[]*Card
	switch toZone {
	case "graveyard":
		zone = &s.Graveyard
	case "exile":
		zone = &s.Exile
	case "hand":
		zone = &s.Hand
	case "library":
		zone = &s.Library
	default:
		return
	}
	for i, c := range *zone {
		if c == perm.Card {
			(*zone)[i] = perm.OriginalCard
			return
		}
	}
}

// zoneChangeToTriggerEvents maps a (fromZone, toZone) pair to the set of
// trigger event strings that should fire.
func zoneChangeToTriggerEvents(fromZone, toZone string) []string {
	var events []string

	// "dies" = battlefield → graveyard (CR §700.4)
	if fromZone == "battlefield" && toZone == "graveyard" {
		events = append(events, "die", "dies")
	}

	// "leaves the battlefield" = battlefield → any zone
	if fromZone == "battlefield" {
		events = append(events, "ltb", "leaves_battlefield", "leave_battlefield")
	}

	// "put into graveyard from anywhere"
	if toZone == "graveyard" {
		events = append(events, "put_into_graveyard")
	}

	// "exiled"
	if toZone == "exile" {
		events = append(events, "exiled")
	}

	return events
}

// isUntypedModification: an effect the exporter left as untyped text.
func isUntypedModification(e gameast.Effect) bool {
	m, ok := e.(*gameast.ModificationEffect)
	return ok && m != nil && m.ModKind == "untyped_effect"
}

// fireSelfZoneChangeTriggers fires triggers on the permanent itself (looking
// back in time per CR §603.10). E.g. "When Kokusho dies, each opponent
// loses 5 life and you gain life equal to the life lost this way."
func fireSelfZoneChangeTriggers(gs *GameState, perm *Permanent, events []string, toZone string) {
	if perm == nil || perm.Card == nil || perm.Card.AST == nil {
		return
	}

	for _, ab := range perm.Card.AST.Abilities {
		trig, ok := ab.(*gameast.Triggered)
		if !ok {
			// Death-class ability-word triggers (Hellbent "when this creature
			// dies, if you have no cards in hand, …" — Slaughterhouse Bouncer):
			// the inner *Triggered is hidden inside a Static{ability_word}
			// wrapper that this top-level *Triggered scan skips, so the ability
			// was inert (dead-dispatch sweep r63 #5). Unwrap it so it fires on
			// the bearer's own death — gated below by the event match,
			// isSelfTrigger, and the per_card double-fire guard exactly like a
			// plain self-death trigger. The ability-word CONDITION ("no cards
			// in hand") rides inside the effect as a Conditional node and is
			// evaluated at resolution, so unwrapping fires it correctly-gated;
			// the §603.10 last-known-information push below is unchanged.
			trig = unwrapAbilityWordTriggered(ab)
		}
		if trig == nil || trig.Effect == nil {
			continue
		}

		trigEvent := strings.ToLower(strings.TrimSpace(trig.Trigger.Event))
		if isDualLeaveEvent(trigEvent) {
			// "whenever this creature or another <X> leaves the
			// battlefield [without dying] / is returned to your hand":
			// the bearer's own exit (#1483).
			if trig.Trigger.Actor != nil || !EventMatchesAny("ltb", events) ||
				!dualLeaveMatches(trig, perm, perm, toZone, true) {
				continue
			}
		} else {
			if !EventMatchesAny(trigEvent, events) {
				continue
			}

			// Check if the trigger is self-referencing ("this creature",
			// "this permanent", or has no actor filter).
			if !isSelfTrigger(trig) {
				continue
			}
		}

		// Judge r63 double-fire gate: per_card owns this card's dies
		// trigger (Worldspine Wurm…) — FireCardTrigger("creature_dies")
		// in the caller dispatches the handler; pushing the AST effect
		// too resolves the ability twice.
		if EventEquals(trigEvent, "die") &&
			PerCardOwnsTrigger(perm.Card.DisplayName(), "creature_dies", "dies") {
			continue
		}
		// Same for a leaves-the-battlefield ability the exporter left as
		// untyped text that a per_card permanent_ltb handler implements
		// (Skyclave Apparition's Illusion, tape r16 g1503): the AST push
		// would only resolve the text as an untyped_effect that does
		// nothing.
		if EventEquals(trigEvent, "ltb") && isUntypedModification(trig.Effect) &&
			PerCardOwnsTrigger(perm.Card.DisplayName(), "permanent_ltb") {
			continue
		}

		// Push the trigger onto the stack. We create a phantom permanent
		// since the original is no longer on the battlefield but we need
		// a source for controller + card reference on the stack item.
		// The phantom carries the counters the creature died with: "it
		// deals damage equal to its power" reads the last known power
		// (Heartfire Hero's +1/+1 counters), not the printed one.
		lkiCounters := make(map[string]int, len(perm.Counters))
		for k, v := range perm.Counters {
			lkiCounters[k] = v
		}
		// It also remembers what it was attached to: "that creature's
		// controller sacrifices it" (Animate Dead) names the creature the
		// Aura enchanted as it left (CR 608.2h).
		PushTriggeredAbility(gs, &Permanent{
			Card:       perm.Card,
			Controller: perm.Controller,
			Owner:      perm.Owner,
			Timestamp:  perm.Timestamp,
			Flags:      lkiCreatureSuppressionFlags(perm),
			Counters:   lkiCounters,
			AttachedTo: perm.AttachedTo,
		}, trig.Effect)
		if gs.CheckEnd() {
			return
		}
	}
}

// fireObserverZoneChangeTriggers scans all permanents on the battlefield for
// triggered abilities that match the zone-change event. E.g. Blood Artist
// ("whenever a creature dies") or Grave Pact ("whenever a creature you
// control dies").
//
// Per CR §101.4 (APNAP ordering), observer triggers are processed in
// APNAP order: active player's triggers go on the stack first (resolve
// last due to LIFO), then each other player in turn order.
func fireObserverZoneChangeTriggers(gs *GameState, dyingPerm *Permanent, dyingCard *Card, events []string, fromZone, toZone string) {
	if gs == nil {
		return
	}

	apnapOrder := APNAPOrder(gs)
	for _, seatIdx := range apnapOrder {
		seat := gs.Seats[seatIdx]
		if seat == nil {
			continue
		}
		// Snapshot because triggers may modify the battlefield.
		perms := make([]*Permanent, len(seat.Battlefield))
		copy(perms, seat.Battlefield)
		// CR 603.10a: a permanent that left the battlefield in the same
		// simultaneous event still sees this one leave.
		if fromZone == "battlefield" {
			for _, p := range LeaveGroupDeparted(gs) {
				if p.Controller == seatIdx {
					perms = append(perms, p)
				}
			}
		}

		for _, observer := range perms {
			if observer == nil || observer.Card == nil || observer.Card.AST == nil {
				continue
			}
			// Skip the dying permanent itself — self-triggers already handled.
			if observer == dyingPerm {
				continue
			}

			for _, ab := range observer.Card.AST.Abilities {
				trig, ok := ab.(*gameast.Triggered)
				if !ok || trig.Effect == nil {
					continue
				}

				trigEvent := strings.ToLower(strings.TrimSpace(trig.Trigger.Event))
				// "whenever a creature an opponent controls dies" is filed
				// under opp_creature_event (aliased to etb), so it never met
				// a death (observer_raw_dispatch.go; Massacre Girl, Known
				// Killer, tape r7 g602).
				if trigEvent == "opp_creature_event" && isOpponentCreatureDiesRaw(trig.Raw) {
					trigEvent = "creature_dies"
				}
				if !EventMatchesAny(trigEvent, events) && !isDualLeaveEvent(trigEvent) {
					continue
				}
				// ally_type_to_graveyard.go owns this event.
				if trigEvent == allyTypeToGraveyardEvent {
					continue
				}

				// nil-Actor observer-death triggers ("whenever a/another
				// creature you control dies"): the parser drops the actor
				// phrase, so isSelfTrigger / observerTriggerMatches (which
				// require a non-nil Actor) skipped EVERY bare ally-death
				// payoff — they were silent. Match from the raw wording on a
				// real §700.4 death (battlefield → graveyard). r63 PROGRESSION
				// saturation fix; mirrors the observer-ETB raw dispatch.
				// "Whenever one or more ... die" fires once per group from
				// dies_group_triggers.go, not once per creature here.
				if isDiesGroupTrigger(trig) {
					continue
				}
				// The wordings deathSpecFromRaw refuses, and "is put into a
				// graveyard from the battlefield" observers, are read by the
				// actor grammar (graveyard_actor.go): Athreos, Prince of
				// Thralls, Teysa, Soulcatcher, Kothophed ...
				gyActorEvent := isObserverDeathEvent(trigEvent) || EventEquals(trigEvent, "put_into_graveyard")
				if trig.Trigger.Actor == nil && gyActorEvent && fromZone == "battlefield" && toZone == "graveyard" {
					if _, known := deathSpecFromRaw(trig.Raw); !known || !isObserverDeathEvent(trigEvent) {
						if a, ok := parseGraveyardActor(trig.Raw); ok && graveyardActorMatches(gs, a, observer, dyingPerm) &&
							!PerCardOwnsTrigger(observer.Card.DisplayName(), "creature_dies", "dies") {
							withTriggerEventObject(gs, dyingPerm, func() {
								PushTriggeredAbilityNode(gs, observer, trig)
							})
							if gs.CheckEnd() {
								return
							}
						}
						if isObserverDeathEvent(trigEvent) {
							continue
						}
					}
				}
				if trig.Trigger.Actor == nil && isObserverDeathEvent(trigEvent) &&
					fromZone == "battlefield" && toZone == "graveyard" {
					if !observerDeathMatchesByRaw(trig, observer, dyingPerm) {
						continue
					}
					if HasTriggerHook != nil &&
						HasTriggerHook(observer.Card.DisplayName(), "creature_dies") {
						continue
					}
					// Intervening "if its toughness was less than N" (CR
					// 603.4): checked as it triggers too.
					if ok, holds := diedObjectStatGate(trig.Raw, dyingPerm); ok && !holds {
						continue
					}
					// #1290: "its toughness" is the creature that died.
					withTriggerEventObject(gs, dyingPerm, func() {
						PushTriggeredAbilityNode(gs, observer, trig)
					})
					if gs.CheckEnd() {
						return
					}
					continue
				}

				// "whenever this creature or another <X> dies": the
				// bearer's own death went through the self walk; here
				// another <X> died.
				if trig.Trigger.Actor == nil && trigEvent == "die_or_another" {
					if fromZone != "battlefield" || toZone != "graveyard" ||
						!observerDualDeathMatches(trig, observer, dyingPerm) {
						continue
					}
					if HasTriggerHook != nil &&
						HasTriggerHook(observer.Card.DisplayName(), "creature_dies") {
						continue
					}
					withTriggerEventObject(gs, dyingPerm, func() {
						PushTriggeredAbilityNode(gs, observer, trig)
					})
					if gs.CheckEnd() {
						return
					}
					continue
				}

				// "whenever this creature or another <X> leaves the
				// battlefield / is returned to your hand": another <X>
				// left (#1483). The bearer's own exit is the self walk's.
				if isDualLeaveEvent(trigEvent) {
					if trig.Trigger.Actor != nil || fromZone != "battlefield" ||
						!dualLeaveMatches(trig, observer, dyingPerm, toZone, false) {
						continue
					}
					withTriggerEventObject(gs, dyingPerm, func() {
						PushTriggeredAbilityNode(gs, observer, trig)
					})
					if gs.CheckEnd() {
						return
					}
					continue
				}

				// Must NOT be a self-trigger (those were handled above).
				if isSelfTrigger(trig) {
					continue
				}

				// Check if the dying permanent matches the trigger's actor filter.
				if !observerTriggerMatches(trig, observer, dyingPerm, dyingCard) {
					continue
				}

				withTriggerEventObject(gs, dyingPerm, func() {
					PushTriggeredAbilityNode(gs, observer, trig)
				})
				if gs.CheckEnd() {
					return
				}
			}
		}
	}
}

// isSelfTrigger returns true if the triggered ability is self-referencing
// (e.g. "When THIS creature dies" or has no explicit actor, or uses "self"
// / "this" reference).
func isSelfTrigger(trig *gameast.Triggered) bool {
	if trig.Trigger.Actor == nil {
		// Observer-class event NAMES carry their semantics even though
		// the parser drops the actor phrase (r63 observer dispatch fix —
		// see observer_raw_dispatch.go): "tribe_you_control_etb",
		// "cast_filtered", etc. are never self-triggers. Dual events
		// ("etb_or_another") keep self-trigger status — their ally half
		// fires from the observer walks.
		e := strings.ToLower(strings.TrimSpace(trig.Trigger.Event))
		if observerOnlyEvents[e] {
			return false
		}
		// No actor filter → self-trigger by convention (e.g. "When this
		// creature dies").
		return true
	}
	base := strings.ToLower(trig.Trigger.Actor.Base)
	return base == "self" || base == "this" || base == "this_creature" ||
		base == "this_permanent" || base == "it"
}

// observerTriggerMatches checks if the dying permanent matches an observer
// trigger's actor filter. E.g. Blood Artist's filter is "a creature" — so
// any creature dying matches. Grave Pact's filter might be "a creature you
// control" — which only matches creatures the observer's controller controls.
func observerTriggerMatches(trig *gameast.Triggered, observer *Permanent, dying *Permanent, dyingCard *Card) bool {
	if trig.Trigger.Actor == nil {
		return false // no actor = self-trigger, handled elsewhere
	}
	if !actorQualifiersAllow(trig.Trigger.Actor, observer, dying) {
		return false
	}

	base := strings.ToLower(trig.Trigger.Actor.Base)

	// "a creature" / "creature" / "another creature"
	if base == "creature" || base == "a_creature" || base == "another_creature" {
		if dying == nil || dyingCard == nil {
			return false
		}
		if !dying.IsCreature() && !cardHasType(dyingCard, "creature") {
			return false
		}
		// "another creature" — must be different from observer
		if base == "another_creature" && dying == observer {
			return false
		}
		// Check controller constraint if present.
		ctrl := strings.ToLower(trig.Trigger.Actor.Quantifier)
		if ctrl == "" {
			ctrl = strings.ToLower(trig.Trigger.Controller)
		}
		if ctrl == "you" || ctrl == "you_control" {
			if dying.Controller != observer.Controller {
				return false
			}
		}
		return true
	}

	// "a permanent" / "permanent"
	if base == "permanent" || base == "a_permanent" || base == "another_permanent" {
		if base == "another_permanent" && dying == observer {
			return false
		}
		ctrl := strings.ToLower(trig.Trigger.Controller)
		if ctrl == "you" || ctrl == "you_control" {
			if dying != nil && dying.Controller != observer.Controller {
				return false
			}
		}
		return true
	}

	// "a nontoken creature" — common for aristocrats
	if base == "nontoken_creature" || base == "a_nontoken_creature" {
		if dying == nil || dyingCard == nil {
			return false
		}
		if dying.IsToken() {
			return false
		}
		if !dying.IsCreature() && !cardHasType(dyingCard, "creature") {
			return false
		}
		return true
	}

	// Generic fallback: if the filter base matches a type on the dying card,
	// accept it. This catches "artifact", "enchantment", etc.
	if dying != nil && dying.hasType(base) {
		return true
	}
	if dyingCard != nil && cardHasType(dyingCard, base) {
		return true
	}

	return false
}

// ---------------------------------------------------------------------------
// Target legality check helpers (for P0 #2)
// ---------------------------------------------------------------------------

// CheckTargetLegality verifies that the targets on a stack item are still
// legal per CR §608.2b. Returns:
//   - allIllegal: true if ALL targets are illegal (spell fizzles)
//   - legalTargets: the subset of targets that are still legal
func CheckTargetLegality(gs *GameState, item *StackItem) (allIllegal bool, legalTargets []Target) {
	if gs == nil || item == nil || len(item.Targets) == 0 {
		return false, item.Targets
	}

	anyLegal := false
	for _, t := range item.Targets {
		if isTargetStillLegal(gs, item, t) {
			legalTargets = append(legalTargets, t)
			anyLegal = true
		}
	}

	if !anyLegal {
		return true, nil
	}
	return false, legalTargets
}

// stackItemSourceCard returns the spell/ability source card to use for
// CR §608.2b protection / hexproof / hexproof-from-color resolution
// checks. For spells the card IS the source; for triggered or activated
// abilities the source is the controller's permanent (whose card prints
// the colors / quality the protection check reads).
func stackItemSourceCard(item *StackItem) *Card {
	if item == nil {
		return nil
	}
	if item.Source != nil && item.Source.Card != nil {
		return item.Source.Card
	}
	return item.Card
}

// isTargetStillLegal checks if a single target is still valid at
// resolution per CR §608.2b. For permanent targets this means both
// (a) the permanent must still be on the battlefield AND (b) it must
// still pass the same source-aware targeting check the announcement
// step ran via ValidateTargetsAtAnnouncement → CanBeTargetedByCombat
// (shroud, hexproof, hexproof-from-color, protection-from-color). The
// pre-r60 implementation only checked battlefield presence — so a
// creature that acquired hexproof / shroud / protection AFTER being
// targeted but BEFORE the spell resolved silently kept its illegally-
// late-protected status off the resolution. Lightning Bolt at Grizzly
// Bears, then Bears gets Mother of Runes-bestowed protection from red
// in response: pre-fix Bolt resolved anyway; post-fix it fizzles per
// §608.2b.
func isTargetStillLegal(gs *GameState, item *StackItem, t Target) bool {
	if item != nil && graveyardReturnRoll(item.Effect) {
		return graveyardRollTargetStillLegal(gs, item, t)
	}
	switch t.Kind {
	case TargetKindSeat:
		// Player targets: valid if the player is still alive.
		if t.Seat < 0 || t.Seat >= len(gs.Seats) {
			return false
		}
		s := gs.Seats[t.Seat]
		return s != nil && !s.Lost && !s.LeftGame
	case TargetKindPermanent:
		// Permanent targets: valid if still on the battlefield AND still
		// passing the source-aware targeting check. The latter catches
		// hexproof / shroud / protection acquired AFTER announcement but
		// BEFORE resolution — exactly the §608.2b "still legal at
		// resolution" requirement.
		if t.Permanent == nil {
			return false
		}
		// CR §702.26a — a permanent that phased out after being targeted is
		// treated as though it doesn't exist: it's an illegal target at
		// resolution, so the spell/ability fizzles (handled by the all-illegal
		// check upstream). permanentOnBattlefield alone doesn't catch this —
		// the phased-out permanent is still in the battlefield slice.
		if t.Permanent.PhasedOut {
			return false
		}
		if !permanentOnBattlefield(gs, t.Permanent) {
			return false
		}
		if item != nil {
			if hasCreatureCounterTargets(item) && !gs.IsCreatureOf(t.Permanent) {
				return false
			}
			src := stackItemSourceCard(item)
			if src != nil && !CanBeTargetedByCombat(gs, t.Permanent, item.Controller, src) {
				return false
			}
			// CR §608.2b — re-validate against the spell/ability's target
			// FILTER, not just shroud/hexproof/protection. A target that has
			// become an illegal TYPE ("target creature" on a permanent that's
			// no longer a creature — animated land that stopped being a
			// creature), lost a required state ("target tapped creature" that
			// untapped, "target attacking creature" that stopped attacking), or
			// changed controller ("target creature you don't control" that you
			// now control) is illegal at resolution. The filter is taken from
			// the curated single-target effect set (requiredTargetFilter); the
			// announcement-time target was picked through the same
			// matchesPermanent / matchesControl gates, so an UNCHANGED target
			// still passes and only a genuinely-changed one fizzles. Non-curated
			// effects (ok==false) keep the prior behavior (no filter re-check).
			if filter, ok := requiredTargetFilter(item); ok {
				if !matchesPermanentIn(gs, filter, t.Permanent) {
					return false
				}
				if !matchesControl(filter, t.Permanent.Controller, item.Controller) {
					return false
				}
			}
		}
		return true
	case TargetKindStackItem:
		// Stack targets: valid if the item is still on the stack.
		if t.Stack == nil {
			return false
		}
		for _, si := range gs.Stack {
			if si == t.Stack {
				return true
			}
		}
		return false
	default:
		// Unknown target kind — conservatively treat as legal.
		return true
	}
}

// ValidateTargetsAtAnnouncement enforces CR §115.2 / §601.2c / §602.2b /
// §603.3d at the moment a spell or ability is put on the stack. It is the
// defense-in-depth gate behind PickTarget — every CastSpell and
// ActivateAbility entry point routes through this so a buggy or
// fuzz-generated caller cannot smuggle a hexproof/shroud/protection
// target past announcement.
//
// Checks performed per target:
//   - TargetKindSeat: seat exists, not Lost, not LeftGame.
//   - TargetKindPermanent: permanent on battlefield AND passes
//     CanBeTargetedByCombat (shroud, hexproof, hexproof-from-color,
//     protection-from-color).
//   - TargetKindStackItem: item still on the stack and is NOT itself
//     (CR §115.5: "A spell or ability on the stack is an illegal target
//     for itself.")
//
// Returns nil if every supplied target is legal; otherwise returns a
// *CastError. CR §601.2e: "If the proposed spell is illegal, the game
// returns to the moment before the casting of that spell was proposed."
//
// `selfStackItem` is the StackItem for the announcement-in-progress
// (or nil for casts that haven't constructed their item yet) so the
// §115.5 self-target check can fire.
func ValidateTargetsAtAnnouncement(gs *GameState, controller int, sourceCard *Card, targets []Target, selfStackItem *StackItem) error {
	if gs == nil || len(targets) == 0 {
		return nil
	}
	for _, t := range targets {
		switch t.Kind {
		case TargetKindSeat:
			if t.Seat < 0 || t.Seat >= len(gs.Seats) {
				return &CastError{Reason: "target_illegal_seat"}
			}
			s := gs.Seats[t.Seat]
			if s == nil || s.Lost || s.LeftGame {
				return &CastError{Reason: "target_illegal_seat"}
			}
		case TargetKindPermanent:
			if t.Permanent == nil || !permanentOnBattlefield(gs, t.Permanent) {
				return &CastError{Reason: "target_illegal_permanent"}
			}
			if !CanBeTargetedByCombat(gs, t.Permanent, controller, sourceCard) {
				return &CastError{Reason: "target_protected"}
			}
		case TargetKindStackItem:
			if t.Stack == nil {
				return &CastError{Reason: "target_illegal_stack"}
			}
			if selfStackItem != nil && t.Stack == selfStackItem {
				return &CastError{Reason: "target_self_illegal"}
			}
			found := false
			for _, si := range gs.Stack {
				if si == t.Stack {
					found = true
					break
				}
			}
			if !found {
				return &CastError{Reason: "target_illegal_stack"}
			}
		}
	}
	return nil
}
