package gameengine

// Generic counterspell resolver — replaces 200+ potential per-card handlers
// with a single AST-driven dispatch function. Reads the parser's CounterSpell
// node fields (target filter, unless-pay cost) and resolves them against the
// current game state.
//
// Architecture:
//
//   ResolveCounterSpellGeneric is called from resolve.go when the effect is a
//   *gameast.CounterSpell AND no per-card snowflake handler exists for the
//   card. Cards that DO have per-card handlers (Swan Song, Arcane Denial,
//   Mana Drain) continue to use those handlers for side-effect correctness;
//   the generic resolver handles the ~200 remaining counterspells that are
//   pure "counter target [filter] spell" with no exotic side effects.
//
// Filter matching:
//
//   The AST parser emits a Filter on the CounterSpell.Target field. The
//   Filter.Base discriminates the primary type:
//
//     "spell"     → any spell on the stack
//     "creature"  → creature spell
//     "instant"   → instant spell
//     "sorcery"   → sorcery spell
//     "artifact"  → artifact spell
//     "enchantment" → enchantment spell
//     "planeswalker" → planeswalker spell (rare)
//     "thing"     → any (parser fallback for "target spell" without a type)
//     "activated" / "activated_ability" → activated ability on stack
//     "triggered" → triggered ability on stack
//     "abilities" → all abilities (Kadena's Silencer)
//
//   The Filter.Extra slice carries adjectives like "non-creature" (Negate,
//   Dovin's Veto), "colorless" (Ceremonious Rejection), "multicolored"
//   (Neutralizing Blast, Trial // Error), "non-artifact" (Revolutionary
//   Rebuff).
//
//   The Filter.ColorFilter slice carries color restrictions (e.g. "black"
//   for Lifeforce, "blue" for certain color-hosers).

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// ResolveCounterSpellGeneric is the engine-level generic counterspell
// resolver. It reads the CounterSpell AST node's target filter to find a
// legal target on the stack, handles the "unless pay" cost (if present),
// marks the target as countered, and moves it to the appropriate zone.
//
// Returns true if the counter succeeded (target found and countered),
// false if no legal target was found or the counter was blocked by
// "can't be countered".
//
// The caller (resolve.go) is responsible for checking whether a per-card
// snowflake handler exists before calling this function.
func ResolveCounterSpellGeneric(gs *GameState, casterSeat int, cs *gameast.CounterSpell) bool {
	return resolveCounterSpellGenericN(gs, casterSeat, cs, -1)
}

// resolveCounterSpellGenericN is ResolveCounterSpellGeneric with an
// explicit "unless its controller pays {N}" amount recovered from the
// card text (unlessN >= 0); unlessN < 0 reads cs.Unless.
func resolveCounterSpellGenericN(gs *GameState, casterSeat int, cs *gameast.CounterSpell, unlessN int) bool {
	if gs == nil || cs == nil {
		return false
	}

	// --- 1. Find target on the stack ---
	target := findGenericCounterTarget(gs, casterSeat, cs.Target)
	if target == nil {
		gs.LogEvent(Event{
			Kind:   "counter_spell_fizzle",
			Seat:   casterSeat,
			Source: "generic_counter",
			Details: map[string]interface{}{
				"reason":      "no_legal_target",
				"filter_base": cs.Target.Base,
			},
		})
		return false
	}

	// "that spell's controller" / "if they do" riders read these
	// (counter_unless_riders.go).
	chainRecordCounterTarget(gs, target.Controller)

	// --- 2. Check "can't be countered" ---
	if spellCannotBeCountered(target) {
		gs.LogEvent(Event{
			Kind:   "counter_spell_blocked",
			Seat:   casterSeat,
			Target: target.Controller,
			Source: "generic_counter",
			Details: map[string]interface{}{
				"target_card": stackItemName(target),
				"reason":      "cannot_be_countered",
			},
		})
		return false
	}

	// --- 3. Handle "unless pay" condition ---
	// An amount of 0 ("pays {X}" with X = 0, Spell Rupture with no
	// creatures) is always paid: the spell is not countered.
	if unlessN >= 0 {
		if unlessN == 0 || tryPayUnlessCost(gs, target, unlessN) {
			gs.LogEvent(Event{
				Kind:   "counter_spell_paid",
				Seat:   target.Controller,
				Source: "generic_counter",
				Details: map[string]interface{}{
					"paid_amount": unlessN,
					"target_card": stackItemName(target),
				},
			})
			chainRecordUnlessPaid(gs, true)
			return false
		}
	} else if cs.Unless != nil && cs.Unless.Mana != nil {
		unlessCost := cs.Unless.Mana.CMC()
		// "Unless its controller pays {X}" (Syncopate, Mindswipe, Power
		// Sink): X is the counterspell's own X. Paying {0} always
		// succeeds, so X = 0 counters nothing.
		hasX := false
		for _, s := range cs.Unless.Mana.Symbols {
			if s.IsX {
				hasX = true
				unlessCost += gs.Flags["x"]
			}
		}
		if hasX && unlessCost == 0 {
			gs.LogEvent(Event{
				Kind:   "counter_spell_paid",
				Seat:   target.Controller,
				Source: "generic_counter",
				Details: map[string]interface{}{
					"paid_amount": 0,
					"target_card": stackItemName(target),
				},
			})
			chainRecordUnlessPaid(gs, true)
			return false
		}
		if unlessCost > 0 && tryPayUnlessCost(gs, target, unlessCost) {
			// Target's controller paid the cost.
			gs.LogEvent(Event{
				Kind:   "counter_spell_paid",
				Seat:   target.Controller,
				Source: "generic_counter",
				Details: map[string]interface{}{
					"paid_amount": unlessCost,
					"target_card": stackItemName(target),
				},
			})
			chainRecordUnlessPaid(gs, true)
			return false
		}
	}

	// --- 4. Counter the spell ---
	if unlessN >= 0 || (cs.Unless != nil && cs.Unless.Mana != nil) {
		chainRecordUnlessPaid(gs, false)
	}
	target.Countered = true
	chainRecordCountered(gs, target.Controller)
	// "If that spell is countered this way, exile it instead of putting
	// it into its owner's graveyard" (Dissipate, Force of Negation,
	// Syncopate …): the countered card leaves the stack to exile
	// (postStackZoneForOffboard reads exile_on_resolve).
	if cs.ExileIfCountered && target.Card != nil {
		if target.CostMeta == nil {
			target.CostMeta = map[string]interface{}{}
		}
		target.CostMeta["exile_on_resolve"] = true
	}

	// Log the counter event.
	gs.LogEvent(Event{
		Kind:   "counter_spell",
		Seat:   casterSeat,
		Target: target.Controller,
		Source: "generic_counter",
		Details: map[string]interface{}{
			"target_card": stackItemName(target),
			"target_id":   target.ID,
			"filter_base": cs.Target.Base,
		},
	})

	return true
}

// findGenericCounterTarget searches the stack (top-down) for a spell or
// ability matching the CounterSpell's target filter. Only opponents' items
// are considered (you can't counter your own spells with a targeted counter).
func findGenericCounterTarget(gs *GameState, casterSeat int, filter gameast.Filter) *StackItem {
	if gs == nil {
		return nil
	}
	for i := len(gs.Stack) - 1; i >= 0; i-- {
		si := gs.Stack[i]
		if si == nil || si.Countered {
			continue
		}
		// Must be an opponent's item.
		if si.Controller == casterSeat {
			continue
		}
		if matchesCounterFilter(si, filter) {
			return si
		}
	}
	return nil
}

// matchesCounterFilter checks whether a stack item matches a CounterSpell's
// target filter. The filter's Base field is the primary discriminator; the
// Extra slice carries adjectives.
func matchesCounterFilter(si *StackItem, filter gameast.Filter) bool {
	if si == nil {
		return false
	}

	base := strings.ToLower(filter.Base)

	// "counter target A, B, or C spell" (Swan Song): the loader records
	// the list as "anyof:a|b|c" (astload counter_spell_type_list.go); the
	// item matches when it matches any alternative as the base.
	for i, ex := range filter.Extra {
		if alts, ok := strings.CutPrefix(strings.ToLower(ex), "anyof:"); ok {
			rest := filter
			rest.Extra = append(append([]string(nil), filter.Extra[:i]...), filter.Extra[i+1:]...)
			for _, alt := range strings.Split(alts, "|") {
				rest.Base = alt
				if matchesCounterFilter(si, rest) {
					return true
				}
			}
			return false
		}
	}

	// --- Ability filters (Stifle, Trickbind, etc.) ---
	//
	// "activated_ability" is a defensive alias for the canonical
	// "activated" spelling — kept because the AST parser has emitted
	// the longer form in the past and may again. Phase-1D audit flagged
	// it as unreachable (no current emitter), but removing it would
	// silently turn a counter into a no-op if the parser regresses,
	// which is worse than carrying a 1-token alias.
	switch base {
	case "activated", "activated_ability":
		return si.Kind == "activated"
	case "triggered":
		return si.Kind == "triggered"
	case "abilities":
		return si.Kind == "activated" || si.Kind == "triggered"
	}

	// --- Spell filters: the item must be a spell (not a triggered/activated ability) ---
	if !isStackItemSpell(si) {
		return false
	}

	// "Counter target spell with mana value 4 or greater" (Disdainful
	// Stroke; astload counter_spell_mana_value.go): the spell's mana value
	// on the stack, X included (CR 202.3e).
	if filter.ManaValueOp != "" && filter.ManaValue != nil {
		if si.Card == nil || !compareIntTarget(stackItemManaValue(si), filter.ManaValueOp, *filter.ManaValue) {
			return false
		}
	}

	// Check extras first for negative filters.
	for _, ex := range filter.Extra {
		exLow := strings.ToLower(ex)
		switch exLow {
		case "non-creature", "noncreature":
			if stackItemHasType(si, "creature") {
				return false
			}
		case "non-artifact", "nonartifact":
			if stackItemHasType(si, "artifact") {
				return false
			}
		case "non-land", "nonland":
			if stackItemHasType(si, "land") {
				return false
			}
		case "colorless":
			if si.Card != nil && len(si.Card.Colors) > 0 {
				return false
			}
		case "multicolored":
			if si.Card == nil || len(si.Card.Colors) < 2 {
				return false
			}
		}
	}

	// Check color filters.
	if len(filter.ColorFilter) > 0 && si.Card != nil {
		matchesColor := false
		for _, filterColor := range filter.ColorFilter {
			for _, cardColor := range si.Card.Colors {
				if strings.EqualFold(filterColor, cardColor) {
					matchesColor = true
					break
				}
			}
			if matchesColor {
				break
			}
		}
		if !matchesColor {
			return false
		}
	}

	// Check color exclusions.
	if len(filter.ColorExclude) > 0 && si.Card != nil {
		for _, excColor := range filter.ColorExclude {
			for _, cardColor := range si.Card.Colors {
				if strings.EqualFold(excColor, cardColor) {
					return false
				}
			}
		}
	}

	// Check base type filter.
	switch base {
	case "spell", "thing", "":
		// Any spell matches.
		return true
	case "creature":
		return stackItemHasType(si, "creature")
	case "instant":
		return stackItemHasType(si, "instant")
	case "sorcery":
		return stackItemHasType(si, "sorcery")
	case "artifact":
		return stackItemHasType(si, "artifact")
	case "enchantment":
		return stackItemHasType(si, "enchantment")
	case "planeswalker":
		return stackItemHasType(si, "planeswalker")
	case "battle":
		return stackItemHasType(si, "battle")
	case "non", "other", "or":
		// Parser fallback: edge-case base values. The AST has emitted
		// "non" (negation tokens like "non-creature") and "other" /
		// "or" in malformed-filter cases historically. Treat as
		// "any spell" since the Extra slice carries the real
		// restriction. Phase-1D audit flagged "or" as currently
		// unreachable; kept as defensive parser-variant hook.
		return true
	}

	// Color-based base values (e.g. "black" for Lifeforce).
	colorBases := map[string]string{
		"black": "B", "blue": "U", "white": "W",
		"red": "R", "green": "G",
	}
	if colorCode, ok := colorBases[base]; ok {
		if si.Card == nil {
			return false
		}
		for _, c := range si.Card.Colors {
			if strings.EqualFold(c, colorCode) || strings.EqualFold(c, base) {
				return true
			}
		}
		return false
	}

	// Tribal / creature-type based base (e.g. "spirit" for specific counters).
	if si.Card != nil {
		for _, t := range si.Card.Types {
			if strings.EqualFold(t, base) {
				return true
			}
		}
	}

	// Fallback: if we don't recognize the base, treat as "any spell".
	// This is conservative — better to counter too broadly than to miss.
	return true
}

// isStackItemSpell returns true if the stack item represents a spell
// (as opposed to a triggered or activated ability).
func isStackItemSpell(si *StackItem) bool {
	if si == nil {
		return false
	}
	// Explicit kind discrimination.
	switch si.Kind {
	case "activated", "triggered":
		return false
	case "spell":
		return true
	}
	// Legacy inference: Source != nil → triggered/activated ability.
	// Card != nil && Source == nil → spell.
	// Card == nil && Source == nil → bare test fixture, treat as spell
	// for backward compatibility.
	if si.Source != nil {
		return false
	}
	return true
}

// stackItemHasType checks if a stack item's card has a given type
// (case-insensitive). Checks Card.Types, Card.TypeLine, and Card.AST.
func stackItemHasType(si *StackItem, typeName string) bool {
	if si == nil || si.Card == nil {
		return false
	}
	return cardHasTypeInZone(si.Card, "stack", typeName)
}

// stackItemName returns the display name of a stack item's card (or "ability").
func stackItemName(si *StackItem) string {
	if si == nil {
		return ""
	}
	if si.Card != nil {
		return si.Card.DisplayName()
	}
	if si.Source != nil && si.Source.Card != nil {
		return si.Source.Card.DisplayName() + " (ability)"
	}
	return "unknown"
}

// spellCannotBeCountered checks if a stack item has the "can't be countered"
// flag. This can come from:
//   - CostMeta["cannot_be_countered"] (set by per-card cast hooks, e.g.
//     Dovin's Veto, Abrupt Decay)
//   - Card types containing "uncounterable" (test convention)
//   - AST containing a "this spell can't be countered" static
func spellCannotBeCountered(si *StackItem) bool {
	if si == nil {
		return false
	}
	// Check CostMeta flag (most reliable — set by cast hooks).
	if si.CostMeta != nil {
		if v, ok := si.CostMeta["cannot_be_countered"]; ok {
			if b, ok := v.(bool); ok && b {
				return true
			}
		}
	}
	// Check card types for test convention.
	if si.Card != nil {
		for _, t := range si.Card.Types {
			if strings.EqualFold(t, "uncounterable") {
				return true
			}
		}
	}
	// Check AST for "this spell can't be countered": a restriction static
	// (Supreme Verdict, Abrupt Decay) or a parsed_tail.
	if si.Card != nil && si.Card.AST != nil {
		for _, ab := range si.Card.AST.Abilities {
			s, ok := ab.(*gameast.Static)
			if !ok || s.Modification == nil {
				continue
			}
			if s.Modification.ModKind == "restriction" && s.Condition == nil && len(s.Modification.Args) > 0 {
				if a, _ := s.Modification.Args[0].(string); a == "uncounterable" {
					return true
				}
			}
			if s.Modification.ModKind == "parsed_tail" && len(s.Modification.Args) > 0 {
				if text, ok := s.Modification.Args[0].(string); ok {
					if strings.Contains(strings.ToLower(text), "can't be countered") {
						return true
					}
				}
			}
		}
	}
	return false
}

// CounterCanTarget checks whether a counterspell's filter allows it to
// target a given stack item. Exported for use by Hat implementations
// (ChooseResponse needs to verify that a counterspell in hand can actually
// counter the spell on the stack before committing to cast it).
func CounterCanTarget(counter gameast.Effect, target *StackItem) bool {
	cs := ExtractCounterSpellNode(counter)
	if cs == nil || target == nil {
		return false
	}
	return matchesCounterFilter(target, cs.Target)
}

// tryPayUnlessCost offers the target's controller an "unless its
// controller pays {N}" cost (unless_pay_offer.go): their Hat decides, and
// the engine pays from floating mana and then their untapped sources. It
// reports whether the cost was paid; the caller records the result.
func tryPayUnlessCost(gs *GameState, target *StackItem, amount int) bool {
	if amount <= 0 {
		return true
	}
	if target == nil {
		return false
	}
	src, srcSeat := resolvingItemSource(gs)
	return offerUnlessPayment(gs, target.Controller, UnlessPayOffer{
		Source:     src,
		SourceSeat: srcSeat,
		Amount:     amount,
		Stake:      StakeCounterSpell,
		Spell:      target,
	})
}

var counterUnlessPerEachRE = regexp.MustCompile(`unless its controller pays \{(\d+)\} for each ([^.;,]+)`)

var counterUnlessXRE = regexp.MustCompile(`unless its controller pays \{x\},? where x is ([^.;]+)`)

// counterUnlessXAmount recovers "counter target spell unless its controller
// pays {X}, where X is <count>" (Spell Rupture), which the exporter renders
// as a CounterSpell with no unless cost, i.e. a hard counter.
func counterUnlessXAmount(gs *GameState, src *Permanent, e *gameast.CounterSpell) (int, bool) {
	raw := strings.ToLower(resolvingNodeRaw(gs, e))
	// "unless its controller pays {1} for each card in your graveyard"
	// (Countervailing Winds; tape r8 g704: a {0} tax countered as a hard
	// counter). Only counts the phrase grammar understands.
	if m := counterUnlessPerEachRE.FindStringSubmatch(raw); m != nil {
		per, err := strconv.Atoi(m[1])
		if err != nil {
			return 0, false
		}
		n, ok := evalCountPhrase(gs, src, strings.TrimSpace(m[2]))
		if !ok || n < 0 {
			return 0, false
		}
		return per * n, true
	}
	m := counterUnlessXRE.FindStringSubmatch(raw)
	if m == nil {
		return 0, false
	}
	n, ok := residualTokenCount(gs, src, controllerSeat(src), strings.TrimSpace(m[1]))
	if !ok || n < 0 {
		return 0, false
	}
	return n, true
}

// PayCounterUnlessCost offers the controller of a spell targeted by
// "counter target spell unless its controller pays {N}" the payment (the
// same decision as the AST path above). It reports whether the cost was
// paid — the spell is then not countered.
func PayCounterUnlessCost(gs *GameState, seat, amount int, target *StackItem) bool {
	if target == nil || target.Controller != seat {
		return false
	}
	if amount <= 0 || !tryPayUnlessCost(gs, target, amount) {
		return false
	}
	gs.LogEvent(Event{
		Kind:   "counter_spell_paid",
		Seat:   seat,
		Source: "generic_counter",
		Details: map[string]interface{}{
			"paid_amount": amount,
			"target_card": stackItemName(target),
		},
	})
	return true
}

// stackItemManaValue is a spell's mana value on the stack: its printed (or
// prototype) mana value plus X for each {X} (CR 202.3e).
func stackItemManaValue(si *StackItem) int {
	if si == nil || si.Card == nil {
		return 0
	}
	mv := si.Card.ProtoManaValue()
	if xs := strings.Count(strings.ToUpper(si.Card.ManaCostString), "{X}"); xs > 0 {
		mv += xs * si.ChosenX
	}
	return mv
}

// removedWithoutCounter: the item was taken off the stack as an illegal
// announcement (Countered reused as the removal flag), not by a counter
// effect, so "can't be countered" does not keep it.
func removedWithoutCounter(si *StackItem) bool {
	if si == nil || si.CostMeta == nil {
		return false
	}
	b, _ := si.CostMeta["removed_not_countered"].(bool)
	return b
}
