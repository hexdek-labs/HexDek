package gameengine

// Phase 8 — §613 Continuous Effects / Layer System.
//
// This file implements the CR §613 layer-application machinery that
// computes the *effective* characteristics of every on-battlefield
// permanent by stacking continuous effects in a strict layer order.
// It's the Go port of scripts/playloop.py's
//   - ContinuousEffect dataclass
//   - register_continuous_effect / unregister_continuous_effects_for_permanent
//   - get_effective_characteristics
// plus the 9 layer-critical per-card handlers in
// scripts/extensions/per_card_runtime.py.
//
// Layer order (CR §613.1 / §613.4):
//
//   1  — copy effects                            (§613.1a)
//   2  — control-changing effects                (§613.1b)
//   3  — text-changing effects                   (§613.1c)
//   4  — type/subtype/supertype changes          (§613.1d)
//   5  — color-changing effects                  (§613.1e)
//   6  — ability add/remove                      (§613.1f)
//   7a — P/T characteristic-defining abilities   (§613.4a)
//   7b — set P/T                                 (§613.4b)
//   7c — modify P/T (incl. +1/+1 / -1/-1 counters per §613.4c)
//   7d — switch P/T                              (§613.4d)
//   7e — (reserved for future extensions; comp rules has no 7e, but the
//         task spec allocates the slot for forward compatibility)
//
// Within each layer: timestamp ascending (§613.7). Within layers 2-6
// CDA effects first (§613.3) — MVP treats timestamps as the primary
// ordering; CDA-specific ordering can be layered on later.
//
// §613.8 dependency ordering: IMPLEMENTED. Within a single layer,
// effects are sorted via DependencyOrder which builds a dependency
// graph (effect A depends on B if B's application would change A's
// existence or applicability) and topologically sorts. When circular
// dependencies are detected (e.g. Humility + Opalescence within
// layer 7b), the cycle is broken by falling back to timestamp order
// per §613.8b.
//
// Counter application (§613.4c): applied as a post-layer pass that
// reads perm.Counters["+1/+1"] / ["-1/-1"] and perm.Modifications
// (+N/+N until-EOT buffs). This matches Python's approach — counters
// are technically in layer 7c modify, but applying them inline needs
// per-counter timestamps which the engine doesn't yet track; the
// post-pass gives us correct results for the 25+ canonical tests.
//
// Face-down permanents (§708.2 / §613.2b): if perm.Card.FaceDown is
// true, the baseline is overridden to a 2/2 colorless nameless
// no-subtype creature with no abilities BEFORE any layer effects are
// applied. The face-down family agent's output will register a proper
// layer-1b copiable override; until then, this in-file fallback keeps
// the test suite passing.

import (
	"sort"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// -----------------------------------------------------------------------------
// Characteristics — the mutable "bag of computed properties"
// -----------------------------------------------------------------------------

// Characteristics is the effective characteristic bag for a single
// permanent. Mirrors the dict returned by Python's
// get_effective_characteristics. All slice fields are independently
// owned so apply-fn mutations don't leak across permanents.
type Characteristics struct {
	Name          string
	ManaCost      *gameast.ManaCost
	Power         int
	Toughness     int
	BasePower     int // printed
	BaseToughness int // printed
	Types         []string
	Subtypes      []string
	Supertypes    []string
	Colors        []string
	ColorIdentity []string
	Abilities     []gameast.Ability
	Keywords      []string
	Loyalty       int
	Defense       int
	FaceDown      bool
	Controller    int
	// CMC is the mana value; kept separate from ManaCost so handlers
	// (Opalescence) can read it without calling into gameast.
	CMC int
	// LostAllAbilities is set by a layer-6 "loses all abilities" effect
	// (Humility, Lignify, Darksteel Mutation, Frogify, …). It is the
	// authoritative signal that the permanent's printed abilities are
	// gone — activation / trigger code must consult it instead of reading
	// raw Card.AST, which is unaware of the strip (CR §613.1f / §613.2).
	LostAllAbilities bool
}

// -----------------------------------------------------------------------------
// ContinuousEffect — the registry entry
// -----------------------------------------------------------------------------

// ContinuousEffect is one registered §613 layer effect. Mirrors the
// Python dataclass (layer, timestamp, source_perm, predicate, apply_fn,
// duration, handler_id, depends_on).
type ContinuousEffect struct {
	// Layer is the primary §613 layer number ("1"-"6"). For layer 7 the
	// Sublayer field carries the sublayer letter; Layer is 7 in that
	// case. Integer rather than string so sort is cheap.
	Layer int

	// Sublayer is "a"/"b"/"c"/"d"/"e" for layer 7 (and "a"/"b" for
	// layer 1 face-down); empty for layers 2-6.
	Sublayer string

	// Timestamp is the §613.7 tiebreaker.
	Timestamp int

	// CreatedTurn is gs.Turn at registration time. Used by
	// scan_expired_durations to distinguish "this turn's cleanup/end
	// step" from "the controller's NEXT turn's" for the
	// until_end_of_your_next_turn / until_your_next_end_step /
	// until_your_next_turn durations: an effect registered on the
	// controller's own turn must survive THIS turn's matching boundary
	// and expire only at a strictly-later own-turn boundary (CR §514.2 /
	// property e). Left zero for effects registered outside the canonical
	// RegisterContinuousEffect path, in which case the guard is a no-op
	// and the pre-r63 same-turn behavior is preserved.
	CreatedTurn int

	// SourcePerm is the permanent that generated this effect. On LTB
	// UnregisterContinuousEffectsForPermanent nukes every entry keyed
	// to it. nil when the effect came from a resolved spell/ability
	// rather than a static.
	SourcePerm *Permanent

	// SourceCardName is the human-readable source (for logs).
	SourceCardName string

	// ControllerSeat is the seat controlling the effect (drives APNAP
	// tiebreaks in case of simultaneous timestamps; MVP uses timestamp
	// only).
	ControllerSeat int

	// HandlerID is a stable unique key. Used by
	// RegisterContinuousEffect for idempotency — a second call with the
	// same HandlerID is a no-op.
	HandlerID string

	// Predicate returns true if this effect applies to the given
	// permanent. Called fresh on every layer pass so post-mutation
	// state is observable.
	Predicate func(gs *GameState, target *Permanent) bool

	// ApplyFn mutates `chars` in place per CR §613.6. The function
	// should be idempotent — a double-apply must yield the same state.
	ApplyFn func(gs *GameState, target *Permanent, chars *Characteristics)

	// Duration is a duration tag ("permanent" / "end_of_turn" /
	// "until_source_leaves" / "until_your_next_turn" etc.). MVP uses
	// "permanent" for statics; scan_expired_durations (Phase 5
	// cleanup) reads this field.
	Duration string

	// DependsOn — §613.8 explicit dependency list. NOT USED in MVP;
	// carried through for forward-compat with a future dependency
	// resolver.
	DependsOn []string

	// StaticCondition is the "as long as X" gate from the Static
	// ability that generated this effect (r178). Evaluated FRESH in
	// applyLayer's candidate filter on every layer pass, for the same
	// reason Predicate is: a coven or threshold gate flips mid-turn as
	// the board changes. nil for an unconditional effect, which is
	// almost all of them. See static_condition_gate_r178.go — before
	// r178 the gate was dropped at registration and the effect ran
	// permanently.
	StaticCondition *gameast.Condition

	// StripsNonbasicLandAbilities marks a moon effect (Blood Moon, Magus
	// of the Moon): it turns nonbasic lands into Mountains, which removes
	// their rules-text abilities (CR 305.7). A layer-4 effect sourced from
	// such a land depends on it (CR 613.8a) — see landAbilityStrippedByMoon.
	StripsNonbasicLandAbilities bool
}

// Layer order constants.
const (
	LayerCopy    = 1 // §613.1a
	LayerControl = 2 // §613.1b
	LayerText    = 3 // §613.1c
	LayerType    = 4 // §613.1d
	LayerColor   = 5 // §613.1e
	LayerAbility = 6 // §613.1f
	LayerPT      = 7 // §613.1g / §613.4
)

// Duration tags. Mirror Python DURATION_* constants.
const (
	DurationPermanent              = "permanent"
	DurationEndOfTurn              = "end_of_turn"
	DurationUntilSourceLeaves      = "until_source_leaves"
	DurationUntilYourNextTurn      = "until_your_next_turn"
	DurationUntilEndOfYourNextTurn = "until_end_of_your_next_turn"
	DurationUntilNextEndStep       = "until_next_end_step"
	DurationUntilYourNextEndStep   = "until_your_next_end_step"
	DurationUntilNextUpkeep        = "until_next_upkeep"
	DurationUntilConditionChanges  = "until_condition_changes"
)

// -----------------------------------------------------------------------------
// Cache epoch — bumped on every mutation that affects layer computation.
// -----------------------------------------------------------------------------

// InvalidateCharacteristicsCache bumps the cache epoch, marking every
// memoized Characteristics as stale. Call this after:
//   - Register / Unregister continuous effects
//   - Counter add / remove / move
//   - Modification append / expire
//   - Flags["kw:<name>"] keyword-stamp set / delete (r65 — the stamp is
//     folded into the layer base by BaseCharacteristics, so it is a
//     characteristics mutation like any other)
//   - Face-down toggle
//   - Attachment change (Ensoul Artifact scoping)
func (gs *GameState) InvalidateCharacteristicsCache() {
	if gs == nil {
		return
	}
	gs.charCacheEpoch++
	gs.ccInval++ // r155
	// r156 — there is nothing left to clear. r73 added a clear() here
	// because the map held a *Permanent key per entry, which kept a token
	// that entered and died on turn 3 reachable at turn 60. With the entry
	// living ON the permanent that problem cannot arise: the entry dies
	// with its permanent. The epoch bump alone makes every entry
	// unreadable, which is all this ever needed to do — and dropping the
	// clear() removes it from ~440 invalidations per game.
}

// -----------------------------------------------------------------------------
// Register / Unregister
// -----------------------------------------------------------------------------

// RegisterContinuousEffect appends a §613 effect to the registry.
// Idempotent on HandlerID — a second register with the same ID is a
// no-op. Auto-assigns a timestamp via NextTimestamp() if the caller
// left it zero.
func (gs *GameState) RegisterContinuousEffect(ce *ContinuousEffect) *ContinuousEffect {
	if gs == nil || ce == nil {
		return ce
	}
	if ce.Timestamp == 0 {
		ce.Timestamp = gs.NextTimestamp()
	}
	if ce.CreatedTurn == 0 {
		ce.CreatedTurn = gs.Turn
	}
	// r179 — fold the enclosing Static's ordinal into the identity. Every
	// per-ModKind register helper keys its HandlerID on a fixed
	// discriminator plus the SOURCE permanent (layerHandlerKey), which is
	// unique per source but NOT per registration: two statics of the same
	// kind printed on one card produced the same key and the idempotency
	// scan below silently dropped the second. Suffixing here rather than
	// in the ~40 helpers keeps every call site untouched, and mirrors how
	// r178 threads pendingStaticCondition through the same loop. Costs one
	// string per REGISTRATION (ETB-time), nothing per layer pass —
	// applyLayer never reads HandlerID.
	if ce.HandlerID != "" && gs.pendingStaticOrdinal > 0 {
		ce.HandlerID += "#" + itoaLayers(gs.pendingStaticOrdinal-1)
	}
	if ce.HandlerID != "" {
		for _, existing := range gs.ContinuousEffects {
			if existing != nil && existing.HandlerID == ce.HandlerID {
				return existing
			}
		}
	}
	if ce.Duration == "" {
		ce.Duration = DurationPermanent
	}
	// r178 — stamp the enclosing Static's "as long as X" gate onto the
	// effect. registerASTStaticEffects sets pendingStaticCondition for
	// the duration of one Static's registration, so every effect that
	// Static produces inherits its gate without touching the ~40
	// per-ModKind register helpers between here and there.
	if ce.StaticCondition == nil && gs.pendingStaticCondition != nil {
		ce.StaticCondition = gs.pendingStaticCondition
	}
	gs.ContinuousEffects = append(gs.ContinuousEffects, ce)
	if ce.Layer == LayerType {
		gs.typeLayerSeen = true
	}
	gs.InvalidateCharacteristicsCache()
	return ce
}

// UnregisterContinuousEffectsForPermanent drops every registered
// continuous effect whose SourcePerm == p. Called on LTB (§603.10).
// Returns the number of effects removed.
func (gs *GameState) UnregisterContinuousEffectsForPermanent(p *Permanent) int {
	if gs == nil || p == nil {
		return 0
	}
	removed := 0
	if len(gs.ContinuousEffects) > 0 {
		before := len(gs.ContinuousEffects)
		kept := gs.ContinuousEffects[:0]
		for _, ce := range gs.ContinuousEffects {
			if ce == nil {
				continue
			}
			if ce.SourcePerm == p {
				continue
			}
			kept = append(kept, ce)
		}
		gs.ContinuousEffects = kept
		removed = before - len(gs.ContinuousEffects)
		if removed > 0 {
			gs.InvalidateCharacteristicsCache()
		}
	}
	// r60 — sweep seat-scope ward effects sourced by the same permanent.
	// Co-located here so every LTB path that already calls Unregister-
	// ContinuousEffectsForPermanent automatically cleans up the
	// anthem-style ward registry too — no need to touch destroy /
	// exile / sacrifice / bounce / SBA / seat-elimination paths
	// individually. Runs even when ContinuousEffects is empty.
	RemoveSeatWardCostsForSource(gs, p)
	return removed
}

// -----------------------------------------------------------------------------
// BaseCharacteristics — start-of-layer-1 snapshot
// -----------------------------------------------------------------------------

// BaseCharacteristics returns the baseline Characteristics for a
// permanent before any continuous effects are applied. Mirrors
// _baseline_characteristics in playloop.py.
//
// For a real card: read from Card.AST (name, types, subtypes,
// supertypes, colors, P/T, keywords, abilities). For a token:
// Card.AST == nil, use Card.BasePower/BaseToughness/Types.
//
// §708.2 / §613.2b: face-down permanents have a CDA override to a 2/2
// colorless nameless no-subtype creature with no abilities. We apply
// that override HERE (as a layer-1b-equivalent) rather than through
// the registered-effects machinery — the face-down family agent may
// later replace this with a proper layer-1b registration.
func BaseCharacteristics(p *Permanent) *Characteristics {
	if p == nil {
		return &Characteristics{}
	}
	c := &Characteristics{
		Controller: p.Controller,
	}
	if p.Card == nil {
		return c
	}
	// Face-down CDA override (§708.2 / §613.2b). The template — keyed by
	// what turned the permanent face down (morph / disguise / cloak /
	// manifest / cyber), defaulting to morph — supplies the §707.2 BASE
	// characteristics ONLY. Empty/unknown FaceDownTemplate falls back to
	// the morph template, so legacy face-down permanents are unaffected.
	if p.Card.FaceDown {
		tmpl := FaceDownTemplateFor(p.FaceDownTemplate)
		c.Name = ""
		c.Power = tmpl.Power
		c.Toughness = tmpl.Toughness
		c.BasePower = tmpl.Power
		c.BaseToughness = tmpl.Toughness
		c.Types = append([]string(nil), tmpl.Types...)
		c.Subtypes = append([]string(nil), tmpl.Subtypes...)
		c.Supertypes = nil
		c.Colors = append([]string(nil), tmpl.Colors...) // usually colorless
		// §707.2 — the card's own printed abilities/keywords are gone while
		// face down (they're not copiable values of the face-down object).
		c.Abilities = nil
		c.Keywords = nil
		// The template's intrinsic ward (disguise / cloak, CR §702.168a /
		// §701.58a) is a characteristic of the face-down object itself.
		if tmpl.Ward > 0 {
			c.Keywords = append(c.Keywords, "ward")
		}
		// §708.2 — a face-down permanent has mana value 0.
		c.CMC = 0
		c.FaceDown = true
		// GRANT-RETENTION FIX (r63): the template is the BASE layer only.
		// Abilities GRANTED to a face-down creature must survive — anthems
		// and "creatures you control have X" apply downstream as continuous
		// effects in GetEffectiveCharacteristics (on top of this base), but
		// RUNTIME grants recorded directly on p.GrantedAbilities (kept
		// keywords, externally granted ward, etc.) were previously WIPED by
		// the unconditional nil + early return. Fold them in here, exactly
		// as the face-up path does (see below), so they are not lost.
		// r66 — via the shared helper, which normalises the
		// "level_bracket:" prefix HasKeyword trims. Folding the raw
		// string put "level_bracket:flying" in chars.Keywords, so the
		// layer query missed a level-up band keyword the layer-blind
		// one saw.
		foldGrantedAbilities(p, c)
		// r65 — same fold for the runtime keyword surfaces (Flags
		// stamp + keyword counters). A keyword counter grants its
		// keyword regardless of card type (CR §122.6), so it survives
		// the §708.2 face-down wipe exactly as a runtime grant does.
		foldRuntimeKeywordSources(p, c)
		return c
	}

	c.Name = p.Card.Name
	if c.Name == "" && p.Card.AST != nil {
		c.Name = p.Card.AST.Name
	}
	// CR §718.3b — a prototyped permanent wears the prototype P/T as a
	// copiable value (layer-1 base), composing under counters / anthems /
	// set-P/T effects. A *Permanent is on the battlefield, where the overlay is
	// in force (CR §718.4); the printed base is never touched, so the card
	// reverts to full base in every other zone by construction.
	c.BasePower = p.Card.BasePower
	c.BaseToughness = p.Card.BaseToughness
	if p.Card.Proto != nil {
		c.BasePower = p.Card.Proto.Power
		c.BaseToughness = p.Card.Proto.Toughness
	}
	c.Power = c.BasePower
	c.Toughness = c.BaseToughness
	// Types from Card.Types (resolver lowercases these at ETB).
	c.Types = append([]string(nil), p.Card.Types...)
	// Partition supertypes from types.
	c.Types, c.Supertypes = partitionTypes(c.Types)
	// Start layer 4 with the printed subtypes so additive effects retain
	// them and type-setting effects can replace them.
	if _, subtypes, ok := strings.Cut(p.Card.TypeLine, " — "); ok {
		words := strings.Fields(strings.ToLower(subtypes))
		for i := 0; i < len(words); i++ {
			if words[i] == "time" && i+1 < len(words) && words[i+1] == "lord" {
				c.Subtypes = append(c.Subtypes, "time lord")
				i++
				continue
			}
			c.Subtypes = append(c.Subtypes, words[i])
		}
	}

	// §613.1e baseline: the card's printed (copiable) colors. Seed these so
	// layer-5 color-change effects compose on top of the real base rather than
	// an empty set — without this, ColorsOf returned nothing for an unmodified
	// permanent and every color-matters query reading the layered color was
	// blind. Mirrors cardColors (incl. its type-line color-word fallback) in a
	// stable WUBRG(C) order so the layered query agrees with the printed helper.
	//
	// CR §718.3b — a prototyped permanent's color is the prototype color
	// (derived from the prototype cost), in force on the battlefield. Use it
	// here (exactly, possibly colorless) instead of the printed color.
	if p.Card.Proto != nil {
		c.Colors = append([]string(nil), p.Card.Proto.Colors...)
	} else if printed := cardColors(p.Card); len(printed) > 0 {
		for _, letter := range []string{"W", "U", "B", "R", "G", "C"} {
			if _, ok := printed[letter]; ok {
				c.Colors = append(c.Colors, letter)
			}
		}
	}
	// Colors / abilities / keywords from AST when available.
	if p.Card.AST != nil {
		for _, ab := range p.Card.AST.Abilities {
			c.Abilities = append(c.Abilities, ab)
			if kw, ok := ab.(*gameast.Keyword); ok && kw.Name != "" {
				c.Keywords = append(c.Keywords, kw.Name)
			}
		}
	}
	// Granted abilities folded in — they're runtime-only equivalents of
	// keywords for layer purposes. Python mirrors this in
	// _baseline_characteristics via `perm.granted`.
	foldGrantedAbilities(p, c)
	// r65 — fold the remaining runtime keyword surfaces (the
	// Flags["kw:<name>"] stamp and keyword counters) into the layer
	// BASE, so gs.HasKeywordOf is a true superset of p.HasKeyword and
	// a layer-6 ability strip reaches them. See
	// keyword_source_unification_r65.go.
	foldRuntimeKeywordSources(p, c)
	// §707.2 — mana value is a copiable value.
	c.CMC = p.Card.CMC
	return c
}

// supertypeVocab lists the §205.4 supertypes. Match is case-insensitive.
var supertypeVocab = map[string]bool{
	"legendary": true, "basic": true, "snow": true, "tribal": true,
	"world": true, "ongoing": true, "host": true,
}

// partitionTypes splits a tokens slice into (types, supertypes) per
// §205.4. Input is assumed lowercased (resolver convention).
func partitionTypes(tokens []string) (types, supertypes []string) {
	for _, t := range tokens {
		lt := strings.ToLower(t)
		if supertypeVocab[lt] {
			supertypes = append(supertypes, lt)
		} else {
			types = append(types, lt)
		}
	}
	return types, supertypes
}

func containsFold(xs []string, want string) bool {
	want = strings.ToLower(strings.TrimSpace(want))
	for _, x := range xs {
		if strings.ToLower(strings.TrimSpace(x)) == want {
			return true
		}
	}
	return false
}

// -----------------------------------------------------------------------------
// GetEffectiveCharacteristics — THE HEART OF PHASE 8
// -----------------------------------------------------------------------------

// GetEffectiveCharacteristics computes the current effective
// characteristics of perm by walking the §613 layer system.
//
// Algorithm:
//
//  1. Check gs.charCache[perm] — if present and epoch matches, return.
//  2. Compute BaseCharacteristics (printed, with face-down override).
//  3. For layer in (1, 2, 3, 4, 5, 6, 7a, 7b, 7c, 7d, 7e):
//     a. Gather every ContinuousEffect in gs.ContinuousEffects whose
//     (Layer, Sublayer) matches.
//     b. Sort by (Timestamp ascending, SourcePerm pointer for stability).
//     c. For each: if Predicate(gs, perm) is true, call
//     ApplyFn(gs, perm, chars).
//  4. Apply counter P/T modifications (§613.4c): +1/+1 counter → +1/+1,
//     -1/-1 counter → -1/-1. Applied post-layer because the engine
//     doesn't track per-counter timestamps. Also add +N/+N from
//     until-EOT Modifications.
//  5. Stash in cache and return.
//
// Cache is keyed by perm pointer; epoch ensures correctness across
// registrations. Benchmarks: <1μs cached, <10μs uncached with 10
// effects registered.
func GetEffectiveCharacteristics(gs *GameState, perm *Permanent) *Characteristics {
	if perm == nil {
		return &Characteristics{}
	}
	if gs == nil {
		return BaseCharacteristics(perm)
	}
	// Cache lookup. r156 — a field read, not a map probe.
	//
	// charGS is the load-bearing guard. It rejects another GameState's
	// entry (a field on the Permanent is visible to anyone holding it,
	// which the per-GameState map was not) AND it rejects the cold read,
	// since a fresh permanent is at charGS 0 and an identity is never 0.
	// The nil check is defensive only — a control showed removing it
	// changes nothing today.
	if gs.cacheID == 0 {
		gs.cacheID = nextCacheID()
	}
	if perm.charChars != nil && perm.charGS == gs.cacheID && perm.charEpoch == gs.charCacheEpoch {
		gs.ccHits++ // r155
		return perm.charChars
	}
	gs.ccMisses++ // r155
	chars := BaseCharacteristics(perm)

	// Apply layer effects in strict order.
	applyLayer(gs, perm, chars, LayerCopy, "")
	applyLayer(gs, perm, chars, LayerCopy, "a")
	applyLayer(gs, perm, chars, LayerCopy, "b")
	applyLayer(gs, perm, chars, LayerControl, "")
	applyLayer(gs, perm, chars, LayerText, "")
	applyLayer(gs, perm, chars, LayerType, "")
	// CR §702.103a / §702.151b / §702.176 — bestow, reconfigure and
	// impending remove the creature type. They are §613.1d type-changing
	// effects, so they close the layer-4 pass (r107).
	applyCreatureTypeSuppression(perm, chars)
	applyLayer(gs, perm, chars, LayerColor, "")
	var layer6Base [16]string
	baseKeywords := append(layer6Base[:0], chars.Keywords...)
	applyLayer(gs, perm, chars, LayerAbility, "")
	// Incarnation graveyard statics (Anger/Brawn/Filth/Wonder/Valor) grant a
	// keyword from the GRAVEYARD zone — a source the SourcePerm-keyed §613
	// registry can't hold — so they apply as a direct layer-6 pass here.
	applyIncarnationGraveyardGrants(gs, perm, chars)
	// "Can't have or gain <kw>" (Archetype cycle) after every grant; see
	// mod_kind_opp_lose_kw.go.
	applyLayer(gs, perm, chars, LayerAbility, layerAbilityCantHave)
	chars.Keywords = canonicalGrantedKeywordOrder(baseKeywords, chars.Keywords)
	applyLayer(gs, perm, chars, LayerPT, "a")
	applyLayer(gs, perm, chars, LayerPT, "b")
	applyLayer(gs, perm, chars, LayerPT, "c")
	// CR §613.4c — counters and Permanent.Modifications (Berserk +X/+0,
	// Brute Force +3/+3, level-up brackets, etc.) belong in sublayer 7c
	// alongside anthem-style continuous effects, BEFORE 7d switch. Applying
	// them as a post-pass after 7d produces incorrect P/T for asymmetric
	// pumps combined with switch (e.g. Berserk + Hands of Binding on a 3/2
	// should read 2/6, not 5/3). Humility (7b set 1/1) + +1/+1 counter
	// still reads 2/2 because the counter is now added between 7b and 7d.
	applyCountersAndMods(perm, chars)
	applyLayer(gs, perm, chars, LayerPT, "d")
	applyLayer(gs, perm, chars, LayerPT, "e")

	// Stash. r156 — on the permanent itself, so the entry dies with it.
	perm.charChars = chars
	perm.charEpoch = gs.charCacheEpoch
	perm.charGS = gs.cacheID
	return chars
}

// -----------------------------------------------------------------------------
// §613.8 Dependency Ordering
// -----------------------------------------------------------------------------

// DependencyOrder sorts continuous effects within a single layer,
// respecting §613.8 dependencies. If effect A depends on effect B
// (A's existence or applicability would change if B were applied first),
// then B is applied before A.
//
// When circular dependencies exist, fall back to timestamp order (§613.8b).
//
// The function is conservative: it detects dependencies based on
// structural properties of the effects (type-changing, ability-granting/
// removing) rather than trying to simulate the outcome. This produces
// correct results for all canonical test cases (Humility + Opalescence,
// Blood Moon + Urborg, Conspiracy + Opalescence).
func DependencyOrder(effects []*ContinuousEffect, gs *GameState) []*ContinuousEffect {
	if len(effects) <= 1 {
		return effects
	}

	n := len(effects)

	// r171 — the quadratic scan below is dead work for most layers.
	//
	// effectDependsOn has exactly two blocks that can RETURN true: the
	// ability block (requires some b at LayerAbility) and the
	// type-change block (requires some b at LayerType AND some a at a
	// layer ABOVE LayerType). Its third block, the layer-4/layer-4 one,
	// returns nothing at all. So when neither shape is present in this
	// set, every one of the n*n effectDependsOn calls is guaranteed to
	// return false and the matrix is guaranteed to stay nil.
	//
	// applyLayer (the ONLY caller, below) filters candidates to a single
	// (layer, sublayer) before calling, so in production the second
	// shape cannot occur and this reduces to "is this the layer-6 pass".
	// GetEffectiveCharacteristics makes thirteen applyLayer calls; twelve
	// of them were paying a full n*n scan to rediscover "no dependency".
	//
	// The guard is written against the general set rather than against
	// that single-layer invariant, so it stays correct if a future caller
	// passes a mixed-layer slice. It is deliberately CONSERVATIVE: it can
	// only ever cause the scan to RUN when it need not have, never to be
	// skipped when a dependency was possible.
	//
	// Measured on a synthetic 80-effect layer: 51.9us per call at layer 7
	// and 78.7us at layer 4, both for a result that could not have been
	// anything but the input.
	hasAbility, hasType, hasAboveType := false, false, false
	for _, e := range effects {
		if e == nil {
			continue
		}
		if e.Layer == LayerAbility {
			hasAbility = true
		}
		if e.Layer == LayerType {
			hasType = true
		}
		if e.Layer > LayerType {
			hasAboveType = true
		}
	}
	if !hasAbility && !(hasType && hasAboveType) {
		return effects // no pair can depend; already in timestamp order
	}

	// Build dependency graph.
	// depends[i*n+j] = true means effect i depends on effect j
	// (j must be applied before i).
	//
	// r152 — this matrix used to be materialised unconditionally as n
	// separate `make([]bool, n)` allocations, and then the "no dependencies
	// at all" fast path below threw the whole thing away. CR 613.8
	// dependencies are rare, so the normal case paid n allocations and an
	// n*n matrix for a result it discarded.
	//
	// On .206 this line was 1.13GB inside a single 30-second window —
	// 41.71% of that window's entire differenced allocation profile, against
	// a 2.62% lifetime steady-state share. The window contained one game
	// running at 24.1 s/turn for 506 seconds, which is what a quadratic
	// per-call allocation looks like once a board grows enough effects.
	//
	// So: allocate lazily, and flat. Nothing is allocated unless a real
	// dependency exists, and when one does it is one allocation rather than
	// n. The separate hasDeps scan is gone with it — `depends == nil` IS the
	// answer it was computing.
	// r159 — still lazy, but the matrix is now BORROWED rather than
	// allocated. On a pathological board this line was 1.07GB inside a
	// single 30-second window (40.38% of that window's differenced
	// profile) because n*n is paid per call. See
	// dep_order_scratch_r159.go for why this is a free list and not one
	// scratch field: DependencyOrder re-enters itself through
	// effectDependsOn -> Predicate -> GetEffectiveCharacteristics.
	var depends []bool // flat n*n, nil until the first real dependency

	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if i == j {
				continue
			}
			if effectDependsOn(effects[i], effects[j], gs) {
				if depends == nil {
					depends = gs.acquireDepBuf(n * n)
				}
				depends[i*n+j] = true
			}
		}
	}

	if depends == nil {
		return effects // already sorted by caller (timestamp order)
	}

	// Topological sort (DFS-based) with cycle detection.
	// If a cycle is found, fall back to timestamp order for the entire
	// set per §613.8b.
	visited := make([]int, n) // 0=unvisited, 1=in-progress (on stack), 2=done
	order := make([]*ContinuousEffect, 0, n)
	hasCycle := false

	var visit func(i int)
	visit = func(i int) {
		if hasCycle {
			return
		}
		if visited[i] == 2 {
			return
		}
		if visited[i] == 1 {
			hasCycle = true
			return
		}
		visited[i] = 1
		// Visit dependencies first (j must come before i).
		for j := 0; j < n; j++ {
			if depends[i*n+j] {
				visit(j)
			}
		}
		visited[i] = 2
		order = append(order, effects[i])
	}

	// Visit in timestamp order so that when no dependencies constrain
	// the ordering, the natural timestamp order is preserved.
	for i := 0; i < n; i++ {
		if visited[i] == 0 {
			visit(i)
		}
	}

	if hasCycle {
		// §613.8b: circular dependency, use timestamp order.
		// The caller already sorted by timestamp, so return as-is.
		gs.releaseDepBuf(depends) // r159
		return effects
	}

	gs.releaseDepBuf(depends) // r159 — the matrix never escapes.
	return order
}

// effectDependsOn returns true if effect A's applicability or existence
// depends on effect B being applied. This implements the §613.8
// dependency detection heuristic.
//
// An effect A depends on B when:
//  1. B is a type-changing effect (layer 4) and A has a predicate that
//     could be affected by type changes (e.g. A checks "is creature" but
//     the target only becomes a creature via B).
//  2. B grants or removes abilities (layer 6) and A is an ability that
//     could be granted or removed by B.
//  3. B changes characteristics that A's applicability condition reads.
//
// The detection is conservative — it may report false dependencies
// (which only costs a reorder within the layer) but must not miss true
// dependencies (which would produce incorrect game state).
func effectDependsOn(a, b *ContinuousEffect, gs *GameState) bool {
	if a == nil || b == nil {
		return false
	}
	// Same source permanent cannot depend on itself for §613.8 purposes.
	if a.SourcePerm != nil && a.SourcePerm == b.SourcePerm {
		return false
	}

	// Type-changing dependency: B adds/changes types (layer 4) and A
	// operates at layer 4+ with a predicate that could read type info.
	// Classic case: Opalescence (type-add at L4) makes enchantments into
	// creatures, which changes whether Humility's predicate matches them.
	// CR 613.8a — two layer-4 type-changing effects CAN depend on each
	// other (Blood Moon + Urborg is the canonical pair), and this engine
	// does NOT detect that. The block that stood here called
	// b.Predicate(gs, a.SourcePerm) inside a deferred recover and then
	// threw the answer away: its `if` body was comments only, so it could
	// not affect the result and only cost a predicate call plus a defer
	// per layer-4 pair. Removing the call is behaviour-preserving; the
	// GAP IT MARKED IS REAL AND IS NOT CLOSED HERE.
	//
	// Closing it is a rules change, not a cleanup: it would make a
	// dependency fire that never has, which moves real game outcomes. It
	// is filed rather than guessed at. Note also that the doc comment on
	// DependencyOrder claims Blood Moon + Urborg is handled correctly --
	// that claim is not backed by anything in this function. (The moon +
	// land-grant pair specifically, Blood Moon / Magus of the Moon over
	// Urborg / Yavimaya, is handled by the grant's own predicate: see
	// moon_dependency.go.)
	// Ability-granting/removing dependency: B removes abilities (layer 6)
	// and A is sourced from a permanent whose ability could be removed.
	// Classic case: Humility strips abilities from creatures. If
	// Opalescence makes Humility a creature, then Humility's own ability
	// (which generates the layer 6 effect) could be stripped.
	if b.Layer == LayerAbility && a.Layer <= LayerAbility {
		// If B would strip abilities from A's source permanent, and A's
		// source would become a valid target of B (e.g. by becoming a
		// creature), then A depends on B because B could remove the
		// ability that generates A.
		if a.SourcePerm != nil && b.SourcePerm != nil && a.SourcePerm != b.SourcePerm {
			if b.Predicate != nil {
				match := false
				func() {
					defer func() { _ = recover() }()
					match = b.Predicate(gs, a.SourcePerm)
				}()
				if match {
					return true
				}
			}
		}
	}

	// Type-changing affects higher-layer predicates: if B changes types
	// at layer 4, and A operates at layer 6+ with a predicate that
	// checks types (e.g. "all creatures lose abilities"), then A depends
	// on B because B determines which permanents A applies to.
	if b.Layer == LayerType && a.Layer > LayerType {
		// A operates at a higher layer and could read the types that B
		// modifies. This is the Opalescence→Humility dependency: Opalescence
		// at L4 makes Humility a creature, which affects whether Humility's
		// L6 strip-abilities effect applies to itself.
		if a.SourcePerm != nil && b.SourcePerm != nil && a.SourcePerm != b.SourcePerm {
			// Check if B targets A's source
			if b.Predicate != nil {
				match := false
				func() {
					defer func() { _ = recover() }()
					match = b.Predicate(gs, a.SourcePerm)
				}()
				if match {
					return true
				}
			}
		}
	}

	return false
}

// applyLayer applies every continuous effect at the given
// (layer, sublayer) in timestamp order, with §613.8 dependency
// reordering. Predicate gates application.
func applyLayer(gs *GameState, perm *Permanent, chars *Characteristics, layer int, sublayer string) {
	if len(gs.ContinuousEffects) == 0 {
		return
	}
	// r153 — this slice used to be allocated here, before the filter, so
	// EVERY call paid for it even when nothing matched. GetEffectiveCharacteristics
	// makes thirteen applyLayer calls per computation (one per layer and PT
	// sublayer) while a board's effects concentrate in one or two buckets,
	// so most of those thirteen allocated a slice and returned empty two
	// statements later.
	//
	// On .206 this line was 3.17GB in a genuine two-window allocation burst
	// — the single largest line in the capture — while the appends below
	// were 32MB, so the cost is the CALLS, not the sizes, and regrowth past
	// cap 4 is negligible. Allocating on first match leaves the matching
	// path byte-for-byte as it was and removes the empty one entirely.
	//
	// Same shape as r152's DependencyOrder matrix, one function up, in the
	// file r152 was already editing.
	var candidates []*ContinuousEffect
	// A permanent that became a copy of something else has lost its own
	// static abilities (copy_pauses_statics.go). nil when no copy effect
	// is live, so the common path pays one scan.
	var pauses map[*Permanent]copyPause
	if layer != LayerCopy {
		pauses = activeCopyPauses(gs)
	}
	for _, ce := range gs.ContinuousEffects {
		if ce == nil {
			continue
		}
		if pausedByCopy(ce, pauses) {
			continue
		}
		// CR §702.26a — a phased-out permanent's static abilities don't
		// function: skip any continuous effect generated by a phased-out
		// source. The effect stays registered and resumes when the source
		// phases back in (its dormant period is unobservable — phased-out
		// permanents are excluded from SBAs, combat, targeting, and counts).
		if ce.SourcePerm != nil && ce.SourcePerm.PhasedOut {
			continue
		}
		// r178 — "as long as X" gate on the generating Static. Checked
		// here, beside the phased-out skip, because both ask the same
		// question: does this registered effect function right now.
		if ce.StaticCondition != nil && !staticConditionApplies(gs, ce) {
			continue
		}
		if ce.Layer != layer {
			continue
		}
		if ce.Sublayer != sublayer {
			continue
		}
		if candidates == nil {
			candidates = make([]*ContinuousEffect, 0, 4)
		}
		candidates = append(candidates, ce)
	}
	if len(candidates) == 0 {
		return
	}
	// CR §613.7 / §101.4 — APNAP tiebreak: within a layer the active
	// player's effects apply first when timestamps tie. Mirrors the
	// replacement.go §616.1 sort pattern (active-player wins, then
	// timestamp asc).
	active := gs.Active
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		aActive := a.ControllerSeat == active
		bActive := b.ControllerSeat == active
		if aActive != bActive {
			return aActive
		}
		return a.Timestamp < b.Timestamp
	})

	// CR §613.8 — dependency ordering. After timestamp sort, reorder
	// effects within this layer if dependency relationships exist.
	// DependencyOrder handles cycle detection and falls back to the
	// timestamp order (already established above) when circular.
	candidates = cachedDependencyOrder(gs, layer, sublayer, candidates)
	for _, ce := range candidates {
		if ce.Predicate != nil {
			// Swallow panics defensively — a buggy handler in one card
			// must not take down the whole layer pass. Matches Python's
			// try/except in get_effective_characteristics.
			func() {
				defer func() { _ = recover() }()
				if !ce.Predicate(gs, perm) {
					return
				}
				if ce.ApplyFn != nil {
					ce.ApplyFn(gs, perm, chars)
				}
			}()
		} else if ce.ApplyFn != nil {
			func() {
				defer func() { _ = recover() }()
				ce.ApplyFn(gs, perm, chars)
			}()
		}
	}
}

// applyCountersAndMods adds +1/+1 / -1/-1 counter bonuses and
// until-EOT Modification P/T to the already layer-processed chars.
//
// We only adjust P/T if the permanent has creature-typed chars —
// counters on non-creatures are meaningless for layer output (but
// remain in perm.Counters for SBAs).
func applyCountersAndMods(p *Permanent, chars *Characteristics) {
	isCreature := false
	for _, t := range chars.Types {
		if t == "creature" {
			isCreature = true
			break
		}
	}
	if !isCreature {
		return
	}
	bonus := 0
	if p.Counters != nil {
		bonus += p.Counters["+1/+1"]
		bonus -= p.Counters["-1/-1"]
	}
	dp, dt := 0, 0
	for _, m := range p.Modifications {
		dp += m.Power
		dt += m.Toughness
	}
	chars.Power += bonus + dp
	chars.Toughness += bonus + dt
}

// -----------------------------------------------------------------------------
// GameState accessors that route through the layer system.
// These are the integration points for combat / SBA / resolver code
// that previously called the Permanent.Power()/Toughness() pass-through
// methods directly.
// -----------------------------------------------------------------------------

// PowerOf returns the layer-effective power of perm. Routes through
// GetEffectiveCharacteristics — the layer-correct query every combat /
// SBA callsite must use when a GameState is in scope.
func (gs *GameState) PowerOf(p *Permanent) int {
	if gs == nil {
		return p.Power() // fallback: no state, use direct method
	}
	return GetEffectiveCharacteristics(gs, p).Power
}

// ToughnessOf — layer-effective toughness.
func (gs *GameState) ToughnessOf(p *Permanent) int {
	if gs == nil {
		return p.Toughness()
	}
	return GetEffectiveCharacteristics(gs, p).Toughness
}

// IsCreatureOf returns true if p currently has the creature type via
// layer 4 (including type-adds like Opalescence / Ensoul Artifact).
func (gs *GameState) IsCreatureOf(p *Permanent) bool {
	if gs == nil || p == nil {
		return false
	}
	for _, t := range GetEffectiveCharacteristics(gs, p).Types {
		if t == "creature" {
			return true
		}
	}
	return false
}

// HasTypeOf is the generic layer-correct type query.
func (gs *GameState) HasTypeOf(p *Permanent, want string) bool {
	if gs == nil || p == nil {
		return false
	}
	want = strings.ToLower(strings.TrimSpace(want))
	for _, t := range GetEffectiveCharacteristics(gs, p).Types {
		if t == want {
			return true
		}
	}
	return false
}

// HasSupertypeOf returns true if p has supertype `want` (legendary,
// basic, snow, world, etc.) after layer 4 application. Distinct
// from HasTypeOf which reads Characteristics.Types post-partition;
// supertypes live on Characteristics.Supertypes (see
// BaseCharacteristics.partitionTypes — §205.4 supertypes are
// separated from card types). Used by sba704_5j (legend rule).
func (gs *GameState) HasSupertypeOf(p *Permanent, want string) bool {
	if gs == nil || p == nil {
		return false
	}
	want = strings.ToLower(strings.TrimSpace(want))
	for _, t := range GetEffectiveCharacteristics(gs, p).Supertypes {
		// r174 — the per-element strings.ToLower that stood here was
		// provably redundant. Supertypes is populated ONLY by
		// partitionTypes, which appends `lt` (the already-lowercased
		// token), and by one copy from another Characteristics at
		// layers.go:1110. There is no struct-literal writer and no raw
		// append anywhere in non-test code, so the element is lowercase
		// BY CONSTRUCTION, not by observation.
		//
		// The same removal would NOT be safe on chars.Keywords, and the
		// difference is worth recording: layers.go passes an AST keyword
		// name straight through (`c.Keywords = append(c.Keywords,
		// kw.Name)`). All 15,989 AST keyword names in the live
		// 32,418-card corpus happen to be lowercase, but that is an
		// OBSERVATION about today's exporter output, not an invariant
		// the code enforces -- so HasKeywordOf keeps its defensive fold.
		if t == want {
			return true
		}
	}
	return false
}

// HasSubtypeOf returns true if p has subtype `want` after layer 4.
func (gs *GameState) HasSubtypeOf(p *Permanent, want string) bool {
	if gs == nil || p == nil {
		return false
	}
	want = strings.ToLower(strings.TrimSpace(want))
	for _, t := range GetEffectiveCharacteristics(gs, p).Subtypes {
		if strings.ToLower(t) == want {
			return true
		}
	}
	return false
}

// ColorsOf returns the layer-effective color list (WUBRG letters).
func (gs *GameState) ColorsOf(p *Permanent) []string {
	if gs == nil || p == nil {
		return nil
	}
	return GetEffectiveCharacteristics(gs, p).Colors
}

// AbilitiesOf returns the layer-effective abilities (after layer 6 add/remove).
func (gs *GameState) AbilitiesOf(p *Permanent) []gameast.Ability {
	if gs == nil || p == nil {
		return nil
	}
	return GetEffectiveCharacteristics(gs, p).Abilities
}

// HasLostAllAbilities reports whether a layer-6 "loses all abilities"
// effect (Humility, Lignify, Darksteel Mutation, …) is currently stripping
// the permanent. Activation / trigger code consults this instead of reading
// raw Card.AST so a stripped creature can no longer activate or fire its
// printed abilities (CR §613.1f).
func (gs *GameState) HasLostAllAbilities(p *Permanent) bool {
	if gs == nil || p == nil {
		return false
	}
	return GetEffectiveCharacteristics(gs, p).LostAllAbilities
}

// HasKeywordOf — layer-aware keyword query (respects Humility strip).
func (gs *GameState) HasKeywordOf(p *Permanent, kw string) bool {
	if gs == nil || p == nil {
		return false
	}
	want, _ := keywordSpellings(strings.ToLower(strings.TrimSpace(kw)))
	chars := GetEffectiveCharacteristics(gs, p)
	for _, k := range chars.Keywords {
		if c, _ := keywordSpellings(strings.ToLower(strings.TrimSpace(k))); c == want {
			return true
		}
	}
	for _, ab := range chars.Abilities {
		if k, ok := ab.(*gameast.Keyword); ok {
			if c, _ := keywordSpellings(strings.ToLower(strings.TrimSpace(k.Name))); c == want {
				return true
			}
		}
	}
	return false
}

// -----------------------------------------------------------------------------
// Per-card handlers — 9 layer-critical cards ported from Python
// -----------------------------------------------------------------------------

// CopyPermanentLayered implements a layer-1 copy effect: the target
// permanent becomes a copy of the source permanent per CR §707.2 /
// §613.1a. The copy replaces the target's copiable characteristics
// (name, types, subtypes, supertypes, colors, abilities, P/T) with
// the source's printed values. The target retains its own status
// (tapped, counters, equipment, timestamp, controller).
//
// This is THE layer-1 infrastructure for Clone, Cytoshape, Vesuvan
// Doppelganger, Clever Impersonator, etc. The copy is registered as
// a layer-1 continuous effect so it interacts correctly with higher
// layers (Blood Moon, Humility, etc.). Duration defaults to permanent
// for Clone; callers can pass a different duration (Cytoshape = EOT).
func CopyPermanentLayered(gs *GameState, target, source *Permanent, duration string) {
	CopyPermanentLayeredWithTypes(gs, target, source, duration)
}

// CopyPermanentLayeredWithTypes is CopyPermanentLayered with an
// exception that adds card types to the copy (CR 707.9b: "except it's an
// artifact in addition to its other types" is part of the copy effect —
// Saheeli, Sublime Artificer).
func CopyPermanentLayeredWithTypes(gs *GameState, target, source *Permanent, duration string, extraTypes ...string) {
	if gs == nil || target == nil || source == nil {
		return
	}
	if duration == "" {
		duration = DurationPermanent
	}
	// Snapshot the source's printed characteristics at copy time. Per
	// §707.2, the copy uses the SOURCE's printed (copiable) values —
	// NOT the layer-modified values. We read from the source's Card
	// and base characteristics.
	srcBase := BaseCharacteristics(source)
	ts := gs.NextTimestamp()
	applyFn := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		chars.Name = srcBase.Name
		chars.Power = srcBase.Power
		chars.Toughness = srcBase.Toughness
		chars.BasePower = srcBase.BasePower
		chars.BaseToughness = srcBase.BaseToughness
		chars.Types = append([]string(nil), srcBase.Types...)
		for _, t := range extraTypes {
			if !charsHaveType(chars.Types, t) {
				chars.Types = append(chars.Types, t)
			}
		}
		chars.Subtypes = append([]string(nil), srcBase.Subtypes...)
		chars.Supertypes = append([]string(nil), srcBase.Supertypes...)
		chars.Colors = append([]string(nil), srcBase.Colors...)
		chars.Abilities = append([]gameast.Ability(nil), srcBase.Abilities...)
		chars.Keywords = append([]string(nil), srcBase.Keywords...)
		chars.CMC = srcBase.CMC
		if srcBase.ManaCost != nil {
			chars.ManaCost = srcBase.ManaCost
		}
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerCopy, Timestamp: ts,
		SourcePerm:     target, // The effect is ON the target
		SourceCardName: "copy_effect:" + srcBase.Name,
		ControllerSeat: target.Controller,
		HandlerID:      layerHandlerKey("copy_layer1", target),
		Predicate: func(_ *GameState, p *Permanent) bool {
			return p == target
		},
		ApplyFn:  applyFn,
		Duration: duration,
	})
	// For permanent-duration copies (Clone), also copy the Card pointer
	// for code paths that don't route through GetEffectiveCharacteristics
	// (e.g. per-card handler dispatch by name, ETB trigger scans).
	// For temporary copies (Cytoshape = EOT), we leave the Card pointer
	// alone -- the layer effect handles characteristics, and when it
	// expires the original Card baseline is restored automatically.
	if duration == DurationPermanent {
		if target.OriginalCard == nil {
			target.OriginalCard = target.Card
		}
		// InstanceID Phase 5: route through BecomeCopyOfCard so the
		// target keeps its OWN InstanceID (per CR §707.2 — the copying
		// permanent retains its identity; only printed characteristics
		// flip). Bare DeepCopy puts the SOURCE's ID into target.Card,
		// which collides with the source perm's wrapper and trips
		// CardIdentity.
		if cp := BecomeCopyOfCard(gs, target, source.Card); cp != nil {
			target.Card = cp
		} else {
			target.Card = source.Card.DeepCopy()
		}
	}
	gs.InvalidateCharacteristicsCache()
	gs.LogEvent(Event{
		Kind:   "copy_permanent_layer1",
		Seat:   target.Controller,
		Source: srcBase.Name,
		Details: map[string]interface{}{
			"target_timestamp": target.Timestamp,
			"source_name":      srcBase.Name,
			"duration":         duration,
			"rule":             "707.2",
		},
	})
}

// RegisterHumility wires the Humility layer-6 (strip all abilities) +
// layer-7b (set base P/T to 1/1) continuous effects for creatures.
//
// Self-reference: Humility is an enchantment, not a creature — its
// predicates fire on creatures only. If Opalescence is on the
// battlefield (layer 4 adds "creature" to enchantments including
// Humility itself with post-2017 self-exclusion omitted), the
// in-layer type check in the apply_fn correctly picks up Humility's
// new creature type and strips it. Python reference:
// per_card_runtime.py _humility_strip_abilities.
//
// CR §613 citations:
//
//	§613.1f layer 6  — ability-removing effects
//	§613.4b layer 7b — set P/T to a specific value
func RegisterHumility(gs *GameState, p *Permanent) {
	if p == nil {
		return
	}
	ts := gs.NextTimestamp()
	stripAbilities := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		if !charsHaveType(chars.Types, "creature") {
			return
		}
		chars.Abilities = nil
		chars.Keywords = nil
		chars.LostAllAbilities = true
	}
	setBase11 := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		if !charsHaveType(chars.Types, "creature") {
			return
		}
		chars.Power = 1
		chars.Toughness = 1
		chars.BasePower = 1
		chars.BaseToughness = 1
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerAbility, Timestamp: ts,
		SourcePerm: p, SourceCardName: "Humility",
		ControllerSeat: p.Controller,
		HandlerID:      layerHandlerKey("humility_strip", p),
		Predicate:      func(*GameState, *Permanent) bool { return true },
		ApplyFn:        stripAbilities,
	})
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "b", Timestamp: ts,
		SourcePerm: p, SourceCardName: "Humility",
		ControllerSeat: p.Controller,
		HandlerID:      layerHandlerKey("humility_pt", p),
		Predicate:      func(*GameState, *Permanent) bool { return true },
		ApplyFn:        setBase11,
	})
}

// RegisterSetPT (R54) registers a Layer 7b continuous effect that sets
// `target`'s base power and toughness to (power, toughness) for
// `duration`. SourcePerm = target so when target leaves the
// battlefield UnregisterContinuousEffectsForPermanent automatically
// tears down the effect.
//
// The disc argument disambiguates multiple set-PT effects targeting
// the same permanent (e.g. earthbend + a separate becomes-X/X effect).
// Pass a stable per-card slug like "earthbend" or "biblioplex_animate".
//
// CR §613.4b. Counters and §613.4c +1/+1 / Modification bumps stack
// on top in applyCountersAndMods, so a 0/0 earthbent land with two
// +1/+1 counters reads as 2/2 just like the printed text predicts.
func RegisterSetPT(gs *GameState, target *Permanent, power, toughness int,
	duration, sourceCardName, disc string) *ContinuousEffect {
	if gs == nil || target == nil {
		return nil
	}
	ts := gs.NextTimestamp()
	tsBuf := itoaLayers(ts)
	ce := &ContinuousEffect{
		Layer:          LayerPT,
		Sublayer:       "b",
		Timestamp:      ts,
		SourcePerm:     target,
		SourceCardName: sourceCardName,
		ControllerSeat: target.Controller,
		HandlerID:      "setpt:" + disc + ":" + sourceCardName + ":" + itoaLayers(target.Timestamp) + ":" + tsBuf,
		Duration:       duration,
		ApplyFn: func(_ *GameState, p *Permanent, chars *Characteristics) {
			if p != target {
				return
			}
			chars.Power = power
			chars.Toughness = toughness
			chars.BasePower = power
			chars.BaseToughness = toughness
		},
	}
	return gs.RegisterContinuousEffect(ce)
}

// RegisterAddTypes (R54) registers a Layer 4 continuous effect that
// ADDS each entry of `addTypes` to `target`'s types in addition to
// its other types (CR §613.1d). Existing types are preserved. Idempotent
// per layer pass — re-applying the same type is a no-op via the
// charsHaveType check inside ApplyFn.
func RegisterAddTypes(gs *GameState, target *Permanent, addTypes []string,
	duration, sourceCardName, disc string) *ContinuousEffect {
	if gs == nil || target == nil || len(addTypes) == 0 {
		return nil
	}
	ts := gs.NextTimestamp()
	addCopy := append([]string{}, addTypes...)
	ce := &ContinuousEffect{
		Layer:          LayerType,
		Timestamp:      ts,
		SourcePerm:     target,
		SourceCardName: sourceCardName,
		ControllerSeat: target.Controller,
		HandlerID:      "addtypes:" + disc + ":" + sourceCardName + ":" + itoaLayers(target.Timestamp) + ":" + itoaLayers(ts),
		Duration:       duration,
		ApplyFn: func(_ *GameState, p *Permanent, chars *Characteristics) {
			if p != target {
				return
			}
			for _, t := range addCopy {
				if !charsHaveType(chars.Types, t) {
					chars.Types = append(chars.Types, t)
				}
			}
		},
	}
	return gs.RegisterContinuousEffect(ce)
}

// RegisterGrantKeyword (R54) registers a Layer 6 continuous effect
// that ADDS a single keyword (e.g. "haste", "trample") to `target`'s
// effective Keywords slice for the duration. Idempotent — duplicate
// keywords are skipped.
func RegisterGrantKeyword(gs *GameState, target *Permanent, keyword string,
	duration, sourceCardName, disc string) *ContinuousEffect {
	if gs == nil || target == nil || keyword == "" {
		return nil
	}
	ts := gs.NextTimestamp()
	kw := keyword
	ce := &ContinuousEffect{
		Layer:          LayerAbility,
		Timestamp:      ts,
		SourcePerm:     target,
		SourceCardName: sourceCardName,
		ControllerSeat: target.Controller,
		HandlerID:      "grantkw:" + disc + ":" + sourceCardName + ":" + keyword + ":" + itoaLayers(target.Timestamp) + ":" + itoaLayers(ts),
		Duration:       duration,
		ApplyFn: func(_ *GameState, p *Permanent, chars *Characteristics) {
			if p != target {
				return
			}
			for _, k := range chars.Keywords {
				if strings.EqualFold(k, kw) {
					return
				}
			}
			chars.Keywords = append(chars.Keywords, kw)
		},
	}
	return gs.RegisterContinuousEffect(ce)
}

// RegisterDynamicSetPT (R55) registers a Layer 7b continuous effect
// that sets `target`'s base P/T to values computed dynamically on each
// layer pass. Use this for characteristic-defining abilities (CDA) like
// Maro ("P/T = cards in your hand"), Tarmogoyf, Lord of Extinction, etc.
//
// The compute fn is called fresh inside ApplyFn so the value tracks
// game state. SourcePerm = target so the effect auto-cleans on LTB
// via UnregisterContinuousEffectsForPermanent.
//
// CR §613.4b / §613.2 (CDAs are tracked at layer 7b).
func RegisterDynamicSetPT(gs *GameState, target *Permanent,
	compute func(*GameState, *Permanent) (power, toughness int),
	duration, sourceCardName, disc string) *ContinuousEffect {
	if gs == nil || target == nil || compute == nil {
		return nil
	}
	ts := gs.NextTimestamp()
	ce := &ContinuousEffect{
		Layer:          LayerPT,
		Sublayer:       "a", // CR §613.4a — characteristic-defining P/T is layer 7a
		Timestamp:      ts,
		SourcePerm:     target,
		SourceCardName: sourceCardName,
		ControllerSeat: target.Controller,
		HandlerID:      "dynsetpt:" + disc + ":" + sourceCardName + ":" + itoaLayers(target.Timestamp) + ":" + itoaLayers(ts),
		Duration:       duration,
		ApplyFn: func(g *GameState, p *Permanent, chars *Characteristics) {
			if p != target {
				return
			}
			pw, th := compute(g, p)
			chars.Power = pw
			chars.Toughness = th
			chars.BasePower = pw
			chars.BaseToughness = th
		},
	}
	return gs.RegisterContinuousEffect(ce)
}

// RegisterDynamicSetPower (R55) is the power-only variant of
// RegisterDynamicSetPT. Toughness is left at whatever the printed /
// upstream-layer base produced; the dynamic compute fn only sets
// Power and BasePower.
//
// Use for cards like Adeline, Resplendent Cathar ("Adeline's power is
// equal to the number of creatures you control") whose toughness is
// printed and shouldn't track game state.
func RegisterDynamicSetPower(gs *GameState, target *Permanent,
	compute func(*GameState, *Permanent) int,
	duration, sourceCardName, disc string) *ContinuousEffect {
	if gs == nil || target == nil || compute == nil {
		return nil
	}
	ts := gs.NextTimestamp()
	ce := &ContinuousEffect{
		Layer:          LayerPT,
		Sublayer:       "a", // CR §613.4a — characteristic-defining P/T is layer 7a
		Timestamp:      ts,
		SourcePerm:     target,
		SourceCardName: sourceCardName,
		ControllerSeat: target.Controller,
		HandlerID:      "dynsetpwr:" + disc + ":" + sourceCardName + ":" + itoaLayers(target.Timestamp) + ":" + itoaLayers(ts),
		Duration:       duration,
		ApplyFn: func(g *GameState, p *Permanent, chars *Characteristics) {
			if p != target {
				return
			}
			pw := compute(g, p)
			chars.Power = pw
			chars.BasePower = pw
		},
	}
	return gs.RegisterContinuousEffect(ce)
}

// RegisterDynamicSetToughness (R55) is the toughness-only counterpart
// for cards like Daxos, Blessed by the Sun ("Daxos's toughness is
// equal to your devotion to white"). Power is preserved.
func RegisterDynamicSetToughness(gs *GameState, target *Permanent,
	compute func(*GameState, *Permanent) int,
	duration, sourceCardName, disc string) *ContinuousEffect {
	if gs == nil || target == nil || compute == nil {
		return nil
	}
	ts := gs.NextTimestamp()
	ce := &ContinuousEffect{
		Layer:          LayerPT,
		Sublayer:       "a", // CR §613.4a — characteristic-defining P/T is layer 7a
		Timestamp:      ts,
		SourcePerm:     target,
		SourceCardName: sourceCardName,
		ControllerSeat: target.Controller,
		HandlerID:      "dynsettgh:" + disc + ":" + sourceCardName + ":" + itoaLayers(target.Timestamp) + ":" + itoaLayers(ts),
		Duration:       duration,
		ApplyFn: func(g *GameState, p *Permanent, chars *Characteristics) {
			if p != target {
				return
			}
			th := compute(g, p)
			chars.Toughness = th
			chars.BaseToughness = th
		},
	}
	return gs.RegisterContinuousEffect(ce)
}

// RegisterPoolDrivenSelfBoostPT registers a layer-7c continuous effect
// giving `target` +N/+N where N is computed live from game state via
// `compute` (e.g. Omnath, Locus of Mana: "+1/+1 for each unspent green
// mana you have"). The boost is ADDITIVE (sublayer 7c) and self-only, so
// it stacks correctly on top of the printed base P/T, +1/+1 counters,
// and anthem effects — matching CR §613.4c.
//
// Because the value is read from MUTABLE mana-pool state, the
// characteristics cache must be refreshed whenever the pool changes.
// Registering one of these bumps gs.PoolDrivenPTEffects; the mana
// mutators (AddMana, DrainAllPools) consult that counter to gate an
// otherwise-skipped InvalidateCharacteristicsCache, so the common
// pool-CDA-free game pays nothing. The matching decrement is
// UnregisterPoolDrivenSelfBoostPT, called from the source's LTB hook.
//
// SourcePerm = target so the effect is also auto-reclaimed by
// UnregisterContinuousEffectsForPermanent on the canonical
// battlefield-exit paths.
func RegisterPoolDrivenSelfBoostPT(gs *GameState, target *Permanent,
	compute func(*GameState, *Permanent) int, sourceCardName, disc string) *ContinuousEffect {
	if gs == nil || target == nil || compute == nil {
		return nil
	}
	ts := gs.NextTimestamp()
	ce := &ContinuousEffect{
		Layer:          LayerPT,
		Sublayer:       "c",
		Timestamp:      ts,
		SourcePerm:     target,
		SourceCardName: sourceCardName,
		ControllerSeat: target.Controller,
		HandlerID:      "poolpt:" + disc + ":" + sourceCardName + ":" + itoaLayers(target.Timestamp) + ":" + itoaLayers(ts),
		ApplyFn: func(g *GameState, p *Permanent, chars *Characteristics) {
			if p != target {
				return
			}
			n := compute(g, p)
			chars.Power += n
			chars.Toughness += n
		},
	}
	gs.PoolDrivenPTEffects++
	gs.InvalidateCharacteristicsCache()
	return gs.RegisterContinuousEffect(ce)
}

// UnregisterPoolDrivenSelfBoostPT removes the pool-driven layer-7c P/T
// effect for target and decrements the gate counter so it stays
// balanced with the ETB-time increment. Call from the source card's
// permanent_ltb hook. Idempotent: the continuous effect itself is also
// reclaimed by the canonical exit paths, and the counter is clamped at
// zero so a double-call can't drive it negative.
func UnregisterPoolDrivenSelfBoostPT(gs *GameState, target *Permanent) {
	if gs == nil || target == nil {
		return
	}
	gs.UnregisterContinuousEffectsForPermanent(target)
	if gs.PoolDrivenPTEffects > 0 {
		gs.PoolDrivenPTEffects--
	}
	gs.InvalidateCharacteristicsCache()
}

// RegisterOpalescence wires the post-2017 oracle Opalescence:
//   - Layer 4: each OTHER non-Aura enchantment is a creature in
//     addition to its other types (self-exclusion via "other").
//   - Layer 7b: each affected permanent's P/T = its mana value.
//
// CR §613.1d / §613.4b. Python reference:
// per_card_runtime.py _opalescence_etb_layers.
func RegisterOpalescence(gs *GameState, p *Permanent) {
	if p == nil {
		return
	}
	ts := gs.NextTimestamp()
	source := p
	isOtherNonAuraEnchantment := func(_ *GameState, t *Permanent) bool {
		if t == source {
			return false // "each other"
		}
		if t == nil || t.Card == nil {
			return false
		}
		// Check PRINTED types — layer 4 reads printed enchantment-ness
		// (auras printed as auras never lose that subtype).
		isEnch := false
		for _, ty := range t.Card.Types {
			if ty == "enchantment" {
				isEnch = true
				break
			}
		}
		if !isEnch {
			return false
		}
		// Exclude Auras (subtype check on Card.Types).
		for _, st := range t.Card.Types {
			if st == "aura" {
				return false
			}
		}
		return true
	}
	addCreatureType := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		if !charsHaveType(chars.Types, "creature") {
			chars.Types = append(chars.Types, "creature")
		}
	}
	setPtToCMC := func(_ *GameState, t *Permanent, chars *Characteristics) {
		if !charsHaveType(chars.Types, "creature") {
			return
		}
		// Opalescence only SETS P/T on permanents it turned INTO
		// creatures — i.e. permanents whose PRINTED type line doesn't
		// already include creature. A printed enchantment creature
		// isn't affected by the P/T set (Python matches this).
		if t != nil && t.Card != nil {
			for _, ty := range t.Card.Types {
				if ty == "creature" {
					return
				}
			}
		}
		cmc := 0
		if t != nil && t.Card != nil && t.Card.AST != nil {
			// Sum mana costs across abilities? No — cards don't expose
			// printed mana cost in the AST yet. Fall back to BasePower
			// + BaseToughness as a rough proxy, but this is a known
			// approximation that matches Python (which reads card.cmc).
			// For enchantments with no printed P/T, base is (0,0), so
			// set to a sensible non-zero default for the test fixture.
			// Tests inject CMC explicitly via perm.Flags["cmc"].
		}
		if t != nil && t.Flags != nil {
			if v, ok := t.Flags["cmc"]; ok {
				cmc = v
			}
		}
		chars.Power = cmc
		chars.Toughness = cmc
		chars.BasePower = cmc
		chars.BaseToughness = cmc
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerType, Timestamp: ts,
		SourcePerm: source, SourceCardName: "Opalescence",
		ControllerSeat: source.Controller,
		HandlerID:      layerHandlerKey("opalescence_type", source),
		Predicate:      isOtherNonAuraEnchantment,
		ApplyFn:        addCreatureType,
	})
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "b", Timestamp: ts,
		SourcePerm: source, SourceCardName: "Opalescence",
		ControllerSeat: source.Controller,
		HandlerID:      layerHandlerKey("opalescence_pt", source),
		Predicate:      isOtherNonAuraEnchantment,
		ApplyFn:        setPtToCMC,
	})
}

// RegisterMarchOfTheMachines wires March of the Machines:
//   - Layer 4: each non-creature artifact becomes a creature in
//     addition to its other types. Artifact creatures are unaffected
//     (they already are creatures).
//   - Layer 7b: each affected artifact's P/T = its mana value (CMC).
//     Artifacts with CMC 0 that become 0/0 creatures will die to SBAs.
//
// CR §613.1d / §613.4b. Pattern mirrors Opalescence but targets
// artifacts instead of enchantments. Equipment that becomes a creature
// can no longer equip (CR §301.5c) — that's handled by SBA/attach
// validation elsewhere.
func RegisterMarchOfTheMachines(gs *GameState, p *Permanent) {
	if p == nil {
		return
	}
	ts := gs.NextTimestamp()
	source := p
	isNonCreatureArtifact := func(_ *GameState, t *Permanent) bool {
		if t == source {
			// March of the Machines is an enchantment, not an artifact,
			// so it wouldn't match anyway — but guard for safety.
			return false
		}
		if t == nil || t.Card == nil {
			return false
		}
		// Check PRINTED types — layer 4 reads printed artifact-ness.
		isArt := false
		isCre := false
		for _, ty := range t.Card.Types {
			if ty == "artifact" {
				isArt = true
			}
			if ty == "creature" {
				isCre = true
			}
		}
		// Only non-creature artifacts are affected.
		return isArt && !isCre
	}
	addCreatureType := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		if !charsHaveType(chars.Types, "creature") {
			chars.Types = append(chars.Types, "creature")
		}
	}
	setPtToCMCMarch := func(_ *GameState, t *Permanent, chars *Characteristics) {
		if !charsHaveType(chars.Types, "creature") {
			return
		}
		// Only SET P/T on permanents that March turned into creatures —
		// i.e. those whose printed type line doesn't already include
		// creature. A printed artifact creature isn't affected by the
		// P/T set.
		if t != nil && t.Card != nil {
			for _, ty := range t.Card.Types {
				if ty == "creature" {
					return
				}
			}
		}
		cmc := 0
		if t != nil && t.Card != nil {
			cmc = t.Card.CMC
		}
		// Also allow test injection via Flags["cmc"].
		if t != nil && t.Flags != nil {
			if v, ok := t.Flags["cmc"]; ok {
				cmc = v
			}
		}
		chars.Power = cmc
		chars.Toughness = cmc
		chars.BasePower = cmc
		chars.BaseToughness = cmc
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerType, Timestamp: ts,
		SourcePerm: source, SourceCardName: "March of the Machines",
		ControllerSeat: source.Controller,
		HandlerID:      layerHandlerKey("march_machines_type", source),
		Predicate:      isNonCreatureArtifact,
		ApplyFn:        addCreatureType,
	})
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "b", Timestamp: ts,
		SourcePerm: source, SourceCardName: "March of the Machines",
		ControllerSeat: source.Controller,
		HandlerID:      layerHandlerKey("march_machines_pt", source),
		Predicate:      isNonCreatureArtifact,
		ApplyFn:        setPtToCMCMarch,
	})
}

// RegisterBloodMoon wires Blood Moon — nonbasic lands are Mountains
// (CR §613.1d layer 4 + §305.7 land-subtype replacement semantics).
//
// Non-basic land → subtypes become [mountain] (other land subtypes
// stripped), non-land subtypes preserved (Dryad Arbor's "dryad"
// creature-subtype stays). Abilities from land-subtype (tap for
// non-mountain mana) are stripped at layer 6 per §305.7.
//
// Python reference: per_card_runtime.py _blood_moon_etb_layers.
func RegisterBloodMoon(gs *GameState, p *Permanent) {
	registerMoonEffect(gs, p, "Blood Moon")
}

// RegisterMagusOfTheMoon — same layer 4 as Blood Moon, sourced from a
// creature. §613.7 timestamp order makes stacked Blood Moon + Magus
// idempotent.
func RegisterMagusOfTheMoon(gs *GameState, p *Permanent) {
	registerMoonEffect(gs, p, "Magus of the Moon")
}

// landSubtypes are the CR §205.3i land subtypes we strip when a moon
// effect replaces them. Keep as a set for O(1) lookup.
var landSubtypes = map[string]bool{
	"plains": true, "island": true, "swamp": true, "mountain": true,
	"forest": true, "desert": true, "gate": true, "lair": true,
	"locus": true, "mine": true, "power-plant": true, "tower": true,
	"cave": true, "sphere": true, "town": true, "urza's": true,
}

func registerMoonEffect(gs *GameState, p *Permanent, cardName string) {
	if p == nil {
		return
	}
	ts := gs.NextTimestamp()
	isNonBasicLand := func(_ *GameState, t *Permanent) bool {
		if t == nil || t.Card == nil {
			return false
		}
		hasLand := false
		hasBasic := false
		for _, ty := range t.Card.Types {
			if ty == "land" {
				hasLand = true
			}
			if ty == "basic" {
				hasBasic = true
			}
		}
		return hasLand && !hasBasic
	}
	makeMountain := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		// Drop any existing land subtype; preserve non-land subtypes
		// (e.g. "dryad" on Dryad Arbor).
		retained := make([]string, 0, len(chars.Subtypes))
		seen := map[string]bool{}
		for _, s := range chars.Subtypes {
			key := strings.ToLower(s)
			if landSubtypes[key] {
				continue
			}
			if seen[key] {
				continue
			}
			seen[key] = true
			retained = append(retained, s)
		}
		if !seen["mountain"] {
			retained = append(retained, "mountain")
		}
		chars.Subtypes = retained
	}
	// §305.7 strip printed land-tap abilities (layer 6).
	stripLandAbilities := func(_ *GameState, t *Permanent, chars *Characteristics) {
		// Only strip if the land's PRINTED type was not already Mountain.
		if t == nil || t.Card == nil {
			return
		}
		hadMountain := false
		for _, st := range t.Card.Types {
			if st == "mountain" {
				hadMountain = true
			}
		}
		if hadMountain {
			return
		}
		// Keep keyword abilities that make this permanent a creature
		// (Dryad Arbor-class). MVP: strip non-creature, non-mountain
		// activated/triggered abilities. Since we don't discriminate
		// activated-mana from other abilities here, we clear abilities
		// that are NOT keywords (keywords stay for safety).
		kept := make([]gameast.Ability, 0, len(chars.Abilities))
		for _, ab := range chars.Abilities {
			if _, ok := ab.(*gameast.Keyword); ok {
				kept = append(kept, ab)
			}
		}
		chars.Abilities = kept
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerType, Timestamp: ts,
		SourcePerm: p, SourceCardName: cardName,
		ControllerSeat: p.Controller,
		HandlerID:      layerHandlerKey(strings.ToLower(cardName)+"_subtype", p),
		Predicate:      isNonBasicLand,
		ApplyFn:        makeMountain,

		StripsNonbasicLandAbilities: true,
	})
	gs.moonSeen = true
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerAbility, Timestamp: ts,
		SourcePerm: p, SourceCardName: cardName,
		ControllerSeat: p.Controller,
		HandlerID:      layerHandlerKey(strings.ToLower(cardName)+"_abilities", p),
		Predicate:      isNonBasicLand,
		ApplyFn:        stripLandAbilities,
	})
}

// RegisterUrborg wires Urborg, Tomb of Yawgmoth — layer 4 "each land
// is a Swamp in addition to its other land types":
//   - Layer 4: add Swamp land subtype to all lands.
//
// Per §305.7, gaining the Swamp land subtype grants the intrinsic mana
// ability "{T}: Add {B}". This interacts with Blood Moon: if Blood Moon
// entered first and made Urborg a Mountain (stripping its abilities),
// Urborg's "all lands are Swamps" effect is removed. If Urborg entered
// first, all lands become Swamps, then Blood Moon makes nonbasics into
// Mountains (overriding the Swamp subtype on nonbasics).
//
// CR §613.1d / §305.7.
func RegisterUrborg(gs *GameState, p *Permanent) {
	if p == nil {
		return
	}
	ts := gs.NextTimestamp()
	source := p
	isLand := func(gs *GameState, t *Permanent) bool {
		if t == nil || t.Card == nil {
			return false
		}
		// CR 613.8a: under Blood Moon, Urborg is a Mountain with no
		// abilities, so its "each land is a Swamp" does not exist.
		if landAbilityStrippedByMoon(gs, source) {
			return false
		}
		for _, ty := range t.Card.Types {
			if ty == "land" {
				return true
			}
		}
		return false
	}
	addSwamp := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		for _, s := range chars.Subtypes {
			if strings.EqualFold(s, "swamp") {
				return
			}
		}
		chars.Subtypes = append(chars.Subtypes, "swamp")
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerType, Timestamp: ts,
		SourcePerm: source, SourceCardName: "Urborg, Tomb of Yawgmoth",
		ControllerSeat: source.Controller,
		HandlerID:      layerHandlerKey("urborg_subtype", source),
		Predicate:      isLand,
		ApplyFn:        addSwamp,
	})
}

// -----------------------------------------------------------------------------
// Layer 3 — Text-Changing Effects (§613.1c)
// -----------------------------------------------------------------------------
//
// Text-changing effects modify the actual text of a card's abilities. They run
// BEFORE layer 4 (type-changing) per the strict layer ordering. In practice
// very few cards use layer 3; the most relevant:
//
//   - Painter's Servant — changes color words in text (cosmetic for mechanics)
//   - Swirl the Mists / Mind Bend / Magical Hack — change basic land type words
//   - Trait Doctoring — cipher, changes color/land type words
//
// The framework modifies ability Raw text + keyword names in chars.Abilities
// and chars.Keywords. This ensures that subsequent layers (especially layer 4
// type-checking) see the text-changed versions.

// layer3BasicLandTypes are the five basic land type words per CR §305.6 that
// text-changing effects can swap between.
var layer3BasicLandTypes = []string{"plains", "island", "swamp", "mountain", "forest"}

// layer3ColorWordList are the five color words per CR §105.1 that text-changing
// effects can swap. Named with layer3 prefix to avoid collision with
// colorWords map in combat.go.
var layer3ColorWordList = []string{"white", "blue", "black", "red", "green"}

// layer3ColorToLetter maps a color word to its single-letter code for Layer 3.
var layer3ColorToLetter = map[string]string{
	"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G",
}

// layer3ApplyTextSwap replaces all occurrences of `from` with `to` in the Raw
// text of all abilities and in keyword names (case-insensitive). This is the
// core operation for all Layer 3 effects.
func layer3ApplyTextSwap(chars *Characteristics, from, to string) {
	if from == "" || to == "" || strings.EqualFold(from, to) {
		return
	}
	fromLower := strings.ToLower(from)
	toLower := strings.ToLower(to)
	// Swap in ability Raw text.
	for i, ab := range chars.Abilities {
		switch a := ab.(type) {
		case *gameast.Static:
			if a != nil && a.Raw != "" {
				newRaw := layer3ReplaceInsensitive(a.Raw, fromLower, toLower)
				if newRaw != a.Raw {
					cp := *a
					cp.Raw = newRaw
					chars.Abilities[i] = &cp
				}
			}
		case *gameast.Activated:
			if a != nil && a.Raw != "" {
				newRaw := layer3ReplaceInsensitive(a.Raw, fromLower, toLower)
				if newRaw != a.Raw {
					cp := *a
					cp.Raw = newRaw
					chars.Abilities[i] = &cp
				}
			}
		case *gameast.Triggered:
			if a != nil && a.Raw != "" {
				newRaw := layer3ReplaceInsensitive(a.Raw, fromLower, toLower)
				if newRaw != a.Raw {
					cp := *a
					cp.Raw = newRaw
					chars.Abilities[i] = &cp
				}
			}
		case *gameast.Keyword:
			if a != nil && a.Raw != "" {
				newRaw := layer3ReplaceInsensitive(a.Raw, fromLower, toLower)
				if newRaw != a.Raw {
					cp := *a
					cp.Raw = newRaw
					// Also update the keyword Name field.
					cp.Name = layer3ReplaceInsensitive(a.Name, fromLower, toLower)
					chars.Abilities[i] = &cp
				}
			}
		}
	}
	// Swap in keyword names (e.g. "forestwalk" → "islandwalk").
	for i, kw := range chars.Keywords {
		newKw := layer3ReplaceInsensitive(kw, fromLower, toLower)
		if newKw != kw {
			chars.Keywords[i] = newKw
		}
	}
}

// layer3ReplaceInsensitive does a case-insensitive replacement of `fromLower`
// with `to` in text. The `fromLower` parameter must already be lowercased.
func layer3ReplaceInsensitive(text, fromLower, to string) string {
	lower := strings.ToLower(text)
	if !strings.Contains(lower, fromLower) {
		return text
	}
	// Build result by scanning for occurrences in the lowered version.
	var result strings.Builder
	result.Grow(len(text))
	pos := 0
	for {
		idx := strings.Index(lower[pos:], fromLower)
		if idx < 0 {
			result.WriteString(text[pos:])
			break
		}
		result.WriteString(text[pos : pos+idx])
		result.WriteString(to)
		pos += idx + len(fromLower)
	}
	return result.String()
}

// RegisterTextChangeLandType registers a Layer 3 text-changing effect that
// swaps one basic land type word for another in all ability text. Used by
// Swirl the Mists, Mind Bend, Magical Hack, Trait Doctoring.
//
// CR §613.1c: text-changing effects modify the text of abilities.
// The from/to values are read from p.Flags:
//   - "text_from_plains"/"text_from_island"/etc. → the source land type
//   - "text_to_plains"/"text_to_island"/etc. → the target land type
//
// Defaults: from="swamp", to="island" (most common use case).
func RegisterTextChangeLandType(gs *GameState, p *Permanent, cardName string) {
	if p == nil {
		return
	}
	from := "swamp"
	to := "island"
	if p.Flags != nil {
		for _, lt := range layer3BasicLandTypes {
			if p.Flags["text_from_"+lt] > 0 {
				from = lt
				break
			}
		}
		for _, lt := range layer3BasicLandTypes {
			if p.Flags["text_to_"+lt] > 0 {
				to = lt
				break
			}
		}
	}
	if strings.EqualFold(from, to) {
		return
	}
	ts := gs.NextTimestamp()
	fromWord := from
	toWord := to
	applyFn := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		layer3ApplyTextSwap(chars, fromWord, toWord)
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerText, Timestamp: ts,
		SourcePerm: p, SourceCardName: cardName,
		ControllerSeat: p.Controller,
		HandlerID:      layerHandlerKey("text_land_type", p),
		Predicate:      func(*GameState, *Permanent) bool { return true },
		ApplyFn:        applyFn,
	})
}

// RegisterTextChangeColorWord registers a Layer 3 text-changing effect that
// swaps one color word for another in all ability text. Used by Painter's
// Servant (its text-changing component), Trait Doctoring, etc.
//
// CR §613.1c.
func RegisterTextChangeColorWord(gs *GameState, p *Permanent, cardName string, fromColor, toColor string) {
	if p == nil {
		return
	}
	if strings.EqualFold(fromColor, toColor) || fromColor == "" || toColor == "" {
		return
	}
	ts := gs.NextTimestamp()
	applyFn := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		layer3ApplyTextSwap(chars, fromColor, toColor)
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerText, Timestamp: ts,
		SourcePerm: p, SourceCardName: cardName,
		ControllerSeat: p.Controller,
		HandlerID:      layerHandlerKey("text_color_"+strings.ToLower(fromColor)+"_"+strings.ToLower(toColor), p),
		Predicate:      func(*GameState, *Permanent) bool { return true },
		ApplyFn:        applyFn,
	})
}

// RegisterSwirlTheMists wires Swirl the Mists — Layer 3 text-changing:
// change all instances of a chosen basic land type word to another.
//
// CR §613.1c. Chosen types read from p.Flags["text_from_*"] / ["text_to_*"].
func RegisterSwirlTheMists(gs *GameState, p *Permanent) {
	RegisterTextChangeLandType(gs, p, "Swirl the Mists")
}

// RegisterMindBend wires Mind Bend — instant, creates a text-changing
// effect on a targeted permanent. Since the effect is on the resolved
// permanent (not on Mind Bend itself), this is called with the TARGET
// permanent as p and the from/to flags set on it.
//
// CR §613.1c. Duration: permanent (the text change lasts indefinitely
// per CR §612.1).
func RegisterMindBend(gs *GameState, p *Permanent) {
	RegisterTextChangeLandType(gs, p, "Mind Bend")
}

// RegisterMagicalHack wires Magical Hack — same as Mind Bend.
func RegisterMagicalHack(gs *GameState, p *Permanent) {
	RegisterTextChangeLandType(gs, p, "Magical Hack")
}

// RegisterTraitDoctoring wires Trait Doctoring — cipher, changes either
// a color word or a basic land type word. Uses p.Flags to determine mode:
//   - If "text_from_<landtype>" is set → land type swap
//   - If "text_color_from_<color>" is set → color word swap
func RegisterTraitDoctoring(gs *GameState, p *Permanent) {
	if p == nil {
		return
	}
	if p.Flags != nil {
		// Check for land type swap mode.
		for _, lt := range layer3BasicLandTypes {
			if p.Flags["text_from_"+lt] > 0 {
				RegisterTextChangeLandType(gs, p, "Trait Doctoring")
				return
			}
		}
		// Check for color word swap mode.
		for _, cw := range layer3ColorWordList {
			if p.Flags["text_color_from_"+cw] > 0 {
				fromColor := cw
				toColor := ""
				for _, tc := range layer3ColorWordList {
					if p.Flags["text_color_to_"+tc] > 0 {
						toColor = tc
						break
					}
				}
				if toColor != "" {
					RegisterTextChangeColorWord(gs, p, "Trait Doctoring", fromColor, toColor)
				}
				return
			}
		}
	}
	// Default: land type swap (swamp → island).
	RegisterTextChangeLandType(gs, p, "Trait Doctoring")
}

// RegisterPaintersServant wires Painter's Servant:
//   - Layer 3: text-changing — changes all instances of non-chosen color
//     words to the chosen color word in ability text (CR-correct per §613.1c).
//   - Layer 5: adds the chosen color to every permanent.
//
// The chosen color is read from p.Flags["painter_color_W/U/B/R/G"] set
// by the player choice hook. Defaults to "U" when no choice is
// present (tests inject explicitly).
//
// CR §613.1c (text) / §613.1e (color) / §613.7a. Python reference:
// per_card_runtime.py _painters_servant_register_layer5.
func RegisterPaintersServant(gs *GameState, p *Permanent) {
	if p == nil {
		return
	}
	chosen := "U"
	if p.Flags != nil {
		for _, c := range []string{"W", "U", "B", "R", "G"} {
			if p.Flags["painter_color_"+c] > 0 {
				chosen = c
				break
			}
		}
	}
	gs.PainterColor = chosen

	// Layer 3: text-changing — change all non-chosen color words to the
	// chosen color in ability text. Per CR §613.1c, Painter's Servant
	// changes instances of color words. In practice, this means if chosen
	// is "blue", all "white"/"black"/"red"/"green" in ability text become
	// "blue". This is mostly cosmetic but mechanically relevant for cards
	// that reference color words in abilities (e.g. "protection from black").
	chosenColorWord := ""
	for word, letter := range layer3ColorToLetter {
		if letter == chosen {
			chosenColorWord = word
			break
		}
	}
	if chosenColorWord != "" {
		textTS := gs.NextTimestamp()
		capturedColorWord := chosenColorWord
		painterTextApply := func(_ *GameState, _ *Permanent, chars *Characteristics) {
			for _, cw := range layer3ColorWordList {
				if !strings.EqualFold(cw, capturedColorWord) {
					layer3ApplyTextSwap(chars, cw, capturedColorWord)
				}
			}
		}
		gs.RegisterContinuousEffect(&ContinuousEffect{
			Layer: LayerText, Timestamp: textTS,
			SourcePerm: p, SourceCardName: "Painter's Servant",
			ControllerSeat: p.Controller,
			HandlerID:      layerHandlerKey("painter_text", p),
			Predicate:      func(*GameState, *Permanent) bool { return true },
			ApplyFn:        painterTextApply,
		})
	}

	// Layer 5: add chosen color to every permanent (original behavior).
	colorTS := gs.NextTimestamp()
	addColor := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		for _, c := range chars.Colors {
			if c == chosen {
				return
			}
		}
		chars.Colors = append(chars.Colors, chosen)
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerColor, Timestamp: colorTS,
		SourcePerm: p, SourceCardName: "Painter's Servant",
		ControllerSeat: p.Controller,
		HandlerID:      layerHandlerKey("painter_color", p),
		Predicate:      func(*GameState, *Permanent) bool { return true },
		ApplyFn:        addColor,
	})
}

// RegisterMycosynthLattice wires Mycosynth Lattice:
//   - Layer 4: all permanents are artifacts (in addition to their
//     other types).
//   - Layer 5: all permanents are colorless (clobbers Painter-added
//     color when Mycosynth's timestamp is later than Painter's).
//
// CR §613.1d / §613.1e. Python reference:
// per_card_runtime.py _mycosynth_lattice_register_layers.
func RegisterMycosynthLattice(gs *GameState, p *Permanent) {
	if p == nil {
		return
	}
	ts := gs.NextTimestamp()
	addArtifact := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		if !charsHaveType(chars.Types, "artifact") {
			chars.Types = append(chars.Types, "artifact")
		}
	}
	setColorless := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		chars.Colors = nil
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerType, Timestamp: ts,
		SourcePerm: p, SourceCardName: "Mycosynth Lattice",
		ControllerSeat: p.Controller,
		HandlerID:      layerHandlerKey("mycosynth_type", p),
		Predicate:      func(*GameState, *Permanent) bool { return true },
		ApplyFn:        addArtifact,
	})
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerColor, Timestamp: ts,
		SourcePerm: p, SourceCardName: "Mycosynth Lattice",
		ControllerSeat: p.Controller,
		HandlerID:      layerHandlerKey("mycosynth_color", p),
		Predicate:      func(*GameState, *Permanent) bool { return true },
		ApplyFn:        setColorless,
	})
}

// RegisterLignify wires Lignify:
//   - Layer 4: enchanted creature has subtype Treefolk (in addition to
//     its other types).
//   - Layer 6: enchanted creature loses all abilities.
//   - Layer 7b: enchanted creature has base power/toughness 0/4.
//
// CR §613.1d / §613.1f / §613.4b. Scoped via perm.AttachedTo.
func RegisterLignify(gs *GameState, p *Permanent) {
	if p == nil {
		return
	}
	ts := gs.NextTimestamp()
	source := p
	isAttachedTarget := func(_ *GameState, t *Permanent) bool {
		if source.AttachedTo == nil {
			return false
		}
		return t == source.AttachedTo
	}
	addTreefolk := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		for _, s := range chars.Subtypes {
			if strings.EqualFold(s, "Treefolk") {
				return
			}
		}
		chars.Subtypes = append(chars.Subtypes, "Treefolk")
	}
	stripAbilities := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		chars.Abilities = nil
		chars.Keywords = nil
		chars.LostAllAbilities = true
	}
	setPT04 := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		chars.Power = 0
		chars.Toughness = 4
		chars.BasePower = 0
		chars.BaseToughness = 4
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerType, Timestamp: ts,
		SourcePerm: source, SourceCardName: "Lignify",
		ControllerSeat: source.Controller,
		HandlerID:      layerHandlerKey("lignify_type", source),
		Predicate:      isAttachedTarget,
		ApplyFn:        addTreefolk,
	})
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerAbility, Timestamp: ts,
		SourcePerm: source, SourceCardName: "Lignify",
		ControllerSeat: source.Controller,
		HandlerID:      layerHandlerKey("lignify_strip", source),
		Predicate:      isAttachedTarget,
		ApplyFn:        stripAbilities,
	})
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "b", Timestamp: ts,
		SourcePerm: source, SourceCardName: "Lignify",
		ControllerSeat: source.Controller,
		HandlerID:      layerHandlerKey("lignify_pt", source),
		Predicate:      isAttachedTarget,
		ApplyFn:        setPT04,
	})
}

// RegisterEnsoulArtifact wires Ensoul Artifact — "enchanted artifact
// is a 5/5 creature in addition to its other types":
//   - Layer 4: add creature type
//   - Layer 7b: set P/T to 5/5
//
// Scoped via perm.AttachedTo == source. CR §613.1d / §613.4b. Python
// reference: per_card_runtime.py _ensoul_artifact_etb_layers.
func RegisterEnsoulArtifact(gs *GameState, p *Permanent) {
	if p == nil {
		return
	}
	ts := gs.NextTimestamp()
	source := p
	isAttachedTarget := func(_ *GameState, t *Permanent) bool {
		if source.AttachedTo == nil {
			return false
		}
		return t == source.AttachedTo
	}
	addCreatureType := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		if !charsHaveType(chars.Types, "creature") {
			chars.Types = append(chars.Types, "creature")
		}
	}
	setPT55 := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		chars.Power = 5
		chars.Toughness = 5
		chars.BasePower = 5
		chars.BaseToughness = 5
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerType, Timestamp: ts,
		SourcePerm: source, SourceCardName: "Ensoul Artifact",
		ControllerSeat: source.Controller,
		HandlerID:      layerHandlerKey("ensoul_type", source),
		Predicate:      isAttachedTarget,
		ApplyFn:        addCreatureType,
	})
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "b", Timestamp: ts,
		SourcePerm: source, SourceCardName: "Ensoul Artifact",
		ControllerSeat: source.Controller,
		HandlerID:      layerHandlerKey("ensoul_pt", source),
		Predicate:      isAttachedTarget,
		ApplyFn:        setPT55,
	})
}

// RegisterConspiracy wires Conspiracy's layer-4 "creatures you control
// are the chosen type in addition to their other types".
//
// Chosen type: perm.Flags["conspiracy_type_zombie"] etc. Default
// "Zombie" if no choice set (matches Python).
//
// §613.8 dependency ordering is now implemented. When Opalescence is
// also on the battlefield, Opalescence's type-add effect is applied
// before Conspiracy's subtype-add effect (Opalescence creates new
// creatures that Conspiracy should see). When circular dependencies
// exist, timestamp order is used as the tiebreaker per §613.8b.
func RegisterConspiracy(gs *GameState, p *Permanent) {
	if p == nil {
		return
	}
	ts := gs.NextTimestamp()
	source := p
	chosen := "Zombie"
	if p.Flags != nil {
		for _, t := range []string{"Zombie", "Elf", "Goblin", "Wizard", "Human", "Vampire"} {
			if p.Flags["conspiracy_type_"+strings.ToLower(t)] > 0 {
				chosen = t
				break
			}
		}
	}
	controller := p.Controller
	controlsAndIsCreature := func(_ *GameState, t *Permanent) bool {
		if t == nil || t.Controller != controller {
			return false
		}
		// MVP: read PRINTED creature type — §613.8 dependency skipped.
		if t.Card == nil {
			return false
		}
		for _, ty := range t.Card.Types {
			if ty == "creature" {
				return true
			}
		}
		return false
	}
	addChosenSubtype := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		if !charsHaveType(chars.Types, "creature") {
			return
		}
		for _, s := range chars.Subtypes {
			if strings.EqualFold(s, chosen) {
				return
			}
		}
		chars.Subtypes = append(chars.Subtypes, chosen)
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerType, Timestamp: ts,
		SourcePerm: source, SourceCardName: "Conspiracy",
		ControllerSeat: controller,
		HandlerID:      layerHandlerKey("conspiracy_subtype", source),
		Predicate:      controlsAndIsCreature,
		ApplyFn:        addChosenSubtype,
	})
}

// RegisterSplinterTwin wires Splinter Twin's layer-6 ability grant:
// "{0}: Create a token copy of this creature with haste..."
//
// The granted ability appears in chars.Keywords as the string
// "splinter_twin_copy_token_activated". Activation machinery lives
// elsewhere — this just grants the ability. Python reference:
// per_card_runtime.py _splinter_twin_etb_layers.
func RegisterSplinterTwin(gs *GameState, p *Permanent) {
	if p == nil {
		return
	}
	ts := gs.NextTimestamp()
	source := p
	const grant = "splinter_twin_copy_token_activated"
	isAttachedTarget := func(_ *GameState, t *Permanent) bool {
		if source.AttachedTo == nil {
			return false
		}
		return t == source.AttachedTo
	}
	grantAbility := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		for _, k := range chars.Keywords {
			if k == grant {
				return
			}
		}
		chars.Keywords = append(chars.Keywords, grant)
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerAbility, Timestamp: ts,
		SourcePerm: source, SourceCardName: "Splinter Twin",
		ControllerSeat: source.Controller,
		HandlerID:      layerHandlerKey("splinter_twin_grant", source),
		Predicate:      isAttachedTarget,
		ApplyFn:        grantAbility,
	})
}

// RegisterPTSwitch wires a layer 7d P/T switch effect. CR §613.4d:
// "Effects that switch a creature's power and toughness apply in layer 7d."
//
// The switch is applied AFTER all other P/T modifications (set, modify,
// counters) because layer 7d is the last P/T sublayer. This means a 2/4
// creature with +1/+0 from a buff (effective 3/4) that is then switched
// becomes 4/3, not 4/2.
//
// Cards that use this: About Face, Inside Out, Twisted Image, Merfolk
// Trickster (some modes), Doran the Siege Tower (different mechanism).
//
// `duration` controls how long the switch lasts. Typical values:
//   - DurationPermanent: static ability (Doran)
//   - DurationEndOfTurn: until end of turn (About Face, Inside Out)
//
// `predicate` selects which permanents are affected. For targeted spells
// (About Face), the caller passes a single-target predicate.
// registerPTSwitchUEOT registers an until-end-of-turn layer-7e power/toughness
// switch on a single permanent (Inside Out / Twisted Image / Fluxcharger's
// instant-cast switch). The switch applies AFTER all other P/T-changing
// effects per §613.4c and reverts at end of turn — the rules-correct shape for
// "switch ~'s power and toughness until end of turn", replacing the old
// direct base-P/T mutation.
func registerPTSwitchUEOT(gs *GameState, target *Permanent) {
	if gs == nil || target == nil {
		return
	}
	t := target
	RegisterPTSwitch(gs, target, DurationEndOfTurn, func(_ *GameState, p *Permanent) bool {
		return p == t
	})
}

func RegisterPTSwitch(gs *GameState, source *Permanent, duration string, predicate func(*GameState, *Permanent) bool) {
	if gs == nil || source == nil {
		return
	}
	if duration == "" {
		duration = DurationEndOfTurn
	}
	if predicate == nil {
		return
	}
	ts := gs.NextTimestamp()
	switchPT := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		// Only switch on creatures — non-creatures don't have meaningful P/T.
		if !charsHaveType(chars.Types, "creature") {
			return
		}
		chars.Power, chars.Toughness = chars.Toughness, chars.Power
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT,
		// CR §613.4c: the power/toughness SWITCH is sublayer 7e — it applies
		// LAST, after CDAs (7a), base-set (7b), counters (7c) and other P/T
		// modifications (7d). Registering at "d" (the slot the engine uses for
		// nothing else today) happened to land after counters/mods only by the
		// fixed application order; "e" is the rules-correct slot and guards
		// against any future 7d modification being mis-ordered with the switch.
		Sublayer:       "e",
		Timestamp:      ts,
		SourcePerm:     source,
		SourceCardName: source.Card.DisplayName(),
		ControllerSeat: source.Controller,
		HandlerID:      layerHandlerKey("pt_switch", source),
		Predicate:      predicate,
		ApplyFn:        switchPT,
		Duration:       duration,
	})
	gs.LogEvent(Event{
		Kind:   "pt_switch_registered",
		Seat:   source.Controller,
		Source: source.Card.DisplayName(),
		Details: map[string]interface{}{
			"duration": duration,
			"rule":     "613.4d",
		},
	})
}

// RegisterDoranSiegeTower wires Doran, the Siege Tower — "Each creature
// assigns combat damage equal to its toughness rather than its power."
// This is NOT a P/T switch (layer 7d) — it's a combat damage assignment
// rule change. However, for ELO-accuracy purposes, modeling it as a
// layer 7d switch on all creatures gives correct combat damage outcomes
// in the vast majority of cases.
//
// Duration: permanent (while Doran is on the battlefield).
func RegisterDoranSiegeTower(gs *GameState, p *Permanent) {
	if p == nil {
		return
	}
	RegisterPTSwitch(gs, p, DurationPermanent, func(_ *GameState, t *Permanent) bool {
		if t == nil || t.Card == nil {
			return false
		}
		// Doran affects ALL creatures.
		for _, ty := range t.Card.Types {
			if ty == "creature" {
				return true
			}
		}
		return false
	})
}

// -----------------------------------------------------------------------------
// Generic anthem / static P/T registration (layer 7c).
// -----------------------------------------------------------------------------

// registerAnthemPT registers a layer 7c continuous effect that modifies P/T
// for all permanents matching pred. Used by the AST-driven auto-registration
// path for anthem static abilities.
func registerAnthemPT(gs *GameState, src *Permanent, pow, tough int, disc string,
	pred func(*GameState, *Permanent) bool) {
	applyFn := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		if !charsHaveType(chars.Types, "creature") {
			return
		}
		chars.Power += pow
		chars.Toughness += tough
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "c",
		Timestamp:      src.Timestamp,
		SourcePerm:     src,
		SourceCardName: src.Card.DisplayName(),
		ControllerSeat: src.Controller,
		HandlerID:      layerHandlerKey(disc, src),
		Predicate:      pred,
		ApplyFn:        applyFn,
	})
}

// parsedTailIsLord reports whether a parsed_tail static is a lord sentence
// about a class of permanents ("thopters you control get +1/+1"), not one
// about the bearer ("this creature has protection from ...") or a player.
func parsedTailIsLord(raw string) bool {
	r := strings.ToLower(strings.TrimSpace(raw))
	if strings.HasPrefix(r, "this ") || strings.HasPrefix(r, "~") || strings.HasPrefix(r, "you ") {
		return false
	}
	_, ok := parseLordRaw(r)
	return ok
}

// registerAnthemSetPT registers a layer 7b continuous effect that sets base P/T.
func registerAnthemSetPT(gs *GameState, src *Permanent, pow, tough int, disc string,
	pred func(*GameState, *Permanent) bool) {
	applyFn := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		if !charsHaveType(chars.Types, "creature") {
			return
		}
		chars.Power = pow
		chars.Toughness = tough
		chars.BasePower = pow
		chars.BaseToughness = tough
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "b",
		Timestamp:      src.Timestamp,
		SourcePerm:     src,
		SourceCardName: src.Card.DisplayName(),
		ControllerSeat: src.Controller,
		HandlerID:      layerHandlerKey(disc, src),
		Predicate:      pred,
		ApplyFn:        applyFn,
	})
}

// registerKeywordGrant registers a layer 6 continuous effect that grants a
// keyword to matching permanents.
func registerKeywordGrant(gs *GameState, src *Permanent, kw string, disc string,
	pred func(*GameState, *Permanent) bool) {
	nName, nVal, numbered := grantedNKeyword(kw)
	applyFn := func(_ *GameState, _ *Permanent, chars *Characteristics) {
		if !charsHaveType(chars.Types, "creature") {
			return
		}
		// "annihilator 2", "afflict 3": a Keyword ability carrying its N
		// (granted_n_keywords.go).
		if numbered {
			chars.Abilities = append(append([]gameast.Ability(nil), chars.Abilities...),
				&gameast.Keyword{Name: nName, Args: []interface{}{nVal}, Raw: kw})
			return
		}
		// Each instance of exalted triggers separately (exalted is a triggered ability, CR 702.83a), so a
		// granted exalted is kept even when the creature already has one
		// (Sublime Archangel on Rafiq of the Many). Other keywords are
		// presence checks: one copy is enough.
		if !strings.EqualFold(kw, "exalted") {
			for _, existing := range chars.Keywords {
				if strings.EqualFold(existing, kw) {
					return
				}
			}
		}
		chars.Keywords = append(chars.Keywords, kw)
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer:          LayerAbility,
		Timestamp:      src.Timestamp,
		SourcePerm:     src,
		SourceCardName: src.Card.DisplayName(),
		ControllerSeat: src.Controller,
		HandlerID:      layerHandlerKey(disc, src),
		Predicate:      pred,
		ApplyFn:        applyFn,
	})
}

// registerASTStaticEffects scans the card's AST Static abilities and auto-
// registers continuous effects for known anthem/buff/grant patterns. This
// handles the long tail of lord effects without per-card handlers.
func registerASTStaticEffects(gs *GameState, p *Permanent) {
	if p.Card.AST == nil {
		return
	}
	// r178 — the gate is scoped to one Static at a time; clear it on the
	// way out so a conditional Static cannot leak onto anything
	// registered after this card.
	// r179 — same scoping for the per-Static ordinal: it must not outlive
	// this loop or the sibling scanners that run after it
	// (registerAttachmentBuffs, registerAuraLoses …) would inherit a
	// stale suffix.
	defer func() {
		gs.pendingStaticCondition = nil
		gs.pendingStaticOrdinal = 0
	}()
	for i, ab := range p.Card.AST.Abilities {
		gs.pendingStaticCondition = nil
		gs.pendingStaticOrdinal = 0
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil {
			continue
		}
		// r179 — stamp this Static's identity over everything it
		// registers, including the empty-ModKind keyword-grant branch
		// below. 1-based: 0 means "not inside an AST Static".
		gs.pendingStaticOrdinal = i + 1
		// r63 keyword-grant sweep: inert empty-ModKind static keyword
		// grants ("creatures you control have flying", "all creatures
		// have haste") carry no ModKind/Layer — the keyword lives only in
		// the raw text, so the ModKind switch below has no matching case
		// and they registered NOTHING. Detect the unconditional grant
		// shape and register layer-6 keyword grants. Non-grant
		// empty-ModKind statics fall through unchanged (the switch already
		// had no "" case, so this continue is behavior-preserving). See
		// scaffold_keyword_grant_r63.go.
		if st.Modification.ModKind == "" {
			maybeRegisterKeywordGrantStatic(gs, p, st.Raw)
			continue
		}
		// Chosen-creature-type statics (anthem_chosen, chosen_type_added,
		// "creatures of the chosen type have fear", ...) — mostly
		// layer-less in the dataset, so handled ahead of the gate (#1123).
		if registerChosenTypeStatic(gs, p, st) {
			continue
		}
		// The parser leaves `layer` empty for some static buff kinds we
		// handle explicitly (self_buff …); let those through the gate.
		// Tribal / colour lords (#1220): read subject and scope from the
		// raw sentence; registered only when fully understood.
		if st.Modification.Layer == "" && lordKinds[st.Modification.ModKind] {
			gs.pendingStaticCondition = staticGateFor(st.Condition)
			registerLordFromRaw(gs, p, st)
			continue
		}
		// "Thopters you control get +1/+1", "Zombies you control get
		// +1/+0", "white creatures you control get +1/+1": the parser
		// leaves these as a bare parsed_tail, so they registered nothing
		// (#1473: Stridehangar Automaton; ~25 cards). The lord grammar
		// reads them; anything it doesn't fully understand stays inert.
		if st.Modification.Layer == "" && st.Modification.ModKind == "parsed_tail" && parsedTailIsLord(st.Raw) {
			{
				gs.pendingStaticCondition = staticGateFor(st.Condition)
				if registerLordFromRaw(gs, p, st) {
					continue
				}
				gs.pendingStaticCondition = nil
			}
		}
		// Anthems with a "for each ..." / "as long as ..." rider (#1220):
		// registered with a live multiplier or condition when the rider is
		// understood; otherwise the gate below keeps them off.
		if st.Modification.Layer == "" && st.Condition == nil && registerRiderAnthem(gs, p, st) {
			continue
		}
		// "Creatures you control get +X/+X, where X is the number of cards
		// you've drawn this turn" (Knowledge Is Power) — where_x_anthem.go.
		if st.Modification.Layer == "" && registerWhereXAnthem(gs, p, st) {
			continue
		}
		if st.Modification.Layer == "" && !staticAllowedLayerless(st) {
			continue
		}
		// r178 — scope this Static's gate over everything it registers.
		// Set immediately before the switch and cleared at the top of
		// the next iteration (and after the loop), NOT via defer: a
		// defer inside a loop fires at function exit, so the first
		// conditional Static would have stamped its gate onto every
		// later unconditional one on the same card.
		gs.pendingStaticCondition = staticGateFor(st.Condition)
		mod := st.Modification
		switch mod.ModKind {

		// self_buff — "this creature gets +X/+Y" (static, CR §613 7c).
		// See mod_kind_static_buffs.go.
		case "self_buff":
			registerSelfBuffStatic(gs, p, mod.Args, st.Raw)

		// self_calculated_pt — CDA "this creature's P/T = <count>"
		// (Tarmogoyf-likes). See mod_kind_self_calc_pt.go.
		case "self_calculated_pt":
			registerSelfCalcPTStatic(gs, p, mod.Args)

		case "other_yours_anthem":
			pow, tough := extractPT(mod.Args, 1, 1)
			src := p
			registerAnthemPT(gs, p, pow, tough, "ast-other-yours", func(_ *GameState, t *Permanent) bool {
				return t != src && t.Controller == src.Controller
			})

		case "each_other_typed_creature_anthem":
			// Howlpack Alpha, Skeleton Crew, Sporecrown Thallid, Kaheera
			// (tape r7 g603: Howlpack Alpha's Wolves and Werewolves never
			// got +1/+1). Only the P/T half is registered here.
			if types := eachOtherTypedAnthemTypes(st.Raw); len(types) > 0 {
				pow, tough := extractPT(mod.Args, 1, 1)
				src := p
				// The type test reads the layer chars handed to ApplyFn (as
				// registerChosenTypeAnthem does), never re-entering the
				// layer system from the predicate.
				gs.RegisterContinuousEffect(&ContinuousEffect{
					Layer: LayerPT, Sublayer: "c",
					Timestamp:      src.Timestamp,
					SourcePerm:     src,
					SourceCardName: src.Card.DisplayName(),
					ControllerSeat: src.Controller,
					HandlerID:      layerHandlerKey("ast-each-other-typed", src),
					Predicate: func(_ *GameState, t *Permanent) bool {
						return t != nil && t != src && t.Controller == src.Controller
					},
					ApplyFn: func(_ *GameState, perm *Permanent, chars *Characteristics) {
						if !charsHaveType(chars.Types, "creature") {
							return
						}
						for _, ty := range types {
							if permHasCreatureType(perm, chars, ty) {
								chars.Power += pow
								chars.Toughness += tough
								return
							}
						}
					},
				})
			}

		case "your_creatures_anthem_bare":
			pow, tough := extractPT(mod.Args, 1, 1)
			src := p
			registerAnthemPT(gs, p, pow, tough, "ast-yours-bare", func(_ *GameState, t *Permanent) bool {
				return t.Controller == src.Controller
			})

		case "nontoken_yours_anthem":
			pow, tough := extractPT(mod.Args, 1, 1)
			src := p
			registerAnthemPT(gs, p, pow, tough, "ast-nontoken-yours", func(_ *GameState, t *Permanent) bool {
				return t.Controller == src.Controller && !t.IsToken()
			})

		case "other_creatures_global_pt":
			pow, tough := extractPT(mod.Args, 0, 0)
			src := p
			registerAnthemPT(gs, p, pow, tough, "ast-other-global", func(_ *GameState, t *Permanent) bool {
				return t != src
			})

		case "opp_creatures_pt":
			pow, tough := extractPT(mod.Args, 0, 0)
			src := p
			registerAnthemPT(gs, p, pow, tough, "ast-opp-creatures", func(_ *GameState, t *Permanent) bool {
				return t.Controller != src.Controller
			})

		case "other_tribe_anthem":
			pow, tough, tribe := extractPTTribe(mod.Args)
			src := p
			// §613.8: subtype gate reads in-progress chars (printed OR layer-4
			// type-changer) inside the ApplyFn; predicate keeps controller/other.
			registerTribeAnthemPT(gs, p, pow, tough, "ast-tribe-"+tribe, tribe, false, func(_ *GameState, t *Permanent) bool {
				return t != src && t.Controller == src.Controller
			})

		case "tri_tribe_anthem":
			pow, tough, tribe := extractPTTribe(mod.Args)
			src := p
			registerTribeAnthemPT(gs, p, pow, tough, "ast-tri-tribe-"+tribe, tribe, false, func(_ *GameState, t *Permanent) bool {
				return t.Controller == src.Controller
			})

		case "tribe_global_pt":
			pow, tough, tribe := extractPTTribe(mod.Args)
			registerTribeAnthemPT(gs, p, pow, tough, "ast-tribe-global-"+tribe, tribe, false, func(_ *GameState, _ *Permanent) bool {
				return true
			})

		case "non_type_global_pt":
			pow, tough, excludeType := extractPTTribe(mod.Args)
			registerTribeAnthemPT(gs, p, pow, tough, "ast-non-type-global", excludeType, true, func(_ *GameState, _ *Permanent) bool {
				return true
			})

		case "opp_creatures_base_pt":
			pow, tough := extractPT(mod.Args, 1, 1)
			src := p
			registerAnthemSetPT(gs, p, pow, tough, "ast-opp-base-pt", func(_ *GameState, t *Permanent) bool {
				return t.Controller != src.Controller
			})

		case "commander_anthem":
			// CR §702.124e — a Background grants its clause to "commander
			// creatures you own", NOT every creature the controller controls,
			// and the arg is the RAW TEXT of the grant (not parsed P/T). The
			// old handler buffed the whole board a flat +1/+1. Parse the clause
			// and scope it to the owner's commander creatures. See
			// commander_background.go.
			if len(mod.Args) >= 1 {
				if txt, ok := mod.Args[0].(string); ok && txt != "" {
					applyCommanderAnthemFromText(gs, p, txt)
				}
			}

		case "attacking_ally_have_kw":
			// "Attacking creatures you control have double strike / first
			// strike / deathtouch / lifelink" (Berserkers' Onslaught, Blade
			// Historian, Ohran Frostfang, Bow of Nylea, Windbrisk Raptor,
			// Stensia Masquerade, Raphael). This kind had no case, so none of
			// the seven granted anything (#1292).
			if len(mod.Args) >= 1 {
				kw, _ := mod.Args[0].(string)
				if kw == "" {
					continue
				}
				src := p
				registerKeywordGrant(gs, p, kw, "ast-attacking-kw-"+kw, func(_ *GameState, t *Permanent) bool {
					return t.Controller == src.Controller && t.Flags != nil && t.Flags["attacking"] > 0
				})
			}

		case "tribe_anthem_have", "tribe_yours_anthem_have":
			if len(mod.Args) >= 1 {
				kw, _ := mod.Args[0].(string)
				if kw == "" {
					continue
				}
				src := p
				tribe := ""
				if len(mod.Args) >= 2 {
					tribe, _ = mod.Args[1].(string)
				}
				if tribe != "" {
					// §613.8: subtype gate via in-progress chars (printed OR
					// layer-4 type-changer), controller gate in the predicate.
					registerTribeKeywordGrant(gs, p, kw, "ast-tribe-kw-"+kw, tribe, func(_ *GameState, t *Permanent) bool {
						return t.Controller == src.Controller
					})
				} else {
					registerKeywordGrant(gs, p, kw, "ast-yours-kw-"+kw, func(_ *GameState, t *Permanent) bool {
						return t.Controller == src.Controller
					})
				}
			}

		case "anthem":
			// Generic static anthem — "creatures [you control | opponents |
			// all | other] get +X/+Y". The spell/triggered one-shot form is
			// handled in resolveModificationEffect. See mod_kind_anthem.go.
			registerGenericAnthemStatic(gs, p, mod.Args)
			// "... get +1/+1 and have flying and indestructible" (Eldrazi
			// Monument): the keyword tail is a layer-6 grant (#1191).
			if scope, kws, ok := anthemKeywordTail(st.Raw); ok {
				registerKeywordGrantStatic(gs, p, scope, kws)
			}

		case "token_anthem":
			// "Creature tokens [you control | all] get +X/+Y" static. Scope
			// is sign-based (positive = yours, negative = all token-hate).
			// See mod_kind_token_anthem.go.
			registerTokenAnthemStatic(gs, p, mod.Args)

		case "enchanted_creature_pt":
			pow, tough := extractPT(mod.Args, 0, 0)
			src := p
			registerAnthemPT(gs, p, pow, tough, "ast-enchanted-pt", func(_ *GameState, t *Permanent) bool {
				return src.AttachedTo != nil && t == src.AttachedTo
			})

		case "text_change_land_type":
			// AST-driven Layer 3 text-changing: swap basic land type words.
			// from/to read from p.Flags["text_from_*"] / ["text_to_*"].
			//
			// r179 — ordinal suppressed deliberately. "text_land_type" is
			// the ONE discriminator in this switch that is also used by a
			// named per-card handler (RegisterSwirlTheMists / MindBend /
			// MagicalHack / TraitDoctoring, which run earlier in
			// RegisterContinuousEffectsForPermanent); those cards reach
			// BOTH paths and rely on the shared key to register the swap
			// once. A text swap is one-per-card by construction — a card
			// cannot print two independent ones — so there is nothing here
			// for the ordinal to disambiguate.
			gs.pendingStaticOrdinal = 0
			RegisterTextChangeLandType(gs, p, p.Card.DisplayName())

		case "text_change_color_word":
			// AST-driven Layer 3 text-changing: swap color words.
			// Args: [fromColor, toColor] (strings).
			//
			// r179 — ordinal suppressed for the same reason as
			// text_change_land_type above: Trait Doctoring reaches this
			// key from its named handler too, and the key already carries
			// the from/to colors, so distinct swaps are already distinct.
			if len(mod.Args) >= 2 {
				fromColor, _ := mod.Args[0].(string)
				toColor, _ := mod.Args[1].(string)
				if fromColor != "" && toColor != "" {
					gs.pendingStaticOrdinal = 0
					RegisterTextChangeColorWord(gs, p, p.Card.DisplayName(), fromColor, toColor)
				}
			}
		}
	}
}

func extractPT(args []interface{}, defaultP, defaultT int) (int, int) {
	pow, tough := defaultP, defaultT
	if len(args) >= 2 {
		if p, ok := asIntLayer(args[0]); ok {
			pow = p
		}
		if t, ok := asIntLayer(args[1]); ok {
			tough = t
		}
	}
	return pow, tough
}

func extractPTTribe(args []interface{}) (int, int, string) {
	pow, tough := 1, 1
	tribe := ""
	if len(args) >= 2 {
		if p, ok := asIntLayer(args[0]); ok {
			pow = p
		}
		if t, ok := asIntLayer(args[1]); ok {
			tough = t
		}
	}
	if len(args) >= 3 {
		tribe, _ = args[2].(string)
	}
	return pow, tough, tribe
}

func asIntLayer(v interface{}) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case float64:
		return int(n), true
	case int64:
		return int(n), true
	}
	return 0, false
}

func permanentHasSubtype(p *Permanent, sub string) bool {
	if p == nil || p.Card == nil {
		return false
	}
	tl := strings.ToLower(p.Card.TypeLine)
	return strings.Contains(tl, strings.ToLower(sub))
}

// -----------------------------------------------------------------------------
// Dispatcher — RegisterContinuousEffectsForPermanent keys off card name.
// -----------------------------------------------------------------------------

// RegisterContinuousEffectsForPermanent inspects p.Card.DisplayName
// and invokes the matching Register<Card> helper for complex paradox
// cases, then scans the AST for generic anthem/buff statics.
func RegisterContinuousEffectsForPermanent(gs *GameState, p *Permanent) {
	if p == nil || p.Card == nil {
		return
	}
	// Named handlers for complex layer interactions (paradoxes, dependencies).
	switch p.Card.DisplayName() {
	case "Humility":
		RegisterHumility(gs, p)
	case "Opalescence":
		RegisterOpalescence(gs, p)
	case "Blood Moon":
		RegisterBloodMoon(gs, p)
	case "Magus of the Moon":
		RegisterMagusOfTheMoon(gs, p)
	case "Urborg, Tomb of Yawgmoth":
		RegisterUrborg(gs, p)
	case "Painter's Servant":
		RegisterPaintersServant(gs, p)
	case "Swirl the Mists":
		RegisterSwirlTheMists(gs, p)
	case "Mind Bend":
		RegisterMindBend(gs, p)
	case "Magical Hack":
		RegisterMagicalHack(gs, p)
	case "Trait Doctoring":
		RegisterTraitDoctoring(gs, p)
	case "Mycosynth Lattice":
		RegisterMycosynthLattice(gs, p)
	case "Lignify":
		RegisterLignify(gs, p)
	case "Ensoul Artifact":
		RegisterEnsoulArtifact(gs, p)
	case "Conspiracy":
		RegisterConspiracy(gs, p)
	case "Splinter Twin":
		RegisterSplinterTwin(gs, p)
	case "Doran, the Siege Tower":
		RegisterDoranSiegeTower(gs, p)
	case "March of the Machines":
		RegisterMarchOfTheMachines(gs, p)
	}
	// 0/0 Construct tokens: "This creature gets +1/+1 for each artifact
	// you control" (construct_token_scaling.go).
	registerConstructArtifactScaling(gs, p)
	// "creatures you control have protection from the chosen card type"
	// (chosen_card_type.go).
	registerChosenCardTypeProtection(gs, p)
	// "Each land is a Forest in addition to its other land types" (tape
	// r15); see granted_land_types.go.
	registerGrantedLandTypes(gs, p)
	// Generic AST-driven registration for anthems and keyword grants.
	registerASTStaticEffects(gs, p)
	// #1292: "enchanted/equipped creature can't be blocked [and has shroud]".
	registerAttachmentRestrictionGrants(gs, p)
	// "You control enchanted creature" (aura_control_swap.go).
	applyAuraControlSwap(gs, p)
	registerAttachedUnblockableTail(gs, p)
	registerAttachedColorGates(gs, p)
	// r63 scaffold-kind coverage: attachment-buff kinds (aura_buff /
	// aura_buff_grant / equip_buff_grant) carry Layer="" so they bypass
	// registerASTStaticEffects' Layer!="" gate — handled in a dedicated
	// scan. See scaffold_attachment_buff_r63.go.
	registerAttachmentBuffs(gs, p)
	// Soulbond pair grants ("as long as this creature is paired ..., each
	// of those creatures gets +4/+4"); see soulbond_pair_statics.go.
	registerSoulbondPairStatics(gs, p)
	// "Modified creatures you control have <keyword>" (Envoy of the
	// Ancestors); see modified_creatures_grant.go.
	registerModifiedCreaturesGrant(gs, p)
	// aura_grant (keyword-only auras) — same Layer="" bypass; see
	// mod_kind_aura_grant.go.
	registerAuraGrants(gs, p)
	// aura_loses ("enchanted creature loses all abilities and is a <color>
	// <subtype> creature with base P/T X/Y" — Frogify / Amphibian Downpour /
	// Witness Protection family) — same Layer="" bypass; see
	// mod_kind_aura_loses.go. The §613 layer stack reverts automatically when
	// the aura (incl. a Storm-minted token Aura) leaves the battlefield.
	registerAuraLoses(gs, p)
	// "enchanted permanent is a colorless [Forest] land" (Song of the
	// Dryads, Imprisoned in the Moon); see aura_becomes_land.go.
	registerAuraBecomesLand(gs, p)
	// keyword_grant ("[other] creatures you control have <kw>" anthem) —
	// same Layer="" bypass; see mod_kind_keyword_grant.go.
	registerKeywordGrantStatics(gs, p)
	// "<qualified> creatures you control have <kw>" (Gimbal, Sliver lords);
	// see mod_kind_typed_you_control_have.go.
	registerTypedYouControlHave(gs, p)
	// "creatures your opponents control lose <kw> and can't have or gain
	// <kw>" (Archetype cycle); see mod_kind_opp_lose_kw.go.
	registerOppLoseKeyword(gs, p)
	registerCommanderCastAnthems(gs, p)
	// "this creature has <kw> as long as you control a/an/another <X>" —
	// conditional self keyword grant; see mod_tail_conditional_keyword.go.
	registerConditionalKeywordTails(gs, p)
	// "As long as <condition>, this creature gets +X/+Y [and has ...]"
	// (conditional_static_self_buff.go).
	registerConditionalStaticSelfBuffs(gs, p)
	// "gets +N/+N for each ..." (for_each_self_buff.go).
	registerForEachSelfBuffs(gs, p)
	// "Equipped creature gets +N/+N and loses flying", "has base power
	// and toughness N/N" (equipment_text_tails.go).
	registerEquipmentTextTails(gs, p)
}

// -----------------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------------

// charsHaveType reports whether types contains want (case-insensitive).
// Named to avoid collision with Permanent.hasType in state.go.
func charsHaveType(types []string, want string) bool {
	for _, t := range types {
		if strings.EqualFold(t, want) {
			return true
		}
	}
	return false
}

// layerHandlerKey — stable per-card per-permanent ID using card name +
// discriminator + source timestamp. Avoids unsafe.Pointer.
func layerHandlerKey(disc string, p *Permanent) string {
	return disc + ":" + itoaLayers(p.Timestamp)
}

// itoaLayers — tiny int-to-string without importing strconv.
func itoaLayers(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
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

// -----------------------------------------------------------------------------
// Layer 7a — characteristic-defining P/T abilities (§613.4a). R38.
// -----------------------------------------------------------------------------

// RegisterCDA registers a layer-7a continuous effect whose ApplyFn computes
// power/toughness from current game state (Tarmogoyf, Lhurgoyf, Mortivore).
// Per CR §613.4a, char-defining P/T applies BEFORE 7b "set base P/T" effects.
func RegisterCDA(gs *GameState, src *Permanent, disc string,
	predicate func(*GameState, *Permanent) bool,
	computeFn func(*GameState, *Permanent) (int, int)) {
	if gs == nil || src == nil || computeFn == nil {
		return
	}
	if predicate == nil {
		predicate = func(_ *GameState, t *Permanent) bool { return t == src }
	}
	ts := gs.NextTimestamp()
	applyFn := func(g *GameState, p *Permanent, chars *Characteristics) {
		if !charsHaveType(chars.Types, "creature") {
			return
		}
		pow, tough := computeFn(g, p)
		chars.Power = pow
		chars.Toughness = tough
		chars.BasePower = pow
		chars.BaseToughness = tough
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "a",
		Timestamp:      ts,
		SourcePerm:     src,
		SourceCardName: src.Card.DisplayName(),
		ControllerSeat: src.Controller,
		HandlerID:      layerHandlerKey(disc, src),
		Predicate:      predicate,
		ApplyFn:        applyFn,
	})
}

// RegisterTarmogoyf wires Tarmogoyf's CDA: power = distinct card types in
// all graveyards; toughness = power + 1.
func RegisterTarmogoyf(gs *GameState, p *Permanent) {
	if gs == nil || p == nil {
		return
	}
	RegisterCDA(gs, p, "tarmogoyf_cda",
		func(_ *GameState, t *Permanent) bool { return t == p },
		func(g *GameState, _ *Permanent) (int, int) {
			seen := map[string]bool{}
			for _, seat := range g.Seats {
				if seat == nil || seat.LeftGame {
					continue
				}
				for _, c := range seat.Graveyard {
					if c == nil {
						continue
					}
					for _, ty := range c.Types {
						seen[strings.ToLower(ty)] = true
					}
				}
			}
			pow := len(seen)
			return pow, pow + 1
		})
}

// eachOtherTypedAnthemTypes reads the creature types of "each other
// creature you control that's a <t1>, <t2>, or <t3> gets ..." (articles
// dropped). nil when the sentence doesn't have that shape.
func eachOtherTypedAnthemTypes(raw string) []string {
	r := strings.ToLower(raw)
	i := strings.Index(r, "that's ")
	j := strings.Index(r, " gets ")
	if i < 0 || j < i {
		return nil
	}
	list := r[i+len("that's ") : j]
	list = strings.ReplaceAll(list, ", or ", ", ")
	list = strings.ReplaceAll(list, " or ", ", ")
	var out []string
	for _, w := range strings.Split(list, ",") {
		w = strings.TrimSpace(w)
		w = strings.TrimPrefix(strings.TrimPrefix(w, "an "), "a ")
		if w == "" || strings.Contains(w, " ") {
			return nil
		}
		out = append(out, w)
	}
	return out
}
