package gameengine

// Wave 3a/3b — Central activated-ability dispatcher with stax enforcement.
//
// Comp-rules citations:
//
//   CR §602.1   Activating activated abilities.
//   CR §602.1d  "Activating an activated ability creates an activated ability
//               on the stack and an activated ability on the stack is not a
//               spell." It goes on the stack and opponents receive priority
//               before it resolves.
//   CR §605     Mana abilities — exempted from the stack (resolve inline).
//   CR §602.1b  "A player may activate an activated ability any time he or
//               she has priority" unless a restriction applies.
//
// Stax enforcement — flag consumers:
//
//   Null Rod / Collector Ouphe (per_card.NullRodSuppresses):
//     "Activated abilities of artifacts can't be activated unless they are
//     mana abilities." Checked via gs.Flags["null_rod_count"] > 0.
//
//   Cursed Totem (per_card.CursedTotemSuppresses):
//     "Activated abilities of creatures can't be activated." Checked via
//     gs.Flags["cursed_totem_count"] > 0. Note: unlike Null Rod, Cursed
//     Totem does NOT exempt mana abilities.
//
//   Grand Abolisher (per_card.GrandAbolisherActive):
//     "Your opponents can't [...] activate abilities of artifacts, creatures,
//     or enchantments during your turn." Checked via
//     gs.Flags["grand_abolisher_active_seat_N"].
//
//   Drannith Magistrate (per_card.DrannithMagistrateRestrictsOpponent):
//     Restriction on casting from non-hand zones; enforced by CastFromZone
//     rather than activation dispatch.
//
//   Opposition Agent (per_card.OppositionAgentControlsSearch):
//     Restriction on library searches; enforced by search primitives
//     (resolveTutor) rather than activation dispatch.
//
// This file provides:
//
//   - ActivateAbility(gs, seatIdx, perm, abilityIdx, targets) error
//   - IsManaAbility(perm, abilityIdx) bool
//   - StaxCheck(gs, seatIdx, perm, abilityIdx) (suppressed bool, reason string)
//   - PushActivatedAbility(gs, seatIdx, perm, abilityIdx, effect, targets)

import (
	"fmt"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine/per_card/specs"
)

// itoa is a tiny, allocation-free int-to-string conversion. Shared by
// activation.go, zone_cast.go, and resolve.go for building flag keys
// like "drannith_active_seat_0" without importing strconv.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	buf := [12]byte{}
	i := len(buf)
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// ---------------------------------------------------------------------------
// Mana-ability detection (CR §605).
// ---------------------------------------------------------------------------

// IsManaAbility returns true if the activated ability at `abilityIdx` on
// `perm` is a mana ability per CR §605.1a:
//
//	(1) it doesn't target,
//	(2) it could add mana to a player's mana pool, and
//	(3) it's not a loyalty ability.
//
// MVP detection: if the ability's Effect (or any sub-effect in a Sequence)
// is an AddMana, it's a mana ability unless the ability targets or is a
// loyalty ability. For per_card-registered abilities we use the whitelist
// approach from NullRodSuppresses (null_rod.go), but here we provide the
// general AST-based detector.
func IsManaAbility(perm *Permanent, abilityIdx int) bool {
	if perm == nil || perm.Card == nil || perm.Card.AST == nil {
		return false
	}
	abilities := perm.Card.AST.Abilities
	if abilityIdx < 0 || abilityIdx >= len(abilities) {
		return false
	}
	ab, ok := abilities[abilityIdx].(*gameast.Activated)
	if !ok || ab.Effect == nil {
		return false
	}
	// Loyalty abilities are never mana abilities (CR §605.1a).
	if ab.Cost.PayLife != nil && perm.IsPlaneswalker() {
		return false
	}
	// Check if the effect (or any sub-effect) produces mana.
	if !effectProducesMana(ab.Effect) {
		return false
	}
	// Check targeting — mana abilities don't target (CR §605.1a).
	if effectTargets(ab.Effect) {
		return false
	}
	// CR §605.1a (Aug 7 2026 edition) — an activated ability is NOT a mana
	// ability if its cost or effect moves any card to or from a library.
	// Millikin ("{T}, Mill a card: Add {C}") therefore now uses the stack
	// and can be responded to.
	if abilityMovesLibraryCard(ab) {
		return false
	}
	return true
}

// abilityMovesLibraryCard reports whether an activated ability's COST or
// EFFECT moves a card to or from a library, per CR §605.1a (Aug 7 2026).
// Scry is deliberately excluded: it reorders the top of a library but moves
// no card out of or into one, so it does not disqualify a mana ability.
func abilityMovesLibraryCard(ab *gameast.Activated) bool {
	if ab == nil {
		return false
	}
	// Cost side: additional costs Thor can't structure land in Cost.Extra as
	// raw text — Millikin's "mill a card" is the canonical case.
	for _, ex := range ab.Cost.Extra {
		if costTextMovesLibraryCard(ex) {
			return true
		}
	}
	return effectMovesLibraryCard(ab.Effect)
}

func costTextMovesLibraryCard(s string) bool {
	s = strings.ToLower(s)
	return strings.Contains(s, "mill") ||
		strings.Contains(s, "from your library") ||
		strings.Contains(s, "from a library") ||
		strings.Contains(s, "into your library") ||
		strings.Contains(s, "on top of your library") ||
		strings.Contains(s, "on the bottom of your library")
}

// effectMovesLibraryCard walks the effect tree (mirroring effectProducesMana)
// for effects that move a card to or from a library: draw, mill, surveil, and
// library tutors all qualify. Scry is intentionally omitted.
func effectMovesLibraryCard(e gameast.Effect) bool {
	switch v := e.(type) {
	case *gameast.Draw, *gameast.Mill, *gameast.Surveil, *gameast.Tutor:
		return true
	case *gameast.Sequence:
		for _, sub := range v.Items {
			if effectMovesLibraryCard(sub) {
				return true
			}
		}
	case *gameast.Choice:
		for _, opt := range v.Options {
			if effectMovesLibraryCard(opt) {
				return true
			}
		}
	}
	return false
}

// effectProducesMana returns true if the effect (or any nested sub-effect)
// is or contains an AddMana effect.
func effectProducesMana(e gameast.Effect) bool {
	if e == nil {
		return false
	}
	switch v := e.(type) {
	case *gameast.AddMana:
		return true
	case *gameast.ModificationEffect:
		// Many mana abilities are represented as ModificationEffect
		// scaffold nodes rather than AddMana — count-scaled mana
		// ("Add {G} for each creature you control" → add_mana_per),
		// the catch-all add-mana text fallback (add_mana_effect), and
		// the plain add_mana modkind. These satisfy CR §605.1a (they
		// add mana, don't target) and so MUST resolve inline per
		// §605.3a rather than using the stack — otherwise Gaea's Cradle
		// / Cabal Coffers / filter lands can't be tapped mid-cost to
		// pay for a spell and could be illegally responded to.
		if manaProducingModKinds[v.ModKind] {
			return true
		}
		// A handful of count-scaled creature mana abilities mis-parse to
		// the catch-all `untyped_effect` ModKind with the count-scaled
		// payload smuggled into args[0] as "add_{<color>}_per:<basis>"
		// (Elvish Archdruid: "{T}: Add {G} for each Elf you control").
		// That is unambiguously a §605.1a mana ability — recognize the
		// exact emitted shape so it resolves inline (and produces mana,
		// via the matching resolveResidualByText arm) instead of being
		// pushed onto the stack as a non-mana activated ability.
		if v.ModKind == "untyped_effect" && reAddManaPerResidual.MatchString(modArgString(v.Args, 0)) {
			return true
		}
		return false
	case *gameast.Sequence:
		for _, sub := range v.Items {
			if effectProducesMana(sub) {
				return true
			}
		}
	case *gameast.Conditional:
		// "For each color among permanents you control, add one mana of
		// that color" (Bloom Tender, Faeburrow Elder) and "if ..., add"
		// could add mana, so they are mana abilities (CR 605.1a).
		return effectProducesMana(v.Body) && (v.ElseBody == nil || effectProducesMana(v.ElseBody))
	case *gameast.Choice:
		// Modal mana abilities — "{T}: Add {W} or {U}" (pain lands, dual
		// lands, talismans, refuges, check lands, the bounce-land cycle,
		// …) — parse to a Choice whose options are each an AddMana. Per CR
		// §605.1a such an ability could put mana into a player's pool and
		// (since every mode is a pure AddMana) doesn't target, so it IS a
		// mana ability and MUST resolve inline per §605.3a — not be pushed
		// onto the stack where it could be illegally responded to and
		// couldn't be tapped mid-cost to pay for a spell. Require EVERY
		// option to produce mana so a modal ability with a non-mana mode
		// keeps its conservative stack-using classification (mirrors the
		// choose_color stance above). ~405 cards were mis-routed pre-fix.
		if len(v.Options) == 0 {
			return false
		}
		for _, opt := range v.Options {
			if !effectProducesMana(opt) {
				return false
			}
		}
		return true
	}
	return false
}

// manaProducingModKinds is the whitelist of ModificationEffect ModKinds
// that unambiguously add mana (and only mana). choose_color /
// choose_color_typed are deliberately excluded — "choose a color" is
// ambiguous (e.g. Meteor Crater's non-mana color pick), so those abilities
// keep their stack-using classification rather than risk mis-flagging a
// non-mana ability as a §605 mana ability.
var manaProducingModKinds = map[string]bool{
	"add_mana":        true,
	"add_mana_per":    true,
	"add_mana_effect": true,
}

// effectTargets returns true if the effect (or any nested sub-effect)
// references a targeted filter.
func effectTargets(e gameast.Effect) bool {
	if e == nil {
		return false
	}
	switch v := e.(type) {
	case *gameast.Damage:
		return v.Target.Targeted
	case *gameast.Destroy:
		return v.Target.Targeted
	case *gameast.Exile:
		return v.Target.Targeted
	case *gameast.Bounce:
		return v.Target.Targeted
	case *gameast.CounterSpell:
		return v.Target.Targeted
	case *gameast.Sequence:
		for _, sub := range v.Items {
			if effectTargets(sub) {
				return true
			}
		}
	case *gameast.Choice:
		// Recurse into modal options: a modal ability with a targeted mode
		// is NOT a mana ability (CR §605.1a) even if another mode adds
		// mana. (Defensive — effectProducesMana currently only flags a
		// Choice whose modes are all AddMana, which never target — but
		// keep the two checks consistent if that ever loosens.)
		for _, opt := range v.Options {
			if effectTargets(opt) {
				return true
			}
		}
	}
	return false
}

// applyManaAbilityRiders applies a rider that the parser emitted as a
// standalone Static sibling of an activated mana ability rather than
// folding it into the ability's own effect. The dominant case is the
// pain-land self_damage downside ("This land deals N damage to you"),
// which parses to a trailing Static{self_damage} disconnected from the
// "{T}: Add {W} or {U}" ability it modifies (Adarkar Wastes, Shivan Reef,
// Brushland, Tarnished Citadel, Grand Coliseum, Karplusan Forest, …).
// Because a Static ability is never resolved on its own, that downside was
// silently skipped — 25 pain lands tapped for mana with no life cost.
//
// The rider belongs to the PAINFUL tap — the colored/any-color mana
// ability. A coexisting free "{T}: Add {C}" tap deals no damage, so a
// pure-colorless-only AddMana ability is exempt UNLESS it is the card's
// only mana ability.
//
// Skipped when a per_card OnActivated handler owns the card: those
// handlers (Ancient Tomb) deal the rider damage themselves, so applying
// it here too would double it.
func applyManaAbilityRiders(gs *GameState, perm *Permanent, abilityIdx int) {
	if gs == nil || perm == nil || perm.Card == nil || perm.Card.AST == nil {
		return
	}
	if PerCardOwnsActivated(perm.Card.DisplayName()) {
		return
	}
	abilities := perm.Card.AST.Abilities
	if abilityIdx < 0 || abilityIdx >= len(abilities) {
		return
	}
	act, ok := abilities[abilityIdx].(*gameast.Activated)
	if !ok || act.Effect == nil {
		return
	}

	selfDmg := 0
	manaAbilityCount := 0
	for _, ab := range abilities {
		switch v := ab.(type) {
		case *gameast.Activated:
			if effectProducesMana(v.Effect) && !effectTargets(v.Effect) {
				manaAbilityCount++
			}
		case *gameast.Static:
			if v.Modification != nil && v.Modification.ModKind == "self_damage" {
				selfDmg = manaRiderAmount(v.Modification.Args)
			}
		}
	}
	if selfDmg <= 0 {
		return
	}
	// Only the painful tap deals damage: a colored/any-color ability, or
	// the card's sole mana ability (no free {C} alternative exists).
	if !manaEffectIsColoredOrAny(act.Effect) && manaAbilityCount > 1 {
		return
	}
	DealDamage(gs, perm.Controller, selfDmg, sourceName(perm))
}

// manaRiderAmount reads the damage amount from a self_damage Static's args
// (args[0]); defaults to 1 — the pain-land norm — when unspecified.
func manaRiderAmount(args []interface{}) int {
	if len(args) > 0 {
		if n, ok := asInt(args[0]); ok && n > 0 {
			return n
		}
	}
	return 1
}

// manaEffectIsColoredOrAny reports whether a mana effect produces colored
// or any-color mana (i.e. it is NOT a pure colorless-{C}-only producer).
func manaEffectIsColoredOrAny(e gameast.Effect) bool {
	switch v := e.(type) {
	case *gameast.AddMana:
		if v.AnyColorCount > 0 {
			return true
		}
		for _, sym := range v.Pool {
			for _, c := range sym.Color {
				if c != "C" {
					return true
				}
			}
		}
	case *gameast.Choice:
		for _, opt := range v.Options {
			if manaEffectIsColoredOrAny(opt) {
				return true
			}
		}
	case *gameast.Sequence:
		for _, sub := range v.Items {
			if manaEffectIsColoredOrAny(sub) {
				return true
			}
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Stax enforcement.
// ---------------------------------------------------------------------------

// ActivationSuppression describes why an activation was blocked.
type ActivationSuppression struct {
	Suppressed bool
	Reason     string // "null_rod", "cursed_totem", "grand_abolisher", "split_second"
}

// StaxCheck tests whether activating ability `abilityIdx` on `perm` by
// `seatIdx` is suppressed by any active stax piece. Returns the first
// applicable suppression, or {false, ""} if the activation is legal.
//
// Mana abilities are exempt from Null Rod (but NOT from Cursed Totem,
// which suppresses all creature activated abilities including mana).
func StaxCheck(gs *GameState, seatIdx int, perm *Permanent, abilityIdx int) ActivationSuppression {
	if gs == nil || perm == nil {
		return ActivationSuppression{}
	}

	isMana := IsManaAbility(perm, abilityIdx)

	// CR §613.1f — a permanent that has lost all abilities (Humility,
	// Lignify, Darksteel Mutation, Frogify, …) has no activated abilities
	// to activate, including MANA abilities. The activation path otherwise
	// reads raw Card.AST, which is unaware of the layer strip; this gate
	// enforces the removal. Scoped to the permanent's own printed AST
	// abilities — a strip nils every one of them, while abilities granted
	// by a later effect arrive through a different (non-AST-index) path.
	if perm.Card != nil && perm.Card.AST != nil &&
		abilityIdx >= 0 && abilityIdx < len(perm.Card.AST.Abilities) &&
		gs.HasLostAllAbilities(perm) {
		return ActivationSuppression{Suppressed: true, Reason: "abilities_removed"}
	}

	// Pithing Needle / Phyrexian Revoker / Disruptor Flute — activated
	// abilities of sources with the chosen name (chosen_card_name.go).
	if chosenNameBlocksActivation(gs, perm, abilityIdx) {
		return ActivationSuppression{Suppressed: true, Reason: "chosen_name"}
	}

	// CR §702.61a: split-second on the stack prevents activating
	// non-mana abilities.
	if !isMana && SplitSecondActive(gs) {
		return ActivationSuppression{Suppressed: true, Reason: "split_second"}
	}

	// Null Rod / Collector Ouphe: artifact non-mana activations.
	if perm.IsArtifact() && !isMana {
		if gs.Flags != nil && gs.Flags["null_rod_count"] > 0 {
			return ActivationSuppression{Suppressed: true, Reason: "null_rod"}
		}
	}

	// Cursed Totem: ALL creature activated abilities (including mana).
	if perm.IsCreature() {
		if gs.Flags != nil && gs.Flags["cursed_totem_count"] > 0 {
			return ActivationSuppression{Suppressed: true, Reason: "cursed_totem"}
		}
	}

	// Grand Abolisher: opponents can't activate abilities of artifacts,
	// creatures, or enchantments during the Abolisher-controller's turn.
	// The Abolisher's controller IS allowed to activate freely.
	if gs.Flags != nil && seatIdx != gs.Active {
		flagKey := "grand_abolisher_active_seat_" + itoa(gs.Active)
		if gs.Flags[flagKey] > 0 {
			if perm.IsArtifact() || perm.IsCreature() || perm.IsEnchantment() {
				return ActivationSuppression{Suppressed: true, Reason: "grand_abolisher"}
			}
		}
	}

	return ActivationSuppression{}
}

// ---------------------------------------------------------------------------
// ActivateAbility — the central entry point.
// ---------------------------------------------------------------------------

// ActivateAbility is the CR §602.1 entry point for activating an activated
// ability on a permanent. Non-mana abilities are pushed onto the stack as
// StackItem{Kind: "activated"} so opponents receive priority (CR §602.1d).
// Mana abilities resolve inline per CR §605.
//
// Steps:
//  1. Stax check — abort if suppressed.
//  2. Pay activation cost (tap + mana for MVP).
//  3. If mana ability: resolve inline via InvokeActivatedHook / ResolveEffect.
//  4. If non-mana: push StackItem onto stack, run priority round, then
//     resolve when all players pass.
//
// Returns an error if the activation is illegal.
func ActivateAbility(gs *GameState, seatIdx int, perm *Permanent, abilityIdx int, targets []Target) error {
	if gs == nil {
		return &CastError{Reason: "nil game"}
	}
	if seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return &CastError{Reason: "invalid seat"}
	}
	if perm == nil || perm.Card == nil {
		return &CastError{Reason: "nil permanent"}
	}
	// A phased-out permanent is treated as though it doesn't exist (CR
	// 702.26b): its abilities can't be activated. Robe of Stars phased its
	// bearer and itself out each upkeep and was then activated again,
	// phased out, 2-5 times a turn (tape r20 g1902).
	if perm.PhasedOut {
		return &CastError{Reason: "phased_out"}
	}
	// "Has all activated abilities of ..." (borrowed_activated.go): the
	// borrowed set is current before the index is read.
	refreshBorrowedActivated(gs, perm)

	// Predefined NON-mana artifact tokens (Clue/Food/Blood/Map) carry no AST,
	// so the AST dispatch below can't run their built-in sacrifice ability.
	// Route them to the canonical token-ability primitive. (Mana tokens —
	// Treasure/Gold/Powerstone — go through ApplyArtifactMana instead.)
	if predefinedTokenSacSubtype(perm) != "" {
		if ActivatePredefinedTokenAbility(gs, seatIdx, perm) {
			return nil
		}
		return &CastError{Reason: "cannot_activate_token_ability"}
	}

	// Validate ability index.
	var ab *gameast.Activated
	activationX := 0 // #1291 — X chosen for an {X} activation cost
	if perm.Card.AST != nil && abilityIdx >= 0 && abilityIdx < len(perm.Card.AST.Abilities) {
		if a, ok := perm.Card.AST.Abilities[abilityIdx].(*gameast.Activated); ok {
			ab = a
		}
	}
	// If we can't find the Activated ability on the AST, this might still
	// be a per_card-registered activation. Allow it through — the per_card
	// hook is the authoritative handler.

	// 0.5. Exhaust check — "activate each exhaust ability only once."
	// Exhaust abilities have TimingRestriction == "exhaust" in the AST.
	// Once used, perm.Flags["exhaust_used_<idx>"] is set permanently.
	if (IsExhaustAbility(perm, abilityIdx) || IsPowerUpAbility(perm, abilityIdx)) && IsExhausted(perm, abilityIdx) {
		gs.LogEvent(Event{
			Kind:   "exhaust_already_used",
			Seat:   seatIdx,
			Source: perm.Card.DisplayName(),
			Details: map[string]interface{}{
				"ability_idx": abilityIdx,
				"rule":        "exhaust",
			},
		})
		return &CastError{Reason: "exhaust_already_used"}
	}

	// 0.6. "Activate only once each turn" (CR 602.5b), stamped per object;
	// boast's attack requirement; ability-word conditions (#1227).
	if !ActivationLimitAllows(gs, perm, abilityIdx) {
		limit, reason := "once_each_turn", "activation_limit_once_each_turn"
		if !activationConditionHolds(gs, perm, abilityIdx) {
			limit, reason = "ability_word_condition", "activation_condition_unmet"
		} else if !activationWindowAllows(gs, perm, abilityIdx) {
			limit, reason = "activation_window", "activation_window_closed"
		} else if IsBoastAbility(perm, abilityIdx) && !AttackedThisTurn(gs, perm) {
			limit, reason = "boast_not_attacked", "boast_not_attacked_this_turn"
		}
		gs.LogEvent(Event{
			Kind:   "activation_limit_reached",
			Seat:   seatIdx,
			Source: perm.Card.DisplayName(),
			Details: map[string]interface{}{
				"ability_idx": abilityIdx,
				"limit":       limit,
				"rule":        "602.5b",
			},
		})
		return &CastError{Reason: reason}
	}

	// A per_card activation policy that knows the ability has no legal
	// target (CR 602.2b; percard_activation_policy.go: Gelatinous Cube's
	// Dissolve with nothing exiled with it).
	if avail, known := activationPolicyTargets(gs, seatIdx, perm, abilityIdx); known && !avail {
		return &CastError{Reason: "no_legal_target"}
	}

	// plannedSacrifice carries the activation cost's predicted sacrifice
	// victim from the announcement-time pick (step 0.7, where it is
	// excluded from the legal target set) to the payment site (step 2,
	// which sacrifices exactly this permanent). nil when the ability has
	// no sacrifice cost or no announce-time pick ran.
	var plannedSacrifice *Permanent
	var plannedVictims []*Permanent

	activationRules := specs.ActivatedAbility(perm.Card.DisplayName(), abilityIdx)
	if activationRules.SacrificeCreature {
		if ab == nil {
			ab = &gameast.Activated{}
		}
		activation := *ab
		activation.Cost.Sacrifice = &gameast.Filter{Base: "creature", YouControl: true}
		activation.Effect = nil // the per-card handler uses the paid sacrifice
		ab = &activation
	}
	if activationRules.TargetPlayer {
		filter := gameast.Filter{Base: "player", Targeted: true}
		if targets == nil {
			targets = AnnounceTargets(gs, perm, seatIdx, filter)
		}
		if len(targets) != 1 || !targetInLegalSet(targets[0], legalSinglePlayerTargets(gs, filter, seatIdx)) {
			return &CastError{Reason: "no_legal_mill_target"}
		}
	}

	var milledTarget milledActivationTarget
	if rule := activationRules.MilledReturn; rule.CardType != "" {
		legal := milledGraveyardTargets(gs, rule.CardType)
		if targets == nil && len(legal) > 0 {
			choice := legal[0]
			if hat := gs.Seats[seatIdx].Hat; hat != nil {
				filter := gameast.Filter{Base: rule.CardType, Targeted: true}
				picked := hat.ChooseTarget(gs, seatIdx, filter, legal)
				if targetInLegalSet(picked, legal) {
					choice = picked
				}
			}
			targets = []Target{choice}
		}
		if len(targets) != 1 || !targetInLegalSet(targets[0], legal) {
			return &CastError{Reason: "no_legal_milled_graveyard_target"}
		}
		milledTarget = milledActivationTarget{rule: rule, timestamp: targets[0].Card.milledGraveyardStamp}
	}

	counterTargetsAnnounced := false
	if ab != nil {
		if _, _, ok := creatureCounterTargetBounds(ab.Effect); ok {
			if ab.Cost.Sacrifice != nil {
				plannedVictims = FindSacrificeVictims(gs, seatIdx, perm, ab)
				if len(plannedVictims) > 0 {
					plannedSacrifice = plannedVictims[0]
				}
			}
			picked, err := planCreatureCounterTargets(gs, perm, seatIdx, ab.Effect, targets, plannedSacrifice)
			if err != nil {
				return err
			}
			targets, counterTargetsAnnounced = picked, true
		}
	}

	// 0.7. Announcement-time target legality. CR §602.2b: targets for an
	// activated ability are chosen as the ability is activated. §115.2 +
	// the keyword targeting rules (§702.11 hexproof, §702.18 shroud,
	// §702.16 protection) gate them at this point. PickTarget already
	// enforces this when the AI builds the target list; ActivateAbility
	// is the central trust boundary — validate again so per-card / fuzz /
	// fixture callers can't bypass.
	if len(targets) > 0 {
		var srcCard *Card
		if perm != nil {
			srcCard = perm.Card
		}
		if err := ValidateTargetsAtAnnouncement(gs, seatIdx, srcCard, targets, nil); err != nil {
			return err
		}
	} else if ab != nil && !counterTargetsAnnounced {
		// Announcement-time pick (r62, replacing the r61 PR-3 discard-the-
		// result probe). CR §601.2c / §602.2b: an ability that REQUIRES a
		// target can't be activated unless a legal target exists — reject
		// BEFORE paying any cost, exactly as before. For single-target
		// shapes we now pick the target for real (consulting the seat's Hat
		// per §608.2a) and stamp it on the activation so resolution honors
		// it; fixed-multi shapes ("two target creatures") keep the old
		// probe + lazy resolution. CONSERVATIVE: only the curated
		// required-target effect set gates here; everything else activates
		// as before.
		probe := &StackItem{Source: perm, Effect: ab.Effect}
		filter, ok := requiredTargetFilter(probe)
		if !ok {
			// A placeholder ability's target lives only in its oracle
			// text (placeholder_targets.go).
			filter, ok = placeholderActivatedTargetFilter(perm.Card, abilityIdx)
		}
		if !ok {
			// A token-copy target or an untyped effect that starts with
			// its target (activation_target_gate.go).
			filter, ok = activationRequiredTargetFilter(ab)
		}
		if !ok {
			// A beneficial single target ("another target creature gains
			// lifelink", "target creature gets +2/+2") is not in the
			// required-target gate, so it was never announced: resolution
			// then picked with neutral intent, which prefers an opponent's
			// creature (Heliod, Sun-Crowned gave an opponent's creature
			// lifelink instead of its controller's Walking Ballista). Spells
			// already announce these shapes (announceTargetFilter); announce
			// them here too, letting the Hat choose (CR 602.2b). No legal
			// target keeps the old behaviour: it does not reject.
			if bf, bok := beneficialSingleTargetFilter(ab.Effect); bok {
				if picked := AnnounceTargetsForEffect(gs, perm, seatIdx, bf, ab.Effect); len(picked) > 0 {
					targets = picked
				}
			}
		}
		if ok {
			// r62.1 — predict the activation cost's sacrifice victim BEFORE
			// picking targets, and exclude it from the legal set. A
			// sacrifice-self ability (Gremlin Mine / Crater Elemental /
			// Ingenuity Engine class) could otherwise announce the
			// about-to-be-sacrificed permanent as its own target — the
			// target is then guaranteed dead before the ability reaches the
			// stack (§608.2c legality finding, 5 hits in the r62 chaos run).
			// The predicted victim is remembered and reused at cost payment
			// so the exclusion and the actual sacrifice can never diverge
			// (FindSacrificeTarget consults the Hat; asking twice could
			// pick two different victims).
			if ab.Cost.Sacrifice != nil {
				plannedVictims = FindSacrificeVictims(gs, seatIdx, perm, ab)
				if len(plannedVictims) > 0 {
					plannedSacrifice = plannedVictims[0]
				}
			}
			rejected := false
			var picked []Target
			if len(plannedVictims) > 0 {
				picked = AnnounceTargetsForEffect(gs, perm, seatIdx, filter, ab.Effect, plannedVictims...)
			} else {
				picked = AnnounceTargetsForEffect(gs, perm, seatIdx, filter, ab.Effect)
			}
			if len(picked) > 0 {
				targets = picked
			} else {
				// AnnounceTargets declines out-of-scope shapes (fixed-multi
				// quantifiers, forced self/equipped references) as well as
				// genuinely-empty legal sets — fall back to the r61 PR-3
				// probe to tell those apart, preserving the old
				// "no legal target → reject before any cost" contract.
				rejected = len(PickTarget(gs, perm, filter)) == 0
			}
			if rejected {
				gs.LogEvent(Event{
					Kind:   "activation_rejected",
					Seat:   seatIdx,
					Source: perm.Card.DisplayName(),
					Details: map[string]interface{}{
						"ability_idx": abilityIdx,
						"reason":      "no_legal_target",
						"rule":        "602.2b",
					},
				})
				return &CastError{Reason: "no_legal_target"}
			}
		}
	}

	// 1. Stax check.
	supp := StaxCheck(gs, seatIdx, perm, abilityIdx)
	if supp.Suppressed {
		gs.LogEvent(Event{
			Kind:   "activation_suppressed",
			Seat:   seatIdx,
			Source: perm.Card.DisplayName(),
			Details: map[string]interface{}{
				"ability_idx": abilityIdx,
				"reason":      supp.Reason,
				"rule":        "602.1b",
			},
		})
		return &CastError{Reason: "suppressed:" + supp.Reason}
	}

	// Ride-along legality validator (legality.go): snapshot announcement-
	// time state BEFORE any cost is paid. nil-receiver no-op when off.
	legalityObs := gs.Legality.BeginActivation(gs, seatIdx, perm, abilityIdx, ab)

	// 2. Pay activation cost (MVP: tap cost + mana cost).
	seat := gs.Seats[seatIdx]

	// Loyalty cost (CR §606.5) — paid first: it is all-or-nothing and
	// needs no rollback, unlike the tap/mana pair below. A planeswalker
	// loyalty ability adjusts the walker's loyalty counters and NEVER
	// the player's life; a minus ability is only legal when the walker
	// has at least that many counters. isLoyaltyAbility also drives the
	// §606.3 once-per-turn check and disables the PayLife branch below
	// (legacy datasets parsed minus costs into PayLife — that number is
	// a loyalty adjustment, not a life payment).
	isLoyaltyAbility := false
	loyaltyDelta := 0
	if perm.IsPlaneswalker() && ab != nil {
		if d, ok := LoyaltyCost(ab); ok {
			isLoyaltyAbility = true
			loyaltyDelta = d
		} else if LoyaltyCostIsX(ab) {
			// "−X" (tape r19 g1804: Tezzeret the Seeker's −X fetched an
			// artifact and removed no loyalty). X is chosen now and its
			// loyalty paid; the effect reads it from the stack item.
			isLoyaltyAbility = true
			if !(perm.Flags != nil && perm.Flags["loyalty_used_this_turn"] > 0) {
				activationX = chooseLoyaltyX(gs, seatIdx, perm)
			}
			loyaltyDelta = -activationX
		} else if ab.Cost.PayLife != nil && *ab.Cost.PayLife > 0 {
			isLoyaltyAbility = true
			loyaltyDelta = -*ab.Cost.PayLife
		}
	}
	if isLoyaltyAbility {
		// §606.3: a player may activate a loyalty ability of a permanent
		// only once each turn. The flag is set in step 2.5 below and
		// cleared at turn end (phases.go).
		if perm.Flags != nil && perm.Flags["loyalty_used_this_turn"] > 0 {
			return &CastError{Reason: "loyalty_already_used"}
		}
		if err := payLoyaltyCost(gs, seatIdx, perm, loyaltyDelta); err != nil {
			return err
		}
	}

	// paidSacrifice remembers the permanent sacrificed to pay this
	// activation's cost so resolution can hand it to the per_card handler
	// as ctx["sacrificed_perm"] — Lyzolda-class abilities ("Sacrifice a
	// creature: ... if the sacrificed creature was red/black ...") read
	// the victim's characteristics at resolution, and before r63 the
	// dispatcher dropped that information on the floor.
	var paidSacrifice *Permanent
	var sacrificedPower int
	if ab != nil {
		// Remove-counter cost (CR §602.1b) — "Remove N <kind> counters from
		// this permanent: …". Enforced FIRST so an unaffordable activation
		// rejects before any other cost is paid (nothing to roll back). The
		// cost lives either in the structured Cost.RemoveCountersN/Knd fields
		// or, for the ~346 cards the parser leaves unstructured, as a raw
		// Cost.Extra string ("remove three spore counters from this creature")
		// — RemoveCounterCostSpec reads both. Until now neither form was paid,
		// so any such ability whose only cost was the counter removal (Elvish
		// Farmer's "remove three spore counters: create a Saproling", spore /
		// fungus engines, charge-counter sinks, …) was FREE and unboundedly
		// activatable → board-explosion non-termination (firespot r63).
		//
		// Skipped when a per_card handler owns this card's activated ability —
		// that handler is authoritative for the cost and already removes the
		// counters itself, so generic enforcement would double-remove. Mirrors
		// the mana-ability rider de-dup (PerCardOwnsActivated).
		if n, kind, ok := RemoveCounterCostSpec(ab.Cost); ok && !PerCardOwnsActivated(perm.Card.DisplayName()) {
			if perm.Counters == nil || perm.Counters[kind] < n {
				return &CastError{Reason: "insufficient_counters"}
			}
			perm.Counters[kind] -= n
			// The counters change its power/toughness (a +1/+1 cost leaves
			// a Walking Ballista smaller, a 0/0 with none dies to 704.5f).
			gs.InvalidateCharacteristicsCache()
			gs.LogEvent(Event{
				Kind:   "remove_counter",
				Seat:   seatIdx,
				Amount: n,
				Source: perm.Card.DisplayName(),
				Details: map[string]interface{}{
					"counter_kind": kind,
					"reason":       "activation_cost",
					"rule":         "602.1b",
				},
			})
		}
		// Forage cost (CR §701.61) — "{cost}, Forage: ...". Verify up front
		// that the seat can forage so an unaffordable activation rejects
		// before any other cost is paid (nothing to roll back); the actual
		// forage payment happens after the other costs succeed (below) so a
		// later cost failure doesn't waste it. Skipped when a per_card
		// handler owns the activation — that handler is authoritative for
		// the cost (mirrors the remove-counter de-dup).
		foragesCost := costHasForage(ab.Cost) && !PerCardOwnsActivated(perm.Card.DisplayName())
		if foragesCost && !CanForage(gs, seatIdx) {
			return &CastError{Reason: "cannot_forage"}
		}
		// #1291 — "exile N cards from your graveyard" costs (Cost.Extra).
		// Chosen and checked up front like forage, paid after the other
		// costs succeed. Skipped when a per_card handler owns the ability.
		var gyExilePicks []*Card
		var gyExileX []*Card // the X cards of an "exile X cards" cost
		if !PerCardOwnsActivated(perm.Card.DisplayName()) {
			if costs := graveyardExileCosts(ab); len(costs) > 0 {
				picks, ok := pickGraveyardExileCost(seat, costs)
				if !ok {
					return &CastError{Reason: "cannot_exile_from_graveyard"}
				}
				gyExilePicks = picks
			}
		}
		// "Mill a card" costs (mill_cost.go): checked up front, paid with
		// the other Extra costs.
		millCost := 0
		if !PerCardOwnsActivated(perm.Card.DisplayName()) {
			millCost = millCostCount(ab)
			if millCost > len(seat.Library) {
				return &CastError{Reason: "cannot_mill"}
			}
		}
		// "Tap N untapped <permanents> you control" costs (tap_untapped_cost.go).
		var tapPicks []*Permanent
		if !PerCardOwnsActivated(perm.Card.DisplayName()) {
			picks, ok := pickTapUntappedCost(gs, seatIdx, perm, ab)
			if !ok {
				return &CastError{Reason: "cannot_tap_untapped_cost"}
			}
			tapPicks = picks
		}
		// Tap cost.
		if ab.Cost.Tap {
			if perm.Tapped {
				return &CastError{Reason: "already_tapped"}
			}
			// Summoning-sick creatures can't use tap-symbol abilities
			// (CR §302.6) — UNLESS they have haste. CR §702.10c: "If a
			// creature has haste, its controller can activate its
			// activated abilities whose cost includes the tap symbol or
			// the untap symbol even if that creature hasn't been
			// controlled by that player continuously since their most
			// recent turn began."
			//
			// r102: §702.10 has two arms and only ONE of them was here.
			// canAttackGS carries §702.10b (the attack arm) with its haste
			// check; this, the §702.10c arm, had none, so a creature that
			// entered with haste — Hall of the Bandit Lord, Lightning
			// Greaves, Anger — could attack but could not use its own {T}
			// ability. Layer-aware read, so an anthem- or graveyard-granted
			// haste counts.
			if perm.SummoningSick && perm.IsCreature() && !keywordActive(gs, perm, "haste") {
				return &CastError{Reason: "summoning_sick"}
			}
			perm.Tapped = true
			gs.LogEvent(Event{
				Kind:   "tap",
				Seat:   seatIdx,
				Source: perm.Card.DisplayName(),
				Details: map[string]interface{}{
					"reason": "activation_cost",
					"rule":   "602.1",
				},
			})
			// Dispatch tap_event for cards like Magda, Brazen Outlaw
			// and Emmara, Soul of the Accord.
			FireCardTrigger(gs, "tap_event", map[string]interface{}{
				"seat": seatIdx,
				"perm": perm,
			})
			FireTapEventASTTriggers(gs, perm)
		}
		// Mana cost.
		if ab.Cost.Mana != nil {
			cost := ab.Cost.Mana.CMC()
			// CR §702.193 Power-up — if this permanent entered the battlefield
			// this turn, reduce the ability's cost by the permanent's mana
			// value (floor 0).
			if IsPowerUpAbility(perm, abilityIdx) && perm.EnteredThisTurn {
				cost -= manaCostOf(perm.Card)
				if cost < 0 {
					cost = 0
				}
			}
			// #1291 — {X} in an activation cost (CR 107.3): X is chosen as
			// the ability is activated and paid with the rest of the cost.
			// It was never chosen or paid (CMC counts X as 0), so every {X}
			// ability was free and its effect read X = 0. The activator
			// takes the largest X its pool affords; the chosen X is locked
			// on the stack item for the effect.
			xColors := []string(nil)
			if xs := manaCostXCount(ab.Cost.Mana); xs > 0 {
				activationX = max(0, (seat.ManaPool-cost)/xs)
				// A per_card policy can choose X (Gelatinous Cube's
				// Dissolve: X is the mana value of a card exiled with it).
				if pol, ok := activationPolicyFor(perm, abilityIdx); ok && pol.ChooseX != nil {
					x, legal := pol.ChooseX(gs, perm, activationX)
					if !legal || x < 0 || x > activationX {
						if ab.Cost.Tap {
							perm.Tapped = false
						}
						return &CastError{Reason: "no_legal_x"}
					}
					activationX = x
				}
				// "Spend only black mana on X" (Crypt Rats, #1291): X is
				// at most the allowed-colour mana in the pool.
				if xColors = xSpendColors(perm.Card); len(xColors) > 0 {
					activationX = min(activationX, restrictedXCap(seat, xColors)/xs)
					if activationX == 0 {
						// No mana of the allowed colour: an X=0 activation
						// does nothing and costs nothing, and was repeated
						// dozens of times a turn.
						if ab.Cost.Tap {
							perm.Tapped = false
						}
						return &CastError{Reason: "insufficient_colored_mana"}
					}
				}
				// "Exile X cards from your graveyard" (Necropolis Fiend):
				// X is also at most the cards that can be exiled.
				if gx, ok := graveyardExileXCost(ab); ok && !PerCardOwnsActivated(perm.Card.DisplayName()) {
					activationX = min(activationX, graveyardExileXCap(seat, gx, gyExilePicks))
					if activationX == 0 {
						if ab.Cost.Tap {
							perm.Tapped = false
						}
						return &CastError{Reason: "cannot_exile_from_graveyard"}
					}
					gyExileX = pickGraveyardExileX(seat, gx, gyExilePicks, activationX)
				}
				cost += activationX * xs
			}
			// Phyrexian pips (CR 107.4f): each is paid with mana of its
			// colour or 2 life, decided before anything is paid
			// (phyrexian_activation.go).
			payStr := activationManaString(ab.Cost.Mana)
			phyLife := 0
			if manaCostHasPhyrexian(ab.Cost.Mana) {
				s, lifePips, ok := planPhyrexianPips(seat, ab.Cost.Mana)
				if !ok {
					if ab.Cost.Tap {
						perm.Tapped = false
					}
					return &CastError{Reason: "insufficient_phyrexian_payment"}
				}
				payStr, phyLife = s, 2*lifePips
				cost -= lifePips
			}
			// Tape r15 g1406: spend-restricted mana ("Spend this mana only
			// to cast an artifact spell" — Castle Doom) can't pay for an
			// activated ability unless its restriction says so.
			activationPool := EnsureTypedPool(seat)
			restrictedPool := len(activationPool.Restricted) > 0
			if seat.ManaPool < cost || (restrictedPool && !activationPool.CanPayGeneric(cost, "activated")) {
				// Untap if we tapped for cost but can't pay mana.
				if ab.Cost.Tap {
					perm.Tapped = false
				}
				return &CastError{Reason: "insufficient_mana"}
			}
			if restrictedPool && len(xColors) == 0 {
				for i := 0; i < cost; i++ {
					debitGenericPip(activationPool, "activated")
				}
				seat.ManaPool = activationPool.Total()
			} else if len(xColors) > 0 && activationX > 0 {
				// Pay X from the allowed colours first, then the rest.
				xs := manaCostXCount(ab.Cost.Mana)
				p := EnsureTypedPool(seat)
				payXFromColors(p, xColors, activationX*xs, "activation")
				seat.ManaPool = p.Total()
				seat.ManaPool -= cost - activationX*xs
			} else if costStr := payStr; activationHasColoredPips(costStr) {
				// Tape r19 g1803: Wolfbitten Captive's {1}{G} was paid with
				// Sol Ring's {C}{C}. Each coloured pip of an activation cost
				// needs mana of its colour (CR 107.4a), as a spell's
				// does; a float tapped for the wrong colours is re-tapped
				// first (float_reroute.go).
				p := EnsureTypedPool(seat)
				if !CanSupplyColoredPipsForCost(p, costStr) {
					RerouteFloatFor(gs, seat, costStr)
					p = EnsureTypedPool(seat)
				}
				paid, ok := printedManaPayment(*p, costStr, cost, "activated")
				if !ok {
					if ab.Cost.Tap {
						perm.Tapped = false
					}
					return &CastError{Reason: "insufficient_colored_mana"}
				}
				*p = paid
				// ManaPool stays the authority for the total (a legacy
				// pool can hold more than the typed buckets show);
				// SyncManaAfterSpend reconciles below.
				seat.ManaPool -= cost
			} else {
				seat.ManaPool -= cost
			}
			SyncManaAfterSpend(seat)
			if cost > 0 {
				gs.LogEvent(Event{
					Kind:   "pay_mana",
					Seat:   seatIdx,
					Amount: cost,
					Source: perm.Card.DisplayName(),
					Details: map[string]interface{}{
						"reason": "activation_cost",
						"rule":   "602.1",
					},
				})
			}
			if phyLife > 0 {
				gs.Legality.NotePhyrexianLife(seatIdx, phyLife/2)
				LoseLife(gs, seatIdx, phyLife, perm.Card.DisplayName())
				gs.LogEvent(Event{
					Kind:   "pay_life",
					Seat:   seatIdx,
					Amount: phyLife,
					Source: perm.Card.DisplayName(),
					Details: map[string]interface{}{
						"reason": "phyrexian_mana",
						"rule":   "107.4f",
					},
				})
			}
		}
		// Life cost. Skipped for loyalty abilities: a PayLife on a
		// planeswalker is a legacy encoding of the loyalty adjustment
		// (already paid in loyalty counters above), never a life cost.
		if ab.Cost.PayLife != nil && *ab.Cost.PayLife > 0 && !isLoyaltyAbility {
			lc := *ab.Cost.PayLife
			if seat.Life <= lc {
				if ab.Cost.Tap {
					perm.Tapped = false
				}
				return &CastError{Reason: "insufficient_life"}
			}
			LoseLife(gs, seatIdx, lc, perm.Card.DisplayName())
		}
		// Sacrifice cost (CR §602.1b) — "sacrifice [filter]" or sacrifice self.
		if ab.Cost.Sacrifice != nil {
			// r62.1 — reuse the victim predicted at announcement (see step
			// 0.7) so the announce-time exclusion and the paid cost agree;
			// fall back to a fresh pick for caller-supplied-target paths
			// (no prediction ran) or if the predicted victim left the
			// battlefield in between.
			// #1140 follow-up: the full cost — "three Rats", "another
			// creature", "~" — read from the cost text (sacrifice_cost.go).
			victims := plannedVictims
			for _, v := range victims {
				if !permanentOnBattlefield(gs, v) {
					victims = nil
					break
				}
			}
			if len(victims) == 0 {
				victims = FindSacrificeVictims(gs, seatIdx, perm, ab)
			}
			if len(victims) == 0 {
				if ab.Cost.Tap {
					perm.Tapped = false
				}
				return &CastError{Reason: "no_sacrifice_target"}
			}
			sacrificedPower = gs.PowerOf(victims[0])
			for _, v := range victims {
				SacrificePermanent(gs, v, "activation_cost")
			}
			paidSacrifice = victims[0]
		}
		// Discard cost — discard N cards from hand. Routes through
		// DiscardCard so CR §702.35a Madness replacement, §702.187
		// Mayhem tracking, Necropotence skip-draw rerouting, the
		// card_discarded trigger (Liliana's Caress / Waste Not /
		// Tergrid), and Turn.Discarded stat all see the discard. Pre-
		// r60-normalize this path direct-spliced seat.Hand and
		// silently bypassed every one of those rules — every
		// activated ability with "discard a card" in its cost
		// (Compulsive Research-style activations, exhume-cost
		// abilities, etc.) was broken.
		if ab.Cost.Discard != nil && *ab.Cost.Discard > 0 {
			n := *ab.Cost.Discard
			if len(seat.Hand) < n {
				if ab.Cost.Tap {
					perm.Tapped = false
				}
				return &CastError{Reason: "insufficient_cards_to_discard"}
			}
			for i := 0; i < n; i++ {
				if len(seat.Hand) == 0 {
					break
				}
				idx := len(seat.Hand) - 1
				card := seat.Hand[idx]
				DiscardCard(gs, card, seatIdx)
				gs.LogEvent(Event{
					Kind:   "discard",
					Seat:   seatIdx,
					Source: perm.Card.DisplayName(),
					Details: map[string]interface{}{
						"card":   card.DisplayName(),
						"reason": "activation_cost",
						"rule":   "602.1",
					},
				})
			}
		}
		// Discard-your-hand cost (CR §602.1b). The parser emits this as a
		// free-text "discard your hand" entry in Cost.Extra rather than a
		// numeric Cost.Discard, so the structured Discard block above never
		// saw it — every "discard your hand, …: …" ability was being
		// activated for free. This bites the mana abilities Lion's Eye
		// Diamond and Diamond Lion ("discard your hand, Sacrifice this:
		// Add three mana of any one color") — they're §605.1a mana
		// abilities that resolve inline (AddMana), but until now did so
		// without paying the hand. Discarding the whole hand is always
		// affordable (zero cards is a legal "discard your hand"), so no
		// affordability gate / tap-rollback is needed. Routes through
		// DiscardCard so Madness/Mayhem/Tergrid/card_discarded triggers and
		// Turn.Discarded all observe it, exactly like the numeric path.
		for _, extra := range ab.Cost.Extra {
			if !strings.EqualFold(strings.TrimSpace(extra), "discard your hand") {
				continue
			}
			for n := len(seat.Hand); n > 0 && len(seat.Hand) > 0; n-- {
				card := seat.Hand[len(seat.Hand)-1]
				DiscardCard(gs, card, seatIdx)
				gs.LogEvent(Event{
					Kind:   "discard",
					Seat:   seatIdx,
					Source: perm.Card.DisplayName(),
					Details: map[string]interface{}{
						"card":   card.DisplayName(),
						"reason": "activation_cost",
						"rule":   "602.1b",
					},
				})
			}
			break
		}
		// Forage cost payment (CR §701.61). Affordability was verified up
		// front (foragesCost gate above); pay it last so a failure of an
		// earlier structured cost (insufficient mana/life) rejects the
		// activation before any graveyard card is exiled / Food sacrificed.
		if foragesCost {
			Forage(gs, seatIdx, perm.Card.DisplayName())
		}
		if len(gyExileX) > 0 {
			gyExilePicks = append(gyExilePicks, gyExileX...)
		}
		if len(gyExilePicks) > 0 {
			payGraveyardExileCost(gs, seatIdx, perm, gyExilePicks)
		}
		if len(tapPicks) > 0 {
			payTapUntappedCost(gs, seatIdx, perm, tapPicks)
		}
		if millCost > 0 {
			MillBatch(gs, []int{seatIdx}, millCost, perm)
		}
		// Exile-self cost (Channel and similar).
		if ab.Cost.ExileSelf {
			removePermanentFromBattlefield(gs, perm)
			seat.Exile = append(seat.Exile, perm.Card)
			gs.LogEvent(Event{
				Kind:   "exile",
				Seat:   seatIdx,
				Source: perm.Card.DisplayName(),
				Details: map[string]interface{}{
					"reason": "activation_cost",
					"rule":   "602.1",
				},
			})
		}
	}

	// 2.5. Planeswalker loyalty — §606.3: only one loyalty ability per turn.
	// All activated abilities on planeswalkers are loyalty abilities.
	if perm.IsPlaneswalker() {
		if perm.Flags == nil {
			perm.Flags = map[string]int{}
		}
		perm.Flags["loyalty_used_this_turn"] = 1
	}
	// 2.6. Costs are paid: consume the once-each-turn use.
	markActivationLimitUsed(gs, perm, abilityIdx)

	// 3. Determine mana ability status.
	isMana := IsManaAbility(perm, abilityIdx)

	// Resolve the effect.
	var eff gameast.Effect
	if ab != nil {
		eff = ab.Effect
	}

	if isMana {
		// Mana abilities resolve inline per CR §605.3a — they don't use
		// the stack and can't be responded to.
		gs.LogEvent(Event{
			Kind:   "activate_mana_ability",
			Seat:   seatIdx,
			Source: perm.Card.DisplayName(),
			Details: map[string]interface{}{
				"ability_idx": abilityIdx,
				"rule":        "605.3a",
			},
		})
		// Mana abilities still mint an AB AbilityInstance for lineage
		// (any token / copy mints inside the effect resolution stamp it
		// as their EnablerInstanceID). EnablerInstanceID stays empty —
		// activated mana abilities have no triggering event.
		manaAB := NewAbilityInstance(gs, perm, seatIdx,
			fmt.Sprintf("act:%d", abilityIdx), "", nil)
		pushIIDEnabler(gs, manaAB.InstanceID)
		// Try per_card hook first; fall back to AST effect.
		manaCtx := map[string]interface{}{
			"controller": seatIdx,
			"targets":    targets,
		}
		if paidSacrifice != nil {
			manaCtx["sacrificed_perm"] = paidSacrifice
		}
		InvokeActivatedHook(gs, perm, abilityIdx, manaCtx)
		if eff != nil && !PerCardOwnsActivatedEffect(perm.Card.DisplayName(), abilityIdx) {
			ResolveEffect(gs, perm, eff)
			// Later sentences of the same mana ability ("{T}: Add {G}{G}.
			// You gain 2 life." — The Great Henge) resolve with it (CR
			// 605.3b); the stack path already ran them.
			resolveContinuations(gs, perm, abilityIdx)
		}
		// Apply any rider the parser split off into a standalone Static
		// sibling (pain-land self_damage downside, …) — see CR §605.1a:
		// the rider is part of the same mana ability and resolves inline
		// with it.
		applyManaAbilityRiders(gs, perm, abilityIdx)
		if ab.Cost.Tap {
			fireSelfTappedForMana(gs, perm)
		}
		popIIDEnabler(gs)
		// Exhaust: mark used after inline resolution (mana-ability path).
		if IsExhaustAbility(perm, abilityIdx) || IsPowerUpAbility(perm, abilityIdx) {
			MarkExhausted(perm, abilityIdx)
		}
		// Ride-along legality validator: inline mana ability complete
		// (no stack item per CR §605.3a). nil-receiver no-op when off.
		// The reason tag lets the phase-3 mana-ability check re-derive
		// CR 605.1a independently and flag inline resolutions of
		// abilities that are NOT mana abilities.
		legalityObs.SetNoStackReason("mana_ability")
		gs.Legality.FinishActivation(gs, legalityObs, nil)
		return nil
	}

	// 3.9 (r62.1) — post-cost target re-validation, mirroring the
	// resolution-time §608.2b gate. Paying the activation cost can remove
	// an announced target (a sacrifice cost's death triggers, or the
	// sacrifice victim itself on caller-supplied-target paths). Per CR
	// §608.2b an ability whose targets have ALL become illegal is
	// countered; costs stay paid. Doing the check HERE — before the item
	// is placed on the stack — keeps an illegal target from ever being
	// announced on a stack item (the §608.2c legality-validator finding);
	// partially-illegal lists are trimmed to the legal subset exactly as
	// the resolution gate would.
	if len(targets) > 0 {
		gateProbe := &StackItem{
			Kind:       "activated",
			Controller: seatIdx,
			Source:     perm,
			Card:       perm.Card,
			Effect:     eff,
			Targets:    targets,
			AbilityIdx: abilityIdx,
		}
		allIllegal, legalTargets := CheckTargetLegality(gs, gateProbe)
		if allIllegal {
			gs.LogEvent(Event{
				Kind:   "activation_fizzle",
				Seat:   seatIdx,
				Source: perm.Card.DisplayName(),
				Details: map[string]interface{}{
					"ability_idx": abilityIdx,
					"reason":      "all_targets_illegal_after_costs",
					"rule":        "608.2b",
				},
			})
			legalityObs.SetNoStackReason("fizzled_608.2b")
			gs.Legality.FinishActivation(gs, legalityObs, nil)
			return nil
		}
		targets = legalTargets
	}

	// 4. Non-mana ability: push onto stack (CR §602.1d).
	gs.LogEvent(Event{
		Kind:   "activate_ability",
		Seat:   seatIdx,
		Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{
			"ability_idx": abilityIdx,
			"rule":        "602.1d",
		},
	})

	item := &StackItem{
		Kind:       "activated",
		Controller: seatIdx,
		Source:     perm,
		Card:       perm.Card,
		Effect:     eff,
		Targets:    targets,
		AbilityIdx: abilityIdx,
		ChosenX:    activationX,
	}
	if paidSacrifice != nil {
		item.CostMeta = map[string]interface{}{
			"sacrificed_perm":  paidSacrifice,
			"sacrificed_power": sacrificedPower,
		}
	}
	if milledTarget.rule.CardType != "" {
		if item.CostMeta == nil {
			item.CostMeta = make(map[string]interface{})
		}
		item.CostMeta["milled_graveyard_target"] = milledTarget
	}
	// Mint an AB AbilityInstance for this stack item. Activated abilities
	// have no triggering event so EnablerInstanceID stays empty per the
	// §4.3 schema. TriggerMetadata stays nil; AbilityID encodes the
	// activated-ability index.
	item.Ability = NewAbilityInstance(gs, perm, seatIdx,
		fmt.Sprintf("act:%d", abilityIdx), "", nil)
	if counterTargetsAnnounced {
		markCreatureCounterTargets(item)
	}
	pushStackItem(gs, item, false)
	if counterTargetsAnnounced {
		for _, target := range item.Targets {
			fireAnnouncedTargetedTrigger(gs, seatIdx, target)
		}
	}

	// Ride-along legality validator: the activation is announced and on
	// the stack with its costs paid. nil-receiver no-op when off.
	gs.Legality.FinishActivation(gs, legalityObs, item)

	// The announcement is complete: "becomes the target" triggers go on
	// the stack now, after the validator has seen the announced targets.
	// An Illusion's "sacrifice it" resolves above the ability, which then
	// fizzles; fired inside the push, it ran before the validator and was
	// reported as an illegal announced target (608.2c).
	queueAnnouncedCrime(gs, item)
	fireTargetedASTTriggers(gs, item)

	// CR §702.21 — Ward triggers on abilities too, not just spells.
	CheckWardOnTargeting(gs, item)

	// Priority round — opponents may respond (CR §117.1).
	PriorityRound(gs)

	// CR §117.4 + §608.2 + §727: resolve stack with loop shortcut detection.
	DrainStack(gs)

	return nil
}

// ---------------------------------------------------------------------------
// ResolveActivatedAbility — handler for Kind=="activated" in ResolveStackTop.
// ---------------------------------------------------------------------------

// resolveActivatedAbility handles resolution of an activated-ability stack
// item. Called from ResolveStackTop when item.Kind == "activated".
func resolveActivatedAbility(gs *GameState, item *StackItem) {
	if gs == nil || item == nil {
		return
	}
	// #1291 — the X chosen when an {X} ability was activated is what its
	// effect reads (gs.Flags["x"], scaling.go), exactly as for an X spell
	// (CR 107.3). Save/restore: resolution frames nest.
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	prevX, hadX := gs.Flags["x"]
	gs.Flags["x"] = item.ChosenX
	defer func() {
		if hadX {
			gs.Flags["x"] = prevX
		} else {
			delete(gs.Flags, "x")
		}
	}()
	name := ""
	if item.Source != nil && item.Source.Card != nil {
		name = item.Source.Card.DisplayName()
	} else if item.Card != nil {
		name = item.Card.DisplayName()
	}

	// Try per_card snowflake hook first — if a handler is registered for
	// this card, it's authoritative.
	resolveCtx := map[string]interface{}{
		"controller": item.Controller,
		"targets":    item.Targets,
		"from_stack": true,
	}
	if item.CostMeta != nil {
		if v, ok := item.CostMeta["sacrificed_perm"]; ok && v != nil {
			resolveCtx["sacrificed_perm"] = v
			resolveCtx["sacrificed_power"] = item.CostMeta["sacrificed_power"]
		}
	}
	if item.ChosenX > 0 {
		// #1291 — X was chosen and paid at activation.
		resolveCtx["x"] = item.ChosenX
		resolveCtx["x_paid"] = item.ChosenX
	}
	InvokeActivatedHook(gs, item.Source, item.AbilityIdx, resolveCtx)

	if target, ok := item.CostMeta["milled_graveyard_target"].(milledActivationTarget); ok {
		if len(item.Targets) == 1 && targetInLegalSet(item.Targets[0], milledGraveyardTargets(gs, target.rule.CardType)) &&
			target.timestamp == item.Targets[0].Card.milledGraveyardStamp {
			returnGraveyardCardsUnderControl(gs, item.Controller, []*Card{item.Targets[0].Card},
				target.rule.Destination, target.rule.Cause)
		}
	} else if item.Effect != nil && !PerCardOwnsActivatedEffect(name, item.AbilityIdx) {
		src := item.Source
		if src == nil && item.Card != nil {
			// Mirror the spell-resolution synthetic-Permanent in
			// ResolveStackTop: handlers that key off src.Owner (e.g.
			// shuffle_into_owner_library) need a non-zero Owner so the
			// effect routes to the card's actual owner, not seat 0.
			src = &Permanent{
				Card:       item.Card,
				Controller: item.Controller,
				Owner:      item.Card.Owner,
				Flags:      map[string]int{},
			}
		}
		// One pronoun frame spans the first sentence and its
		// continuations ("+1: tap target permanent. It doesn't untap
		// ..." -- Tamiyo, the Moon Sage).
		frame := pushPronounFrame(gs)
		// "... at the beginning of the next end step" as a separate marker
		// right after the ability (deferred_trigger_marker.go).
		deferred := src != nil && src.Card != nil && deferToDelayedMarker(gs, item, src, src.Card.AST, item.AbilityIdx, item.Effect)
		if !deferred {
			var printed *gameast.CardAST
			if src != nil && src.Card != nil {
				printed = src.Card.AST
			}
			ResolveEffect(gs, src, item.Effect)
			// Later sentences of the same ability, split off by the parser
			// as typed_spell_effect Statics (continuation_statics.go), read
			// from the AST the ability was printed in.
			// (A hand-activated ability — channel — has a synthetic source.)
			if src != nil {
				resolveContinuationsFrom(gs, src, printed, item.AbilityIdx)
			}
		}
		popPronounFrame(gs, frame)
	}

	// Exhaust — mark the ability as permanently used if it's an exhaust
	// ability. This must happen AFTER resolution so the effect fires, but
	// the flag prevents all future activations.
	if item.Source != nil && (IsExhaustAbility(item.Source, item.AbilityIdx) || IsPowerUpAbility(item.Source, item.AbilityIdx)) {
		MarkExhausted(item.Source, item.AbilityIdx)
	}

	gs.LogEvent(Event{
		Kind:   "activated_ability_resolved",
		Seat:   item.Controller,
		Source: name,
		Details: map[string]interface{}{
			"ability_idx": item.AbilityIdx,
			"rule":        "602.2",
		},
	})
}

// FindSacrificeTarget finds a permanent to sacrifice matching the filter.
// Returns nil if no valid target exists. Used by both buildActivationOptions
// (legality check) and ActivateAbility (cost payment).
//
// When the seat's Hat implements SacrificeChooser AND the filter has more
// than one matching candidate, the Hat picks; otherwise the first match
// (deterministic) is returned. "Self" sacrifices always resolve to the
// source permanent — there is no choice to make.
func FindSacrificeTarget(gs *GameState, seatIdx int, source *Permanent, filter *gameast.Filter) *Permanent {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || filter == nil {
		return nil
	}
	seat := gs.Seats[seatIdx]
	if seat == nil {
		return nil
	}
	base := strings.ToLower(filter.Base)
	isSelf := base == "self" || base == "this" || base == "~"
	if isSelf {
		for _, p := range seat.Battlefield {
			if p == source {
				return p
			}
		}
		return nil
	}
	var candidates []*Permanent
	for _, p := range seat.Battlefield {
		if p == nil {
			continue
		}
		if matchesSacrificeFilter(p, filter) {
			candidates = append(candidates, p)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	if len(candidates) == 1 {
		return candidates[0]
	}
	if seat.Hat != nil {
		if chooser, ok := seat.Hat.(SacrificeChooser); ok {
			if pick := chooser.ChooseSacrifice(gs, seatIdx, source, "activation_cost", candidates); pick != nil {
				return pick
			}
		}
	}
	return candidates[0]
}

func matchesSacrificeFilter(p *Permanent, filter *gameast.Filter) bool {
	if p == nil || p.Card == nil || filter == nil {
		return false
	}
	base := strings.ToLower(filter.Base)
	switch {
	case base == "creature", base == "a creature":
		return p.IsCreature()
	case base == "artifact", base == "an artifact":
		return p.IsArtifact()
	case base == "land", base == "a land":
		return p.IsLand()
	case base == "enchantment", base == "an enchantment":
		return p.IsEnchantment()
	case base == "permanent", base == "a permanent":
		return true
	default:
		return true
	}
}

// manaCostXCount is the number of {X} symbols in a cost ({X}{X} → 2).
func manaCostXCount(mc *gameast.ManaCost) int {
	if mc == nil {
		return 0
	}
	n := 0
	for _, sym := range mc.Symbols {
		if sym.IsX {
			n++
		}
	}
	return n
}

// ActivationXCount is manaCostXCount for an activated ability's cost.
func ActivationXCount(act *gameast.Activated) int {
	if act == nil {
		return 0
	}
	return manaCostXCount(act.Cost.Mana)
}

// activationManaString is an activation cost's mana symbols as a cost
// string ("{1}{g}").
func activationManaString(m *gameast.ManaCost) string {
	if m == nil {
		return ""
	}
	var b strings.Builder
	for _, sym := range m.Symbols {
		b.WriteString(sym.Raw)
	}
	return b.String()
}

// activationHasColoredPips: the cost string has a pip that only some
// colours of mana can pay (a coloured, colourless-{C} or hybrid symbol).
func activationHasColoredPips(costStr string) bool {
	if costStr == "" {
		return false
	}
	req := ParseCostRequirements(costStr)
	for slot := 0; slot < 6; slot++ {
		if req.Pure[slot]-req.Soft[slot] > 0 {
			return true
		}
	}
	return len(req.Hybrid) > 0
}
