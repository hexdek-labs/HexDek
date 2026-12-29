package gameengine

// Damage prevention framework — CR §615.
//
// Comp-rules citations:
//
//   §615.1  — "Some continuous effects are prevention effects.
//             Like replacement effects, prevention effects apply
//             continuously as events happen."
//   §615.7  — "If damage would be dealt to a player or permanent
//             by two or more applicable prevention effects, the
//             player or controller of the permanent chooses which
//             one to apply."
//   §702.16d — Protection prevents damage from sources of the
//              protected quality.
//
// This file provides:
//
//   - PreventionShield struct — "prevent the next N damage"
//   - PreventDamage(gs, target, amount, source) — returns actual damage
//   - AddPreventionShield / RemovePreventionShield
//
// Integration: called from applyDamage (resolve.go) and
// applyCombatDamageToPlayer / applyCombatDamageToCreature (combat.go).

import (
	"fmt"
	"strings"
)

// PreventionShield represents a "prevent the next N damage" effect.
// Stored on Seat.Flags or Permanent.Flags as a structured shield.
// For simplicity in the MVP, we use a slice on GameState.
type PreventionShield struct {
	// TargetSeat is the seat being shielded (-1 for permanent shields).
	TargetSeat int
	// TargetPerm is the permanent being shielded (nil for seat shields).
	TargetPerm *Permanent
	// Amount is the remaining damage to prevent. 0 or negative means
	// the shield is exhausted. -1 means "prevent all damage" (infinite).
	Amount int
	// SourceFilter restricts which sources are prevented. Empty means all.
	// Valid values: "all", a color code ("R", "U", etc.).
	SourceFilter string
	// SourceCard is the card name that created this shield (for logging).
	SourceCard string
	// OneShot is true for shields consumed after a single application
	// (e.g. "prevent the next 3 damage"). False for persistent shields
	// like "prevent all damage that would be dealt to you" (Teferi's
	// Protection).
	OneShot bool
	// Consumed is set after a one-shot shield is fully used.
	Consumed bool
	// ExpiresEndOfTurn marks a shield whose printed wording bounds it to
	// the current turn — "prevent the next N damage that would be dealt
	// to X THIS TURN", which is the wording essentially every one-shot
	// prevention effect uses. Reaped by ExpirePreventionShields at the
	// cleanup step.
	//
	// r179 — before this field there was NO duration on a shield at all
	// and cleanupShields removed only Consumed ones, so a "this turn"
	// shield that was never fully used persisted for the REST OF THE
	// GAME. Rasputin Dreamweaver is the live case: its printed text is
	// "Prevent the next 1 damage that would be dealt to Rasputin this
	// turn", it has seven dream counters, and each unused activation left
	// a permanent shield behind.
	//
	// Left FALSE for shields with their own expiry mechanism. The One
	// Ring's is "until your next turn" and its delayed trigger marks its
	// own shields Consumed at that boundary, so reaping it at end of turn
	// would cut its protection short by a full turn cycle.
	ExpiresEndOfTurn bool
	// CreatedTurn is gs.Turn at AddPreventionShield time, so the cleanup
	// sweep can tell a shield created THIS turn from one that has already
	// survived a boundary.
	CreatedTurn int
	// CombatOnly limits the shield to combat damage.
	CombatOnly bool
	// OthersSourcesOnly limits the shield to sources its player doesn't
	// control (Comeuppance).
	OthersSourcesOnly bool
	// OnlySource limits the shield to one source (Deflecting Palm's "a
	// source of your choice"). Nil means any source.
	OnlySource *Permanent
	// NextInstance uses the shield up the first time it prevents damage,
	// however much that was.
	NextInstance bool
	// AfterPrevent runs once the damage has been prevented ("if damage is
	// prevented this way, ..."; CR 615.5). src can be nil.
	AfterPrevent func(gs *GameState, src *Permanent, amount int)
}

// PlayerDamagePrevention describes a static effect that can prevent all the
// remaining damage to a player and perform an additional action afterward.
type PlayerDamagePrevention struct {
	Source      *Permanent
	AfterDamage func(*GameState, int)
}

// PreventDamageToPlayer offers eligible prevention effects to the affected
// player through the replacement dispatcher. After each application only
// effects that can still prevent damage remain applicable.
func PreventDamageToPlayer(gs *GameState, targetSeat int, amount int, src *Permanent) int {
	return preventDamageToPlayer(gs, targetSeat, amount, src, false)
}

func preventDamageToPlayer(gs *GameState, targetSeat int, amount int, src *Permanent, combat bool) int {
	if gs == nil || amount <= 0 || targetSeat < 0 || targetSeat >= len(gs.Seats) {
		return amount
	}
	seat := gs.Seats[targetSeat]
	if seat == nil {
		return amount
	}

	const eventType = "would_prevent_player_damage"
	var after []func()
	var effects []*ReplacementEffect
	add := func(id string, source *Permanent, apply func(*GameState, *ReplEvent)) {
		effect := &ReplacementEffect{
			HandlerID:      id,
			EventType:      eventType,
			ControllerSeat: targetSeat,
			Category:       CategoryOther,
			SourcePerm:     source,
			Applies:        func(_ *GameState, event *ReplEvent) bool { return event.Count() > 0 },
			ApplyFn:        apply,
		}
		if source != nil {
			effect.ControllerSeat = source.Controller
			effect.Timestamp = source.Timestamp
		}
		effects = append(effects, effect)
	}
	addFullPrevention := func(reason, rule string) {
		add(reason, nil, func(gs *GameState, event *ReplEvent) {
			gs.LogEvent(Event{
				Kind: "damage_prevented", Seat: targetSeat, Source: permanentName(src),
				Amount: event.Count(), Details: map[string]interface{}{"reason": reason, "rule": rule},
			})
			event.SetCount(0)
		})
	}

	if seat.Flags["protection_from_everything"] > 0 {
		addFullPrevention("protection_from_everything", "702.16d")
	}
	if seat.Flags["prevent_all_damage"] > 0 {
		addFullPrevention("prevent_all_damage", "615.1")
	}
	for i := range gs.PreventionShields {
		shield := &gs.PreventionShields[i]
		if shield.Consumed || shield.TargetSeat != targetSeat || shield.TargetPerm != nil {
			continue
		}
		if !shield.appliesToSource(src, combat) {
			continue
		}
		if shield.SourceFilter != "" && shield.SourceFilter != "all" && !sourceMatchesFilter(src, shield.SourceFilter) {
			continue
		}
		if shield.Amount == 0 {
			shield.Consumed = shield.OneShot
			continue
		}
		add(fmt.Sprintf("player_prevention_shield:%d", i), nil, func(gs *GameState, event *ReplEvent) {
			prevented := event.Count()
			details := map[string]interface{}{"shield_source": shield.SourceCard, "rule": "615.1"}
			if shield.Amount > 0 {
				prevented = min(prevented, shield.Amount)
				shield.Amount -= prevented
				shield.Consumed = shield.Amount == 0 && shield.OneShot
				details["shield_remaining"] = shield.Amount
			}
			if shield.NextInstance {
				shield.Consumed = true
			}
			if f := shield.AfterPrevent; f != nil && prevented > 0 {
				after = append(after, func() { f(gs, src, prevented) })
			}
			event.SetCount(event.Count() - prevented)
			gs.LogEvent(Event{
				Kind: "damage_prevented", Seat: targetSeat, Source: permanentName(src),
				Amount: prevented, Details: details,
			})
		})
	}

	var afterDamage func(*GameState, int)
	var prevented int
	if src != nil && PlayerDamagePreventionEffectsHook != nil {
		for i, prevention := range PlayerDamagePreventionEffectsHook(gs, src, targetSeat) {
			if prevention.Source == nil {
				continue
			}
			add(fmt.Sprintf("player_prevention:%s:%d", permanentName(prevention.Source), i), prevention.Source,
				func(gs *GameState, event *ReplEvent) {
					prevented = event.Count()
					afterDamage = prevention.AfterDamage
					event.SetCount(0)
					gs.LogEvent(Event{
						Kind: "damage_prevented", Seat: targetSeat,
						Source: permanentName(prevention.Source), Amount: prevented,
					})
				})
		}
	}
	if len(effects) == 0 {
		cleanupShields(gs)
		return amount
	}
	event := NewReplEvent(eventType)
	event.Source, event.TargetSeat = src, targetSeat
	event.SetCount(amount)
	event.localEffects = effects
	FireEvent(gs, event)
	cleanupShields(gs)
	if afterDamage != nil {
		afterDamage(gs, prevented)
	}
	for _, f := range after {
		f()
	}
	fireDamageToYouPrevented(gs, targetSeat, amount-event.Count())
	return event.Count()
}

// PreventDamageToPermanent checks all prevention shields on the target
// permanent. Returns the actual damage to deal after prevention.
func PreventDamageToPermanent(gs *GameState, target *Permanent, amount int, src *Permanent) int {
	if gs == nil || target == nil || amount <= 0 {
		return amount
	}

	// CR §702.16d — Protection (the "D" in DEBT): all damage from a source
	// of a quality the permanent has protection from is prevented. This is
	// the canonical chokepoint for every damage path. Combat already filters
	// in applyCombatDamageToCreature before calling here, but non-combat,
	// NON-TARGETED damage — Pyroclasm / Earthquake / a red source's "deal N
	// damage to each creature" — reaches here directly and was NOT honoring
	// protection (a protection-from-red creature took Pyroclasm damage).
	// attackerHasProtectionFromGS reads the SOURCE's effective (§613 layer-5)
	// colors via ColorsOf, so a creature turned red is correctly matched.
	// Placed before the §122.1c shield-counter replacement so a protected
	// creature doesn't waste a shield on damage that's prevented anyway
	// (§616.1 — the affected permanent's controller orders the effects).
	if src != nil && attackerHasProtectionFromGS(gs, target, src) {
		gs.LogEvent(Event{
			Kind:   "damage_prevented",
			Seat:   target.Controller,
			Source: permanentName(src),
			Amount: amount,
			Details: map[string]interface{}{
				"target_card": target.Card.DisplayName(),
				"reason":      "protection",
				"rule":        "702.16d",
			},
		})
		return 0
	}

	// §122.1c: Shield counter — "If this permanent would be dealt damage,
	// remove a shield counter from it instead."
	if target.Counters != nil && target.Counters["shield"] > 0 {
		target.Counters["shield"]--
		if target.Counters["shield"] <= 0 {
			delete(target.Counters, "shield")
		}
		gs.LogEvent(Event{
			Kind:   "shield_counter_consumed",
			Seat:   target.Controller,
			Source: permanentName(src),
			Amount: amount,
			Details: map[string]interface{}{
				"target_card":       target.Card.DisplayName(),
				"shields_remaining": target.Counters["shield"],
				"prevented":         "damage",
				"rule":              "122.1c",
			},
		})
		return 0
	}

	// Check permanent-level protection (protection from color/quality).
	// This is already partially handled in combat.go via
	// attackerHasProtectionFrom. For completeness, check here.
	if target.Flags != nil {
		if target.Flags["prevent_all_damage"] > 0 {
			gs.LogEvent(Event{
				Kind:   "damage_prevented",
				Seat:   target.Controller,
				Source: permanentName(src),
				Amount: amount,
				Details: map[string]interface{}{
					"target_card": target.Card.DisplayName(),
					"reason":      "prevent_all_damage",
					"rule":        "615.1",
				},
			})
			return 0
		}
	}

	// Walk prevention shields.
	remaining := amount
	for i := range gs.PreventionShields {
		shield := &gs.PreventionShields[i]
		if shield.Consumed || remaining <= 0 {
			continue
		}
		if shield.TargetPerm != target {
			continue
		}
		// Source filter check.
		if shield.SourceFilter != "" && shield.SourceFilter != "all" {
			if !sourceMatchesFilter(src, shield.SourceFilter) {
				continue
			}
		}
		if shield.Amount < 0 {
			prevented := remaining
			remaining = 0
			gs.LogEvent(Event{
				Kind:   "damage_prevented",
				Seat:   target.Controller,
				Source: permanentName(src),
				Amount: prevented,
				Details: map[string]interface{}{
					"target_card":   target.Card.DisplayName(),
					"shield_source": shield.SourceCard,
					"rule":          "615.1",
				},
			})
		} else {
			prevented := shield.Amount
			if prevented > remaining {
				prevented = remaining
			}
			shield.Amount -= prevented
			remaining -= prevented
			if shield.Amount <= 0 && shield.OneShot {
				shield.Consumed = true
			}
			if prevented > 0 {
				gs.LogEvent(Event{
					Kind:   "damage_prevented",
					Seat:   target.Controller,
					Source: permanentName(src),
					Amount: prevented,
					Details: map[string]interface{}{
						"target_card":      target.Card.DisplayName(),
						"shield_source":    shield.SourceCard,
						"shield_remaining": shield.Amount,
						"rule":             "615.1",
					},
				})
			}
		}
	}

	cleanupShields(gs)
	return remaining
}

// AddPreventionShield registers a new prevention shield on the game state.
func AddPreventionShield(gs *GameState, shield PreventionShield) {
	if gs == nil {
		return
	}
	// r179 — stamp the turn so ExpirePreventionShields can distinguish
	// "created this turn" from "already survived a boundary". Callers
	// that set it explicitly are left alone.
	if shield.CreatedTurn == 0 {
		shield.CreatedTurn = gs.Turn
	}
	gs.PreventionShields = append(gs.PreventionShields, shield)
	gs.LogEvent(Event{
		Kind:   "prevention_shield_added",
		Seat:   shield.TargetSeat,
		Source: shield.SourceCard,
		Amount: shield.Amount,
		Details: map[string]interface{}{
			"source_filter": shield.SourceFilter,
			"one_shot":      shield.OneShot,
			"rule":          "615.1",
		},
	})
}

// cleanupShields removes consumed shields.
func cleanupShields(gs *GameState) {
	if gs == nil || len(gs.PreventionShields) == 0 {
		return
	}
	kept := gs.PreventionShields[:0]
	for _, s := range gs.PreventionShields {
		if !s.Consumed {
			kept = append(kept, s)
		}
	}
	gs.PreventionShields = kept
}

// ExpirePreventionShields reaps end-of-turn prevention shields at the
// cleanup step (CR §514.2 — "until end of turn" effects end).
//
// Called from ScanExpiredDurations' cleanup arm, beside the other
// duration sweeps. Only shields explicitly marked ExpiresEndOfTurn are
// touched: a shield with its own expiry mechanism (The One Ring's "until
// your next turn") must survive this boundary, and an unbounded
// "prevent all damage" shield must survive it too.
//
// Returns the number reaped so a caller can log or assert on it.
func ExpirePreventionShields(gs *GameState) int {
	if gs == nil || len(gs.PreventionShields) == 0 {
		return 0
	}
	kept := gs.PreventionShields[:0]
	reaped := 0
	for _, s := range gs.PreventionShields {
		if s.ExpiresEndOfTurn && !s.Consumed {
			reaped++
			gs.LogEvent(Event{
				Kind:   "prevention_shield_expired",
				Seat:   s.TargetSeat,
				Source: s.SourceCard,
				Amount: s.Amount,
				Details: map[string]interface{}{
					"created_turn": s.CreatedTurn,
					"expired_turn": gs.Turn,
				},
			})
			continue
		}
		kept = append(kept, s)
	}
	gs.PreventionShields = kept
	return reaped
}

// sourceMatchesFilter checks if a damage source matches a filter string.
func sourceMatchesFilter(src *Permanent, filter string) bool {
	if src == nil || filter == "" || filter == "all" {
		return true
	}
	// Color filter — check if the source's card has the specified color.
	color := strings.ToUpper(filter)
	if len(color) == 1 && (color == "W" || color == "U" || color == "B" || color == "R" || color == "G") {
		if src.Card != nil {
			return CardHasColor(src.Card, color)
		}
		return false
	}
	return true
}

// permanentName returns the display name of a permanent for logging.
func permanentName(src *Permanent) string {
	if src == nil || src.Card == nil {
		return "<unknown>"
	}
	return src.Card.DisplayName()
}
