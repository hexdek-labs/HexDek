package gameengine

import (
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// attack_trigger_dispatch.go — raw-aware attack-trigger actor classes
// (r63; the PROGRESSION dimension's deferred dispatch-consistency audit,
// /tmp/fable-review/progression-triggers-r63.md "where does that
// knowledge come from, and is it consistent?").
//
// The parser drops trigger ACTOR phrases — every "whenever X attacks"
// parses to a bare `attack` event — so dispatch consistency lived in
// fireAttackTriggers' two hardcoded substrings ("a creature you control
// attacks", "another creature attacks"). A corpus sweep of all 1,047
// attack triggers found the fallout: ~69 attached-bearer triggers
// ("equipped/enchanted creature attacks") could NEVER fire (the bearer
// is an aura/equipment and never attacks), "a creature attacks"
// any-controller triggers (Ondu Rising class) never fired for
// opponents' attacks, and subtype/filtered ally triggers (Utvara
// Hellkite's Dragons, Mardu Ascendancy's nontoken, Rage Forger's
// counter-bearers, Raid Bombardment's power<=2) never fired on ally
// attacks at all.
//
// This classifier recovers the actor phrase from the trigger Raw (the
// same recover-from-raw pattern as triggerControllerMatchesRaw for
// phase triggers) and the dispatcher fires the missing classes
// ADDITIVELY:
//
//   - existing fires are untouched (pool 1 self-attack stays raw-blind;
//     the two legacy wordings keep their exact substring behavior);
//   - new-class fires require the actor phrase to be followed by
//     "attacks," — clauses like "attacks you", "attacks alone",
//     "attacks one of your opponents" stay out of scope (fail closed);
//   - bearers whose card has a registered per_card creature_attacks
//     handler are SKIPPED for new classes (the handler is authoritative;
//     prevents double-fire — Winota, Najeela, etc.);
//   - unrecognized actor phrases keep today's behavior exactly.
type attackTriggerClass int

const (
	atkUnknown attackTriggerClass = iota
	// atkAllyYouControl — "[a|another] <filter> you control attacks":
	// bearers on the ACTIVE seat fire per matching ally attacker.
	atkAllyYouControl
	// atkAttached — "equipped creature attacks" / "enchanted creature
	// attacks" (bare, no article): the bearer is the attachment; fires
	// when the permanent it is attached to attacks. Bearer may sit on
	// any seat (you can enchant an opponent's creature).
	atkAttached
	// atkAnyCreature — "a creature attacks" / "a <subtype> attacks":
	// any controller's attack; bearers on every seat fire.
	atkAnyCreature
)

// attackTriggerSpec is one classified actor phrase.
type attackTriggerSpec struct {
	class attackTriggerClass
	// legacy marks the two wordings fireAttackTriggers always handled —
	// they keep substring matching and bypass the per_card guard so
	// behavior is bit-for-bit unchanged for them.
	legacy bool

	// Filters on the ATTACKER (all zero-valued = any creature).
	subtype        string // single-token type/subtype ("dragon", "vehicle")
	nontoken       bool
	needsCounter   string // counter kind required ("+1/+1")
	flying         int    // 0 none; +1 with flying; -1 without flying
	powerAtMost    int    // >0: power <= N required
	powerAtLeast   int    // >0: power >= N required
	needsEquipment bool   // attacker must have an Equipment attached
	goaded         bool   // attacker must be goaded ("a goaded creature")
}

// classifyAttackTrigger extracts and classifies the actor phrase of an
// attack-trigger Raw. Returns atkUnknown for anything not explicitly
// recognized — fail closed, current behavior preserved.
func classifyAttackTrigger(raw string) attackTriggerSpec {
	r := strings.ToLower(raw)

	// Legacy wordings first: exact substring, exactly as the old pool-2
	// whitelist matched them.
	if strings.Contains(r, "a creature you control attacks") {
		return attackTriggerSpec{class: atkAllyYouControl, legacy: true}
	}
	if strings.Contains(r, "another creature attacks") {
		return attackTriggerSpec{class: atkAllyYouControl, legacy: true}
	}

	// Actor phrase: between the trigger word and " attacks,". The comma
	// requirement keeps defender-scoped ("attacks you") and rider
	// ("attacks alone") clauses out of the new classes.
	var actor string
	for _, lead := range []string{"whenever ", "when "} {
		if i := strings.Index(r, lead); i >= 0 {
			rest := r[i+len(lead):]
			if j := strings.Index(rest, " attacks,"); j > 0 {
				actor = strings.TrimSpace(rest[:j])
			}
			break
		}
	}
	if actor == "" {
		return attackTriggerSpec{}
	}
	return classifyTriggerActor(actor)
}

// classifyTriggerActor maps a trigger's actor phrase ("a creature you
// control", "a dragon you control", "equipped creature", …) to a spec.
// Shared by the attack and combat-damage dispatchers; unknown phrases
// return atkUnknown (fail closed).
func classifyTriggerActor(actor string) attackTriggerSpec {
	switch actor {
	case "equipped creature", "enchanted creature",
		"this creature or equipped creature", "~ or equipped creature",
		"this creature or enchanted creature", "~ or enchanted creature":
		// The or-self variants fire the self half via pool 1 already;
		// the attached half is what was missing.
		return attackTriggerSpec{class: atkAttached}
	case "a creature", "a creature token":
		return attackTriggerSpec{class: atkAnyCreature}
	case "another creature you control":
		return attackTriggerSpec{class: atkAllyYouControl}
	case "a nontoken creature you control":
		return attackTriggerSpec{class: atkAllyYouControl, nontoken: true}
	case "a creature you control with a +1/+1 counter on it":
		return attackTriggerSpec{class: atkAllyYouControl, needsCounter: "+1/+1"}
	case "a creature you control with flying":
		return attackTriggerSpec{class: atkAllyYouControl, flying: 1}
	case "a creature with flying":
		return attackTriggerSpec{class: atkAnyCreature, flying: 1}
	case "a creature without flying":
		return attackTriggerSpec{class: atkAnyCreature, flying: -1}
	case "an equipped creature you control":
		return attackTriggerSpec{class: atkAllyYouControl, needsEquipment: true}
	case "a goaded creature":
		// Vengeful Ancestor: any controller's goaded attacker.
		return attackTriggerSpec{class: atkAnyCreature, goaded: true}
	}

	// "a creature you control with power N or less/greater".
	if rest, ok := strings.CutPrefix(actor, "a creature you control with power "); ok {
		fields := strings.Fields(rest)
		if len(fields) == 3 && fields[1] == "or" {
			if n, err := strconv.Atoi(fields[0]); err == nil {
				switch fields[2] {
				case "less":
					return attackTriggerSpec{class: atkAllyYouControl, powerAtMost: n}
				case "greater":
					return attackTriggerSpec{class: atkAllyYouControl, powerAtLeast: n}
				}
			}
		}
		return attackTriggerSpec{}
	}

	// "a <subtype> you control" — single-token subtype/type only
	// ("a dragon you control", "a vehicle you control"). Multi-token
	// actors ("a zombie token you control with power 6 or greater")
	// stay unknown.
	if rest, ok := strings.CutPrefix(actor, "a "); ok {
		if sub, ok2 := strings.CutSuffix(rest, " you control"); ok2 {
			if sub != "" && !strings.Contains(sub, " ") && sub != "creature" {
				return attackTriggerSpec{class: atkAllyYouControl, subtype: sub}
			}
			return attackTriggerSpec{}
		}
		// "a <subtype>" — any controller ("a warrior").
		if rest != "" && !strings.Contains(rest, " ") &&
			rest != "creature" && rest != "player" && rest != "opponent" {
			return attackTriggerSpec{class: atkAnyCreature, subtype: rest}
		}
	}

	return attackTriggerSpec{}
}

// matchesAttacker reports whether the declared attacker satisfies the
// spec's filters.
func (s attackTriggerSpec) matchesAttacker(gs *GameState, atk *Permanent) bool {
	if atk == nil || atk.Card == nil {
		return false
	}
	if s.subtype != "" {
		if !cardHasSubtype(atk.Card, s.subtype) && !atk.hasType(s.subtype) {
			return false
		}
	} else if !gs.IsCreatureOf(atk) {
		// "a creature ..." forms require a creature attacker (attacking
		// non-creatures exist: vehicles pre-crew edge states fail closed).
		//
		// r84 — layer-aware, and deliberately widened past the keyword
		// axis this batch is about. An animated land or Ensoul Artifact is
		// a creature by layer 4 and not by printed type; left raw, this
		// gate would reject it BEFORE the now-layer-aware flying and power
		// filters below ever ran, so the function would be half-migrated
		// in the way that reads as working. Note this is one site of 687
		// layer-blind .IsCreature() reads engine-wide (16 use the layer
		// query) — that axis is its own migration, filed not fixed.
		return false
	}
	if s.nontoken && atk.IsToken() {
		return false
	}
	if s.needsCounter != "" && (atk.Counters == nil || atk.Counters[s.needsCounter] <= 0) {
		return false
	}
	// r84 — layer-aware. These decide whether a triggered ability FIRES,
	// so they are rules enforcement, not AI policy: "whenever a creature
	// with flying attacks" must see a granted flying and must not see a
	// stripped one. Placement is unchanged on purpose — the cheap subtype
	// and type filters above still gate the layer query, and the whole
	// inner loop is already gated by iterAttackTriggers(perm.Card), so
	// only permanents that actually carry an attack trigger reach here
	// (the r80 ordering lesson).
	if s.flying > 0 && !keywordActive(gs, atk, "flying") {
		return false
	}
	if s.flying < 0 && keywordActive(gs, atk, "flying") {
		return false
	}
	// Widening rule: power gates a trigger's firing, so an anthem or a
	// layer-7b set-power effect must count. atk.Power() was layer-blind.
	if s.powerAtMost > 0 && gs.PowerOf(atk) > s.powerAtMost {
		return false
	}
	if s.powerAtLeast > 0 && gs.PowerOf(atk) < s.powerAtLeast {
		return false
	}
	if s.goaded && !IsGoaded(atk, gs.Turn) {
		return false
	}
	if s.needsEquipment {
		// An attacker "is equipped" when some Equipment is attached to
		// it; there is no reverse pointer, so walk the battlefields.
		found := false
		for _, seat := range gs.Seats {
			if seat == nil || found {
				continue
			}
			for _, p := range seat.Battlefield {
				if p != nil && p.AttachedTo == atk && p.hasType("equipment") {
					found = true
					break
				}
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// isAttacksAloneTrigger reports whether an attack trigger is an
// "attacks alone" trigger ("whenever a creature you control attacks
// alone"). The exporter writes those with event attack_alone, which
// event_aliases.go maps to "attack", so without this check they fired once
// per attacker on every attack (tape r3 g201 #843-#853: Rafiq of the Many
// three times for a three-creature attack).
func isAttacksAloneTrigger(ab *gameast.Triggered) bool {
	if ab == nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(ab.Trigger.Event), "attack_alone") ||
		strings.Contains(strings.ToLower(ab.Raw), "attacks alone")
}

// attacksAloneGate: an "attacks alone" trigger fires only when exactly one
// creature was declared as an attacker (CR 506.5). A bearer whose per_card
// handler implements the trigger (Rafiq of the Many, Squall, Grunn: a
// declare_attackers or creature_attacks handler) is left to the handler so
// the lone attack is not answered twice. Other attack triggers pass.
func attacksAloneGate(bearer *Permanent, ab *gameast.Triggered, declared []*Permanent) bool {
	if !isAttacksAloneTrigger(ab) {
		return true
	}
	if len(declared) != 1 {
		return false
	}
	if bearer != nil && bearer.Card != nil &&
		PerCardOwnsTrigger(bearer.Card.DisplayName(), "declare_attackers", "creature_attacks") {
		return false
	}
	return true
}

// fireClassifiedAttackTriggers is the classifier-driven replacement for
// fireAttackTriggers' old pool 2 (the two-substring ally walk), extended
// with the attached / any-creature / filtered-ally classes. Self-attack
// triggers (pool 1) are untouched; every (bearer, attacker) pair fired
// here has attacker != bearer.
func fireClassifiedAttackTriggers(gs *GameState, activeSeat int, declared []*Permanent, declaredSet map[*Permanent]struct{}) {
	for seatIdx, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		bearers := append([]*Permanent{}, seat.Battlefield...)
		for _, perm := range bearers {
			if perm == nil || perm.Card == nil || !presentAtAttackDeclaration(gs, perm) {
				continue
			}
			if _, self := declaredSet[perm]; self {
				// The bearer is itself attacking; pool 1 owns its triggers.
				continue
			}
			for _, ab := range iterAttackTriggers(perm.Card) {
				if fireEnchantedPlayerAttacked(gs, perm, ab, declared) {
					continue // curse_attacked.go
				}
				if fireCurseAttackerTriggers(gs, perm, ab, declared) {
					continue // curse_attacker.go
				}
				spec := classifyAttackTrigger(ab.Raw)
				switch spec.class {
				case atkUnknown:
					continue
				case atkAllyYouControl:
					if seatIdx != activeSeat {
						continue
					}
				case atkAttached, atkAnyCreature:
					// bearers on every seat participate.
				}
				// per_card owns the nuanced cards (Winota, Najeela, …):
				// skip new-class AST dispatch when a creature_attacks
				// handler is registered. The legacy wordings bypass the
				// guard — they fired before this change and must keep
				// firing identically.
				if !spec.legacy && HasTriggerHook != nil &&
					HasTriggerHook(perm.Card.DisplayName(), "creature_attacks") {
					continue
				}
				if !attacksAloneGate(perm, ab, declared) {
					continue
				}
				for _, atk := range declared {
					if atk == perm {
						continue
					}
					if spec.class == atkAttached {
						if perm.AttachedTo == nil || atk != perm.AttachedTo {
							continue
						}
					} else if !spec.matchesAttacker(gs, atk) {
						continue
					}
					gs.LogEvent(Event{
						Kind: "trigger_fires", Seat: perm.Controller,
						Source: perm.Card.DisplayName(),
						Details: map[string]interface{}{
							"event":           "attack_ally",
							"trigger_by_card": atk.Card.DisplayName(),
							"rule":            "603.3a",
						},
					})
					if ab.Effect != nil {
						attacker := atk
						withTriggerEventPerm(gs, -1, 0, attacker, func() {
							PushTriggeredAbilityNode(gs, perm, ab)
						})
					}
				}
			}
		}
	}
}
