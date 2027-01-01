package gameengine

import (
	"github.com/hexdek/hexdek/internal/gameast"
)

// abilityWordWithDedicatedDispatch lists the ability words that already have a
// dedicated engine dispatcher (so the generic unwrap below must NOT also fire
// them — that would double-fire). landfall + constellation were wired earlier
// this r63 run; eerie/magecraft/heroic have their own ETB/cast hooks.
var abilityWordWithDedicatedDispatch = map[string]bool{
	"landfall":      true,
	"constellation": true,
	"eerie":         true,
	"magecraft":     true,
	"heroic":        true,
	// battalion owns FireBattalionTriggers (combat.go), which enforces the
	// "this and at least two other creatures attack" cardinality the AST
	// doesn't encode — keep it out of the generic unwrap so the shared
	// iterAttackTriggers path can't fire it without that >=3 gate (its
	// self_and variant aliases to "attack").
	"battalion": true,
}

// unwrapAbilityWordTriggered returns the inner *Triggered of a
// Static{Modification.ModKind=="ability_word", Args=[word, "triggered",
// *Triggered]} wrapper, or nil when the ability is not such a wrapper or the
// word owns a dedicated dispatcher. The parser emits this shape for every
// ability-word trigger (Raid, Revolt, Morbid, Imprint, Undergrowth, Addendum,
// Delirium, Metalcraft, Threshold, Domain, Battalion, Inspired, …); the inner
// Triggered is invisible to the top-level *Triggered scans, so the abilities
// were inert. Callers gate by the inner Trigger.Event to dispatch it on the
// correct path (the self-ETB loop keeps only "etb").
func unwrapAbilityWordTriggered(ab gameast.Ability) *gameast.Triggered {
	st, ok := ab.(*gameast.Static)
	if !ok || st.Modification == nil || st.Modification.ModKind != "ability_word" {
		return nil
	}
	args := st.Modification.Args
	if len(args) < 3 {
		return nil
	}
	word, _ := args[0].(string)
	if abilityWordWithDedicatedDispatch[word] {
		return nil
	}
	if t, ok := args[2].(*gameast.Triggered); ok {
		return t
	}
	return nil
}

// FirePermanentETBTriggers fires the complete ETB trigger cascade for a
// permanent that has already been added to the battlefield. Handles:
//
//  1. Self-AST ETB triggers (the entering permanent's own ETB abilities)
//  2. Per-card self-ETB hook (snowflake handlers)
//  3. Ascend check (city's blessing at 10+ permanents)
//  4. Per-card hook events (permanent_etb, nonland_permanent_etb)
//  5. AST observer ETB triggers (other permanents watching for ETBs)
//
// The permanent must already be on the battlefield and replacement effects
// registered before calling this function.
//
// CR §603.3b batching — the entire cascade above represents simultaneous
// triggers from a single ETB event: the entering permanent's self-AST
// triggers fire AT THE SAME TIME as every observer's ETB trigger watching
// for "a creature enters" etc. They must be collected, ordered APNAP +
// controller-choice, then pushed together. Without the batch wrapper each
// PushTriggeredAbility inside the cascade pushed and resolved inline in
// AST-iteration order — bypassing OrderTriggersAPNAP entirely and
// silently violating the §603.3b ordering rule for every token-mint /
// mass-mint / per_card-flicker code path (resolve.go has 5 callers,
// resolve_helpers.go has 7, keywords_batch4.go has 1, plus the 4
// per_card flicker handlers: Brago / Deadeye Navigator / Displacer
// Kitten / Emiel). The stack-cast path in stack.go:resolvePermanentSpellETB
// happened to wrap its OWN cascade in a batch — but it doesn't call
// FirePermanentETBTriggers, it inlines the equivalent logic. So the
// engine's two ETB cascade paths had divergent §603.3b conformance.
//
// Opening the batch HERE means re-entrant calls from inside the cascade
// (per_card snowflake handlers firing token_created → FireCardTrigger
// → MaybePushTriggeredAbility) collapse into the same frame, and
// EndTriggerBatch on the outermost call does the single APNAP-ordered
// push + drain. BeginTriggerBatch is explicitly re-entrant per its
// docstring; the existing stack.go:resolvePermanentSpellETB wrapper
// will become a nested no-op frame for the rare paths that route
// through both.
func FirePermanentETBTriggers(gs *GameState, perm *Permanent) {
	if perm != nil {
		perm.EnteredThisTurn = true // CR §702.193 Power-up / entered-this-turn effects
	}
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	// r63 §108.3 normalization: Card.Owner is the ownership authority;
	// Permanent.Owner is a denormalized mirror that ~54 raw construction
	// sites historically left at the zero default (every seat-1+ land or
	// token entering via an effect path read as owner-0). Align it once
	// at the single chokepoint every permanent passes — any LATER
	// divergence is a real mutation and trips the OwnerImmutability
	// invariant. It runs BEFORE the ended-game early return below: a
	// permanent that enters after the game ended (a token made by a
	// trigger still resolving after the last opponent lost) is still on
	// the battlefield the end-of-game invariant pass inspects (prod
	// OwnerImmutability hits, 2026-12-27: Citizen/Goblin/Thopter tokens,
	// Regal Behemoth, Zacama, all Owner=0 on seats 1-3).
	if perm.Owner != perm.Card.Owner {
		perm.Owner = perm.Card.Owner
	}
	// A game that has ended (a loop guard or the wall-clock deadline
	// fired mid-resolution) dispatches no more ETB triggers: the ETB
	// fan-out of a runaway loop kept running for an hour after the game
	// was over (prod hang 2026-12-27).
	if (gs.Flags != nil && gs.Flags["ended"] == 1) || CheckGameDeadline(gs, "etb_dispatch") {
		return
	}
	// Defensive auto-stamp: per_card token mints that haven't migrated to
	// MintTokenInstanceID yet still arrive at the ETB dispatcher without
	// an InstanceID. Catch them here so observer triggers + invariants
	// see a stamped Card regardless of which mint site brought it. The
	// helper no-ops for non-tokens and for cards already stamped.
	EnsureTokenInstanceID(gs, perm)
	// #1305 — a transforming double-faced card enters front face up with
	// both face ASTs seeded, so TransformPermanent can turn it over.
	InitTransformFaces(perm)
	ApplyModalBattlefieldFace(perm.Card) // #1305 / CR 712.8f
	countLandEntered(gs, perm)
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))

	// A Theros god below its devotion threshold enters as a non-creature;
	// settle that before anything watches the entry.
	refreshDevotionGateFor(gs, perm)

	// CR §708.2: face-down permanents have no abilities — skip self-triggers.
	faceDown := perm.Flags != nil && perm.Flags["face_down"] != 0

	// CR §122.1g / §614.1d — generic Static `etb_with_counters` self-
	// replacement. Apply BEFORE the ETB trigger cascade so observers
	// (Hardened Scales, Doubling Season, Mentor of the Meek, etc.) see
	// the entering permanent in its final counter state. Covers blink /
	// reanimate / token-mint paths that enter via FirePermanentETBTriggers
	// rather than the stack-cast path in resolvePermanentSpellETB.
	if !faceDown {
		attachPlayerAuraEnteringWithoutCast(gs, perm)
		// "As this enters, choose a creature type" — made before the
		// statics register and before any ETB trigger reads it (#1123).
		ApplyAsEntersChooseCreatureType(gs, perm)
		ApplyAsEntersChooseCardName(gs, perm)
		ApplyStaticETBCounters(gs, perm)
		// "Each other Elf you control enters with an additional +1/+1
		// counter on it" from permanents already on the battlefield.
		ApplyOthersEntersWithAdditionalCounters(gs, perm)
		// CR §614.1d — generic "enters tapped unless <condition>" static
		// (checklands / fastlands / slowlands / life- and opponent-count
		// lands). Inert before this; the land entered untapped for free.
		ApplyEntersTappedUnless(gs, perm)
		// "You may reveal an Island or Swamp card from your hand. If you
		// don't, this land enters tapped." (reveal_or_enters_tapped.go)
		ApplyRevealOrEntersTapped(gs, perm)
		// CR §614.1d — generic unconditional "enters tapped" static
		// (Guildgates, Temples, bouncelands, tapped mana rocks). Also inert
		// before this.
		ApplySelfEntersTapped(gs, perm)
		// "Lands you control enter untapped" overrides both (Horizon Explorer).
		ApplyLandsEnterUntapped(gs, perm)
		// CR §614.1c — generic Vanishing/Fading keyword ETB counters
		// ("enters with N time/fade counters on it"). Thor parses these as
		// bare keywords and no path read them, so they entered with zero
		// counters. Gated to never double the structured / per-card paths.
		ApplyVanishingFadingETBCounters(gs, perm)
		// CR §702.58 — Graft. Self enters with N +1/+1 counters (doubler-
		// routed) AND every OTHER graft creature may move a counter onto this
		// entering creature. Both halves were inert (ApplyGraft* had no caller).
		ApplyGraft(gs, perm)
		// CR 702.43a — Modular N: enters with N +1/+1 counters.
		ApplyModularKeywordETB(gs, perm)
		// CR 702.82 — Devour N: the controller may sacrifice any number
		// of creatures as it enters (amount_choice.go).
		ApplyDevourKeywordETB(gs, perm)
		// CR §702.38 — Amplify. Enter with amplifyN +1/+1 counters for each
		// hand card sharing a creature type (doubler-routed). ApplyAmplify had
		// no caller — amplify was inert.
		ApplyAmplifyETB(gs, perm)
		// CR 702.75 — Hideaway (#1276): ApplyHideaway had no caller.
		ApplyHideawayETB(gs, perm)
	}

	// CR §613 — register the entering permanent's continuous effects: named
	// layer handlers (Doran, Blood Moon, Humility, Opalescence, …) AND the
	// generic AST anthem / keyword-grant statics via registerASTStaticEffects.
	// The stack-cast path (resolvePermanentSpellETB) does this inline; EVERY
	// non-cast entry — reanimate, token-mint, blink, manifest/disguise flip —
	// routes through here, and pre-r61 none of them registered continuous
	// effects, so reanimated/tokened/blinked permanents silently lost all
	// static abilities (a reanimated Doran assigned damage by power, a
	// tokened anthem buffed nobody). Face-down permanents have no abilities
	// (CR §708.2), so skip until they turn face up. RegisterContinuousEffect
	// dedupes by HandlerID, so this is idempotent if a caller already wired
	// effects, and the cast path doesn't route here so it can't double-fire.
	if !faceDown {
		RegisterContinuousEffectsForPermanent(gs, perm)
		// Abilities other permanents grant it (or it grants), before its
		// own enter triggers are looked at: a Sliver entering under
		// Harmonic Sliver has its "When this permanent enters" ability.
		refreshGrantedTriggers(gs)
	}

	// CR §702.92 — Living weapon. When this Equipment enters, create a 0/0
	// black Phyrexian Germ token and attach this Equipment to it. ApplyLivingWeapon
	// had no caller — it was inert. Run AFTER the equipment's continuous effects
	// register so the equip buff is live the moment the Germ is attached (a
	// +N/+N equipment lifts the Germ off the 0/0 SBA). Non-cast entry path
	// (reanimate / blink / token-mint); the cast path covers itself.
	if !faceDown && HasLivingWeapon(perm.Card) {
		ApplyLivingWeapon(gs, perm)
	}

	if !faceDown && !pushSelfETBTriggers(gs, perm) {
		return
	}

	if !faceDown {
		// A per_card OnETB handler that implements the card's own "when
		// ~ enters" trigger goes through the ETB-doubler chain like the
		// AST self-ETB push above (Yarok, Panharmonicon; tape r12 g1103:
		// Sin, Spira's Punishment's "whenever Sin enters" resolved once
		// with Yarok out). Handlers for "as ~ enters" replacements and
		// statics run once.
		n := 1
		if perCardETBIsTrigger(perm.Card) {
			if c, cancelled := FireETBTriggerEventFor(gs, perm, perm); cancelled {
				n = 0
			} else if c > 0 {
				n = c
			}
		}
		for i := 0; i < n; i++ {
			InvokeETBHook(gs, perm)
		}
	}

	if !faceDown && perm.IsSaga() {
		initSagaLoreCounters(gs, perm)
	}

	// CR §702.145d: the first time a daybound/nightbound permanent enters
	// the battlefield while the game has no day/night designation, the
	// game becomes day. Cheap fast-path: the hook returns immediately
	// when state is already set or the entering permanent isn't a
	// werewolf-class card.
	OnDayboundOrNightboundETB(gs, perm)

	// CR §702.110a — Exploit keyword ETB ("you may sacrifice a creature").
	// Inert before this: the keyword parsed to a bare gameast.Keyword no
	// path read, so neither the sacrifice nor the "exploits a creature"
	// payoff trigger ever happened. Fast-path returns immediately when the
	// entering permanent isn't an exploit creature. Face-down permanents
	// have no abilities (CR §708.2), so skip until they turn face up.
	if !faceDown {
		PerformExploitETB(gs, perm)
	}

	// CR §205.3m Outlaw type-group ETB fan-out. Fires
	// FireCardTrigger("outlaw_etb", ctx) to every battlefield permanent
	// whose oracle text watches for outlaw ETBs, when `perm` itself
	// qualifies as an Outlaw. Cheap fast-path: returns immediately if
	// the entering permanent isn't an outlaw.
	FireOutlawETBTriggers(gs, perm)

	CheckAscend(gs, perm.Controller)
	CheckStoried(gs, perm.Controller)

	if !perm.IsLand() {
		FireCardTrigger(gs, "nonland_permanent_etb", map[string]interface{}{
			"perm":            perm,
			"controller_seat": perm.Controller,
			"card":            perm.Card,
		})
	}
	FireCardTrigger(gs, "permanent_etb", map[string]interface{}{
		"perm":            perm,
		"controller_seat": perm.Controller,
		"card":            perm.Card,
		// #1318: the zone the permanent was cast from ("hand", "graveyard",
		// "exile", "command_zone"), or "" when it was put onto the
		// battlefield without being cast. "If you didn't cast it from your
		// hand" (Chainer, Nightmare Adept) reads this.
		"cast_from_zone": enteringCastZone(gs, perm),
	})

	// Eerie (an ability word, CR 207.2c) fires on enchantment ETBs for the entering
	// permanent's controller. Cheap early return inside the hook when
	// the entering permanent isn't an enchantment.
	OnEnchantmentETB(gs, perm)

	// Constellation (an ability word, CR 207.2c) fires on enchantment ETBs the same
	// way Eerie does. The hook returns early for non-enchantments.
	OnConstellationETB(gs, perm)

	fireObserverETBTriggers(gs, perm)

	// Ride-along legality validator (phase 3): the ETB cascade has
	// settled — self-replacement counters are final. nil-receiver no-op.
	gs.Legality.ObserveETB(gs, perm)
}

var romanToInt = map[string]int{
	"I": 1, "II": 2, "III": 3, "IV": 4, "V": 5,
	"VI": 6, "VII": 7, "VIII": 8, "IX": 9, "X": 10,
}

// initSagaLoreCounters scans the saga's AST for chapter abilities and sets
// saga_final_chapter to the highest chapter number found. Then places the
// first lore counter.
//
// CR §714.3a (Aug 7 2026 edition) reframes this: a Saga without read ahead
// has the intrinsic ability "This Saga enters with a lore counter on it,"
// which creates a REPLACEMENT effect (§614.1c) — no longer a controller
// turn-based action. So the initial lore counter is routed through the
// canonical PutCountersTriggered chokepoint (fires counter_placed + applies
// the §616 would_put_counter doubler chain), not a raw AddCounter.
//
// NOTE (rules fork, for review): routing through the doubler chain means an
// active kind-agnostic counter doubler (Doubling Season) now doubles the
// STARTING lore counter, so a Saga would enter at chapter 2 under it. That is
// the literal consequence of the new replacement-effect framing; if the
// intended ruling carves lore out of doubling, skip the doubler for
// kind=="lore" here.
func initSagaLoreCounters(gs *GameState, perm *Permanent) {
	if perm.Card.AST == nil {
		return
	}
	maxChapter := sagaChapterNumberFromAST(perm.Card.AST)
	if maxChapter == 0 {
		maxChapter = 3
	}
	if perm.Counters == nil {
		perm.Counters = map[string]int{}
	}
	perm.Counters["saga_final_chapter"] = maxChapter

	// CR §714.3a / §614.1c (Aug 7 2026) — the first lore counter is an
	// intrinsic "enters with a lore counter" replacement effect. Apply the
	// §616 would_put_counter doubler chain to it (Doubling Season doubles the
	// starting counter — judges/wizards confirmed a Saga then enters at
	// chapter 2), then place via AddLoreCounters, which fires EACH
	// newly-reached chapter in ascending stack order (lore_counter_added +
	// the generic chapter dispatch per chapter). So a doubled entry fires
	// chapters I AND II in order, not just the last.
	modified, cancelled := FirePutCounterEvent(gs, perm, "lore", 1, perm)
	gs.LogEvent(Event{
		Kind:   "saga_etb",
		Seat:   perm.Controller,
		Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{
			"final_chapter": maxChapter,
			"lore":          modified,
		},
	})
	if cancelled || modified <= 0 {
		return
	}
	AddLoreCounters(gs, perm, modified)
}

// enteringCastZone reports the zone the entering permanent was cast from
// when it is the permanent spell currently resolving, or "" when it entered
// some other way (put onto the battlefield, token, copy).
func enteringCastZone(gs *GameState, perm *Permanent) string {
	if gs == nil || perm == nil || perm.Card == nil || len(gs.resolvingItems) == 0 {
		return ""
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil || it.Card != perm.Card || it.Source != nil || it.IsCopy ||
		it.Kind == "triggered" || it.Kind == "activated" {
		return ""
	}
	if it.CastZone != "" {
		return it.CastZone
	}
	if gs.CommanderFormat && IsCommanderCard(gs, perm.Owner, perm.Card) {
		return ZoneCommandZone
	}
	return ZoneHand
}

// pushSelfETBTriggers pushes the entering permanent's own "when this
// enters" AST triggers (through the ETB-doubler chain). Returns false when
// the game ended mid-push. Shared by the ETB cascade and the
// enters-as-a-copy path (PushCopiedSelfETBTriggers).
func pushSelfETBTriggers(gs *GameState, perm *Permanent) bool {
	if gs == nil || perm == nil || perm.Card == nil {
		return true
	}
	// CR 603.6a, 603.10: an enters trigger is checked on the permanent as it is
	// on the battlefield, continuous effects applied. Under "creatures lose
	// all abilities" (Dress Down, Humility) it has no enters ability.
	if gs.HasLostAllAbilities(perm) {
		return true
	}
	if perm.Card.AST != nil {
		for _, ab := range perm.Card.AST.Abilities {
			trig, ok := ab.(*gameast.Triggered)
			if !ok {
				// r63 dead-dispatch sweep: ability-word self-ETB triggers
				// (Raid, Revolt, Morbid, Imprint, Undergrowth, Addendum, …)
				// parse to a Static{ability_word → Triggered} wrapper, which
				// the top-level *Triggered scan skips — so the bearer's own
				// "When this enters, [ability word condition], …" did nothing.
				// Unwrap them here; the "etb" gate below keeps non-ETB
				// ability-word triggers (attack/untap/phase) out of the
				// self-ETB path, and AbilityWordWithDedicatedDispatch excludes
				// landfall/constellation/eerie/magecraft/heroic (own handlers,
				// no double-fire). The ability-word condition rides inside the
				// effect (a Conditional node) or the InterveningIf and is
				// evaluated at resolution.
				trig = unwrapAbilityWordTriggered(ab)
			}
			if trig == nil || trig.Effect == nil {
				continue
			}
			// Only the bearer's own entry triggers fire here: "when this
			// creature enters", or an observer wording the bearer itself
			// satisfies ("whenever a creature you control enters" on a
			// creature). "Whenever ANOTHER creature enters", "whenever an
			// artifact enters" on a non-artifact, and the dies-wordings
			// that alias to etb stay silent (etb_subject_scope.go).
			if !selfETBTriggerFires(perm, trig) {
				continue
			}
			// "As this enters, choose a creature type / card name" is a
			// replacement effect (CR 614.1c), made above as the permanent
			// entered. It is not a trigger: pushing it put an empty
			// ability on the stack (tape r8: Chronicle of Victory,
			// Etchings of the Chosen).
			if isAsEntersChoiceMadeOnEntry(trig) {
				continue
			}
			// Judge r63 double-fire gate: per_card owns this card's
			// self-ETB (OnETB handler, or an OnTrigger registration on
			// the etb-family events) — skip the generic AST push or the
			// printed ability resolves twice (PROGRESSION findings:
			// Gyruda, Thraben Inspector, Omnath, 19 more).
			if name := perm.Card.DisplayName(); (HasETBHook != nil && HasETBHook(name)) ||
				PerCardOwnsTrigger(name, "permanent_etb", "etb", "nonland_permanent_etb", "creature_etb") {
				continue
			}
			// CR §614 — consult the would_fire_etb_trigger replacement
			// chain so Panharmonicon / Yarok / Cloud / Clara / Katara can
			// add additional firings. The handler returns the modified
			// count (1 by default, 2+ with doublers) and a cancel flag.
			// Pre-r60 this site pushed once unconditionally, leaving the
			// entire ETB-doubler family silently inert in real games even
			// though the replacement framework's unit tests pass.
			n, cancelled := FireETBTriggerEventFor(gs, perm, perm)
			if cancelled {
				continue
			}
			for i := 0; i < n; i++ {
				withoutSourceTriggerDoubling(gs, func() { PushTriggeredAbilityNode(gs, perm, trig) })
				if gs.CheckEnd() {
					return false
				}
			}
		}
	}
	return true
}

// PushCopiedSelfETBTriggers fires the "when this enters" triggers of the
// card a permanent entered as a copy of (CR 707.5: a permanent that enters
// as a copy enters with the copied card's abilities, so its enters
// triggers trigger). The clone handlers make the copy after the clone
// body's own ETB cascade, so only the copied card's self-ETB triggers run
// here — observers already saw the permanent enter.
func PushCopiedSelfETBTriggers(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil || perm.Card == nil || (perm.Flags != nil && perm.Flags["face_down"] != 0) {
		return
	}
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	pushSelfETBTriggers(gs, perm)
}

// sagaChapterNumberFromAST is a Saga's final chapter number: the greatest
// chapter among its chapter abilities (CR 714.2d), 0 when none is found.
func sagaChapterNumberFromAST(ast *gameast.CardAST) int {
	if ast == nil {
		return 0
	}
	maxChapter := 0
	for _, ab := range ast.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil {
			continue
		}
		if st.Modification.ModKind != "saga_chapter" && st.Modification.ModKind != "parsed_tail" {
			continue
		}
		if st.Modification.ModKind == "saga_chapter" && len(st.Modification.Args) >= 1 {
			switch v := st.Modification.Args[0].(type) {
			case string:
				if n, ok := romanToInt[v]; ok && n > maxChapter {
					maxChapter = n
				}
			case []interface{}:
				for _, item := range v {
					if s, ok := item.(string); ok {
						if n, ok := romanToInt[s]; ok && n > maxChapter {
							maxChapter = n
						}
					}
				}
			}
		}
	}
	return maxChapter
}
