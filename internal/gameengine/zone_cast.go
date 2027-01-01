package gameengine

// Wave 2 — Cast-from-other-zones primitive.
//
// Comp-rules citations:
//
//   §702.34 — Flashback — "You may cast — "You may cast this card from your graveyard
//              for its flashback cost. Then exile it." If a spell with
//              flashback would be put into the graveyard or any other
//              zone from the stack, exile it instead.
//   §702.138   Escape — "You may cast this card from your graveyard by
//              paying [escape cost] and exiling [N] other cards from
//              your graveyard." If the spell would be put into the
//              graveyard from the stack, exile it instead (same as
//              flashback).
//   §702.35    Madness — (future, not in this pass)
//   rule 601.2    Static: "you may cast this card from exile"
//              (Misthollow Griffin, Squee the Immortal, Torrent
//              Elemental).
//   §601.3e    Playing from top of library (Bolas's Citadel, Future
//              Sight) — "you may play the top card of your library."
//
// This file provides:
//
//   - ZoneCastPermission struct
//   - CanCastFromZone check
//   - CastFromZone entry point (removes card from zone, pushes to stack)
//   - RegisterFlashback / RegisterEscape helpers
//   - Post-resolution exile logic (called from ResolveStackTop)
//
// Zone cast integrates with CostPaymentResult and the CostMeta field
// on StackItem to drive post-resolution zone routing.

import (
	"strings"
)

// ---------------------------------------------------------------------------
// Zone constants
// ---------------------------------------------------------------------------

const (
	ZoneHand        = "hand"
	ZoneGraveyard   = "graveyard"
	ZoneExile       = "exile"
	ZoneLibrary     = "library"
	ZoneCommandZone = "command_zone"
)

// drannithRestrictsZoneCast returns true if an opponent of `castingSeat`
// has a Drannith Magistrate on the battlefield, preventing zone casts.
// This is the engine-side consumer of the per_card flag — we check
// gs.Flags directly to avoid importing per_card (which would create a
// cycle). The flag key format matches drannith_magistrate.go's ETB hook.
func drannithRestrictsZoneCast(gs *GameState, castingSeat int) bool {
	if gs == nil || gs.Flags == nil {
		return false
	}
	for i := range gs.Seats {
		if i == castingSeat {
			continue
		}
		if gs.Flags["drannith_active_seat_"+itoa(i)] > 0 {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// ZoneCastPermission — describes a card's ability to be cast from a
// non-hand zone.
// ---------------------------------------------------------------------------

// ZoneCastPermission describes a card's ability to be cast from a
// specific zone. Cards can have multiple permissions (e.g. Flashback
// from graveyard AND a static exile-cast permission).
type ZoneCastPermission struct {
	// Zone is the zone this permission allows casting from.
	Zone string

	// Keyword is the rules keyword granting this permission ("flashback",
	// "escape", "static_exile_cast", "library_cast").
	Keyword string

	// ManaCost is the mana cost to pay when casting from this zone.
	// -1 means "use the card's normal mana cost" (Misthollow Griffin).
	ManaCost int

	// AdditionalCosts are extra costs beyond mana (escape exiles N cards).
	AdditionalCosts []*AdditionalCost

	// LifeCostInsteadOfMana: if > 0, pay this much life instead of mana
	// (Bolas's Citadel).
	LifeCostInsteadOfMana int

	// ExileOnResolve: if true, the spell is exiled instead of going to
	// the graveyard after resolution. True for flashback and escape.
	ExileOnResolve bool

	// RequireController: if >= 0, only this seat may use this permission.
	// -1 means any player (typically the card's owner).
	RequireController int

	// SourceName is the card/permanent granting this permission (e.g.
	// "Underworld Breach" grants escape to graveyard instants/sorceries).
	SourceName string

	// Duration controls when this permission expires. Values:
	//   "until_end_of_turn"      — Light Up the Stage, Prosper, most impulse draw
	//   "until_end_of_next_turn" — Laelia, Faldorn
	//   "while_source_on_bf"     — Knowledge Pool, Gonti Lord of Luxury
	//   ""                       — permanent (Misthollow Griffin, flashback, escape)
	Duration string

	// GrantTurn is the turn number when this permission was created.
	// Used by cleanup to expire "until_end_of_turn" and "until_end_of_next_turn".
	GrantTurn int

	// SourceTimestamp is the Permanent.Timestamp of the source that granted
	// this permission. Used to expire "while_source_on_bf" grants when the
	// source leaves the battlefield.
	SourceTimestamp int

	// AbilityInstanceID is the InstanceID of the AbilityInstance that
	// granted this permission (Phase 3, docs/instanceid-system-v2-r60.md
	// §4.2 + §7). For CastGrant-shape effects (Etali's attack trigger,
	// Mind's Desire, Bolas's Citadel's static), the grant's lifetime is
	// bound to the AbilityInstance per CR rule 113.1c — the ability lives
	// independently of the source Permanent on the stack. When the
	// AbilityInstance resolves and the cast window closes, callers
	// invoke ExpireGrantsForAbilityInstance to reclaim the grants.
	// Empty for grants that don't trace to a discrete AbilityInstance
	// (legacy paths, while_source_on_bf statics with no ability mint).
	AbilityInstanceID string

	// LinkageKind tags how this grant should be interpreted by the
	// Phase 4 ExileLinkageIntegrity invariant. Mirrors the Permanent-
	// side enum: CastGrant for cast-window grants whose exiled cards
	// stay exiled; PermanentExile for no-return effects. LinkageNone
	// for grants that pre-date Phase 3 (legacy compatibility).
	LinkageKind LinkageKind

	// SpendAnyColor: if true, the caster may spend mana as though it were
	// any color to pay for this spell (CR §106.11 — Gonti, Fallen Shinobi,
	// Sen Triplets, Hostage Taker).
	SpendAnyColor bool

	// OncePerTurnPerSource: if true, only one spell may be cast through
	// permissions sharing this SourceTimestamp per turn (Kess, Maestros
	// Ascendancy, Karador, Lurrus, Gisa & Geralf, ...). The usage flag
	// lives on the source Permanent (gated by SourceTimestamp). CR §605
	// is not directly applicable — this is the "once during each of your
	// turns, you may cast" idiom which restricts the casting permission
	// itself, not the activated ability count.
	OncePerTurnPerSource bool
}

// permanentFlagKey is the slot on Permanent.Flags used to track that the
// once-per-turn cast permission has already been consumed this turn.
// Stored as the turn number it was used; 0 means "not used this turn".
const permanentOncePerTurnCastFlag = "zone_cast_once_per_turn_used"

// ---------------------------------------------------------------------------
// CanCastFromZone — check if a card can be cast from a given zone.
// ---------------------------------------------------------------------------

// CanCastFromZone returns the first applicable ZoneCastPermission for
// casting `card` from `zone` by `seatIdx`, or nil if not allowed.
//
// The caller provides a list of permissions (from per-card registration
// or from a global grants scan like Underworld Breach). This function
// checks zone match, controller match, and mana/cost affordability.
func CanCastFromZone(gs *GameState, seatIdx int, card *Card, zone string, perms []*ZoneCastPermission) *ZoneCastPermission {
	if gs == nil || card == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return nil
	}
	seat := gs.Seats[seatIdx]
	zLower := strings.ToLower(zone)

	for _, p := range perms {
		if p == nil {
			continue
		}
		if strings.ToLower(p.Zone) != zLower {
			continue
		}
		// Controller check.
		if p.RequireController >= 0 && p.RequireController != seatIdx {
			continue
		}
		// Mana affordability.
		manaCost := p.ManaCost
		if manaCost < 0 {
			manaCost = manaCostOf(card)
		}
		if p.LifeCostInsteadOfMana > 0 {
			// Bolas's Citadel: pay life instead of mana.
			if seat.Life <= p.LifeCostInsteadOfMana {
				continue
			}
		} else if seat.ManaPool < manaCost {
			continue
		}
		// Additional cost affordability.
		affordable := true
		for _, add := range p.AdditionalCosts {
			if !CanPayAdditionalCost(gs, seatIdx, add) {
				affordable = false
				break
			}
		}
		if !affordable {
			continue
		}
		// Once-per-turn-per-source budget (Kess, Maestros, Karador, ...).
		if oncePerTurnConsumed(gs, p) {
			continue
		}
		return p
	}
	return nil
}

// ---------------------------------------------------------------------------
// CastFromZone — cast a spell from a non-hand zone.
// ---------------------------------------------------------------------------

// CastFromZone casts a spell from the specified zone using the given
// ZoneCastPermission. The card is removed from its source zone, costs
// are paid, and it is pushed onto the stack.
//
// The CastZone field on the resulting StackItem is set so that
// ResolveStackTop knows to exile (flashback/escape) or apply other
// post-resolution zone routing.
//
// Returns (CostPaymentResult, error).
func CastFromZone(
	gs *GameState,
	seatIdx int,
	card *Card,
	zone string,
	perm *ZoneCastPermission,
	targets []Target,
) (*CostPaymentResult, error) {
	if gs == nil {
		return nil, &CastError{Reason: "nil game"}
	}
	if seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return nil, &CastError{Reason: "invalid seat"}
	}
	if card == nil {
		return nil, &CastError{Reason: "nil card"}
	}
	if perm == nil {
		return nil, &CastError{Reason: "no zone_cast_permission"}
	}
	// The card is in no zone between leaving its zone and the stack push
	// (instanceid_sweep_hold.go).
	beginSweepHold(gs)
	defer endSweepHold(gs)
	// A seat-bound permission ("you may cast that card") is usable only by
	// that seat. CanCastFromZone already refused other seats; the cast path
	// itself did not, so the stolen card's owner could cast it from their
	// own exile on the thief's grant.
	if perm.RequireController >= 0 && perm.RequireController != seatIdx {
		return nil, &CastError{Reason: "permission_belongs_to_another_seat"}
	}
	// Reject up-front when the once-per-turn budget on the granting
	// permanent is already spent this turn. We re-check inside the
	// payment block so the gate is honored even when callers bypass
	// CanCastFromZone (e.g. invariant tests).
	if oncePerTurnConsumed(gs, perm) {
		return nil, &CastError{Reason: "once_per_turn_consumed"}
	}
	seat := gs.Seats[seatIdx]

	// Timing checks.
	if SplitSecondActive(gs) {
		return nil, &CastError{Reason: "split_second"}
	}
	if len(gs.Stack) > 0 && OppRestrictsDefenderToSorcerySpeed(gs, seatIdx) {
		return nil, &CastError{Reason: "sorcery_speed_restriction"}
	}
	if err := spellCapError(gs, seatIdx, card); err != nil {
		return nil, err
	}

	// CR §601.2c target legality at announcement (mirrors CastSpell). See
	// ValidateTargetsAtAnnouncement for the §115.2 / §702.11 / §702.16 /
	// §702.18 contract this enforces.
	targets, targetErr := planRequiredPlayerSpellTargets(gs, seatIdx, card, targets)
	if targetErr != nil {
		return nil, targetErr
	}
	// "Counter target spell" needs a spell to target (counter_cast_gate.go).
	if counterBodyNeedsSpell(collectSpellEffect(card)) && !stackHasCounterableSpell(gs) {
		return nil, &CastError{Reason: "no_legal_target"}
	}
	eff, targets, targetErr := prepareSupportedSpellAnnouncement(gs, seatIdx, collectSpellEffect(card), targets)
	if targetErr != nil {
		return nil, targetErr
	}
	if len(targets) > 0 {
		if err := ValidateTargetsAtAnnouncement(gs, seatIdx, card, targets, nil); err != nil {
			return nil, err
		}
	}
	// A spell with a required target can't be cast from exile or a
	// graveyard either when nothing is a legal target (CR 601.2c, as in
	// CastSpell): Emerge Unscathed was rebound-cast with no creature to
	// target (tape r17 g1602 #68).
	if len(targets) == 0 && !HasOverload(card) && !requiredCastTargetsExist(gs, seatIdx, card, eff) {
		return nil, &CastError{Reason: "no_legal_target"}
	}

	// Wave 3b: Drannith Magistrate — opponents can't cast spells from
	// anywhere other than their hands. This applies to ALL non-hand zone
	// casts (graveyard, exile, library, command zone). Check by scanning
	// for the drannith flag on opposing seats. CR §601.2a legality check.
	if zone != ZoneHand {
		if drannithRestrictsZoneCast(gs, seatIdx) {
			gs.LogEvent(Event{
				Kind:   "cast_suppressed",
				Seat:   seatIdx,
				Source: card.DisplayName(),
				Details: map[string]interface{}{
					"reason": "drannith_magistrate",
					"zone":   zone,
					"rule":   "601.2a",
				},
			})
			return nil, &CastError{Reason: "drannith_magistrate"}
		}
	}

	// Remove from source zone. §601.2a. A card another player owns that
	// this seat may cast under a grant ("you may cast that card for as
	// long as it remains exiled": Hostage Taker, Rev, Praetor's Grasp,
	// Thief of Sanity) sits in its OWNER's zone, not the caster's; without
	// this fallback every such grant was uncastable ("not_in_zone").
	srcSeat := seat
	if !removeFromZone(seat, card, zone) {
		owner := card.Owner
		if owner == seatIdx || owner < 0 || owner >= len(gs.Seats) || gs.Seats[owner] == nil ||
			GetZoneCastGrant(gs, card) == nil || !removeFromZone(gs.Seats[owner], card, zone) {
			return nil, &CastError{Reason: "not_in_zone"}
		}
		srcSeat = gs.Seats[owner]
	}

	// CR 601.2f/601.2h — a printed mandatory additional cost ("As an
	// additional cost to cast this spell, sacrifice an artifact or
	// creature") is paid on every cast, a free one from exile included
	// (tape r7 g605: Rashmi's free Deadly Dispute sacrificed nothing).
	// Mirrors CastSpell.
	if !CanPayMandatoryAdditionalCosts(gs, seatIdx, card) {
		addToZone(srcSeat, card, zone)
		return nil, &CastError{Reason: "cannot_pay_additional_cost"}
	}

	result := &CostPaymentResult{}
	// #1260: which colours pay for this spell.
	zoneSpendBefore := snapshotPool(seat)

	// Pay mana cost (or life cost for Bolas's Citadel).
	manaCost := perm.ManaCost
	if manaCost < 0 {
		manaCost = manaCostOf(card)
	}
	// CR §118.9 / §601.2f — cost modifiers (Thalia tax, medallions, and
	// zone-gated reducers like Patrician Geist) apply to the zone-cast
	// alternative cost too (foretell / suspend / impulse-from-exile / cast-
	// from-graveyard grants). Context derives from the source zone so
	// zone-specific reducers compose. Life-cost casts (Bolas's Citadel) pay
	// life, not mana, so this is a no-op for that branch.
	var chosenX int
	var payment ColoredManaPool
	grant := GetZoneCastGrant(gs, card)
	printedXFlashback := variableMillFlashbackCost(card) != "" && zone == ZoneGraveyard &&
		perm.Keyword == "flashback" && perm.LifeCostInsteadOfMana == 0 && HasFlashback(card) &&
		(grant == nil || grant.ManaCost < 0) && (perm.ManaCost < 0 || manaCost == FlashbackCost(card))
	if printedXFlashback {
		var err error
		chosenX, manaCost, payment, err = planVariableFlashbackMana(gs, seatIdx, card, manaCost)
		if err != nil {
			addToZone(srcSeat, card, zone)
			return nil, err
		}
	} else {
		manaCost = EffectiveAlternativeCost(gs, card, seatIdx, manaCost, CastContext{
			FromGraveyard: zone == ZoneGraveyard,
			FromExile:     zone == ZoneExile,
		})
	}
	if perm.LifeCostInsteadOfMana > 0 {
		if seat.Life <= perm.LifeCostInsteadOfMana {
			// Put card back.
			addToZone(srcSeat, card, zone)
			return nil, &CastError{Reason: "insufficient_life"}
		}
		LoseLife(gs, seatIdx, perm.LifeCostInsteadOfMana, card.DisplayName())
		seat.Turn.LifePaid += perm.LifeCostInsteadOfMana
		result.LifePaid += perm.LifeCostInsteadOfMana
	} else {
		if seat.ManaPool < manaCost {
			addToZone(srcSeat, card, zone)
			return nil, &CastError{Reason: "insufficient_mana"}
		}
		if printedXFlashback {
			*EnsureTypedPool(seat) = payment
			seat.ManaPool = payment.Total()
		} else {
			seat.ManaPool -= manaCost
			SyncManaAfterSpend(seat)
		}
		if manaCost > 0 {
			gs.LogEvent(Event{
				Kind:   "pay_mana",
				Seat:   seatIdx,
				Amount: manaCost,
				Source: card.DisplayName(),
				Details: map[string]interface{}{
					"reason":  "zone_cast",
					"keyword": perm.Keyword,
					"rule":    "601.2f",
				},
			})
		}
	}

	// Pay additional costs (escape exile, etc.).
	for _, add := range perm.AdditionalCosts {
		if add == nil {
			continue
		}
		if !CanPayAdditionalCost(gs, seatIdx, add) {
			addToZone(srcSeat, card, zone)
			return nil, &CastError{Reason: "cannot_pay_additional_cost"}
		}
		addResult := PayAdditionalCost(gs, seatIdx, card, add)
		if addResult == nil {
			addToZone(srcSeat, card, zone)
			return nil, &CastError{Reason: "additional_cost_payment_failed"}
		}
		result.ExiledCards = append(result.ExiledCards, addResult.ExiledCards...)
		result.LifePaid += addResult.LifePaid
	}

	lifeX := chooseAdditionalCostLifeX(gs, seatIdx, card)
	if lifeX > 0 {
		chosenX = lifeX
	}
	mandatoryMeta, _ := payMandatoryAdditionalCosts(gs, seatIdx, card, lifeX)

	// Log cast.
	gs.LogEvent(Event{
		Kind:   "cast",
		Seat:   seatIdx,
		Source: card.DisplayName(),
		Details: map[string]interface{}{
			"rule":      "601.2",
			"from_zone": zone,
			"keyword":   perm.Keyword,
			"life_paid": result.LifePaid,
		},
	})

	// Cast-count bookkeeping.
	IncrementCastCount(gs, seatIdx)
	RecordCast(gs, seatIdx, card, 0)
	if zone == "exile" && seatIdx >= 0 && seatIdx < len(gs.Seats) && gs.Seats[seatIdx] != nil {
		gs.Seats[seatIdx].Turn.CastFromExile++
	}
	// The card has left its source zone and the cast has committed (all
	// rollback-return paths above are passed), so a per-card ZoneCastGrant for
	// it is spent — drop it. Without this the grant lingers in gs.ZoneCastGrants
	// after the card is gone (a stale, no-longer-castable permission that the
	// ZoneCastGrantExpiry invariant and the orphan sweep would otherwise have to
	// reap later). No-op when the card had no registered grant (flashback /
	// escape / Bolas paths that build a local permission).
	RemoveZoneCastGrant(gs, card)
	// CR 406.3a: a card exiled face down (Rev, Tithe Extractor; Gonti;
	// Edward Kenway) is turned face up to be cast. Left face down it
	// resolved as a 2/2 creature: Arlinn Kord, cast from Rev's exile, had
	// no planeswalker type, so its loyalty abilities skipped every loyalty
	// rule and it took creature pumps and attacked (tape r23 g2205).
	// Zone-cast permissions never cast a card face down (morph and
	// disguise cast from hand on their own paths).
	card.FaceDown = false
	// #1334: a card cast out of exile is a new object; an "until ~ leaves"
	// source (Hostage Taker) no longer tracks it. Sever the link so the
	// source's ExiledByMe / LinkedExile stop claiming a card that is now
	// on the stack.
	if zone == ZoneExile {
		UnlinkExiledCard(gs, card)
	}
	// Stamp the source permanent once costs are paid and the cast has
	// committed. We mark BEFORE stack resolution so cast-triggered re-
	// entry (e.g. a cast trigger that grants another cast) can't sneak a
	// second use through the same source this turn.
	markOncePerTurnConsumed(gs, perm)

	// Build stack item with zone metadata and the announced effect.
	item := &StackItem{
		Controller: seatIdx,
		Card:       card,
		Effect:     eff,
		Targets:    targets,
		CastZone:   zone,
		ChosenX:    chosenX,
		CostMeta:   map[string]interface{}{},
	}
	if perm.ExileOnResolve {
		item.CostMeta["exile_on_resolve"] = true
	}
	for k, v := range mandatoryMeta {
		item.CostMeta[k] = v
	}
	stampManaSpent(item, manaSpentSince(zoneSpendBefore, seat))
	item.CostMeta["zone_cast_keyword"] = perm.Keyword
	PushStackItem(gs, item)
	// "Becomes the target of a spell" triggers (King of the Oathbreakers).
	fireTargetedBySpell(gs, seatIdx, card, item.Targets)
	// #1329 — cast triggers fire with the spell already on the stack.
	fireCastTriggersFromZone(gs, seatIdx, card, zone)
	FireCastTriggerObservers(gs, card, seatIdx, false)

	// Storm.
	if HasStormKeyword(card) {
		ApplyStormCopies(gs, item, seatIdx)
	}
	InvokeCastHook(gs, item)

	// Priority + resolution (CR §117.4 + §608.2 + §727).
	PriorityRound(gs)
	DrainStack(gs)
	return result, nil
}

// ---------------------------------------------------------------------------
// ShouldExileOnResolve — called by ResolveStackTop to check if a
// spell should be exiled instead of going to the graveyard.
// ---------------------------------------------------------------------------

// exileOnResolveRule returns the CR rule that actually pins the
// exile-instead-of-anywhere-else routing for this item, for the "rule"
// field of the resolve event.
//
// r100 — before this, every item reaching the exile branch was tagged
// "702.34a", flashback's number, as event DATA. That is right for
// flashback and wrong for everything else that gets there. Only three
// KEYWORDS carry such a clause, each in its own subrule, all read
// verbatim from the pinned edition:
//
//	flashback   702.34a   "If the flashback cost was paid, exile this
//	                       card instead of putting it anywhere else any
//	                       time it would leave the stack."
//	aftermath   702.127a  "If this spell was cast from a graveyard,
//	                       exile it instead of putting it anywhere else
//	                       any time it would leave the stack."
//	jump-start  702.133a  "If this spell was cast using its jump-start
//	                       ability, exile this card instead of putting
//	                       it anywhere else any time it would leave the
//	                       stack."
//
// Everything else that reaches the branch does so because a CARD's own
// printed text replaces the destination — Force of Negation, Mindbreak
// Trap, Transcendent Dragon, Smirking Spelljacker, River Song's Diary,
// Kess, Maestros Ascendancy, Feather, Eldritch Evolution, Emry's and
// Wrexial's grants. Those are §614.1a replacement effects ("Effects
// that use the word 'instead' are replacement effects"), not keyword
// abilities, so that is the honest tag: it names the mechanism without
// claiming a keyword the card does not have.
//
// Deliberately absent: escape (r96), mayhem and omen (r99). None of the
// three carries an exile clause and none of them should reach the
// branch at all; if one does, the §614.1a default is the correct answer
// to "under what rule", because by then something else put the flag on.
func exileOnResolveRule(item *StackItem) string {
	if item == nil || item.CostMeta == nil {
		return crReplacementInstead
	}
	kw, _ := item.CostMeta["zone_cast_keyword"].(string)
	switch kw {
	case "flashback":
		return "702.34a"
	case "aftermath":
		return "702.127a"
	case "jump-start":
		return "702.133a"
	}
	return crReplacementInstead
}

// crReplacementInstead is CR §614.1a — the generic "effects that use the
// word 'instead' are replacement effects" rule, used when a card's own
// printed text, not a keyword, is what redirects the spell to exile.
const crReplacementInstead = "614.1a"

// ShouldShuffleIntoLibraryOnResolve returns true if the stack item is
// shuffled into its owner's library as it resolves, instead of going to
// its owner's graveyard.
//
// CR §720.3d (Omen Cards): "As an Omen spell resolves, its controller
// shuffles it into its owner's library instead of putting it into its
// owner's graveyard as it resolves."
//
// Note the scope: §720.3d is a RESOLUTION replacement only. A COUNTERED
// or fizzled Omen spell is not covered by it and goes to its owner's
// graveyard under the ordinary rule, which is why
// postStackZoneForOffboard deliberately does NOT consult this.
func ShouldShuffleIntoLibraryOnResolve(item *StackItem) bool {
	if item == nil || item.CostMeta == nil {
		return false
	}
	b, ok := item.CostMeta["shuffle_into_library_on_resolve"].(bool)
	return ok && b
}

// ShouldExileOnResolve returns true if the stack item should be exiled
// after resolution instead of going to its normal post-resolution zone.
// This is true for flashback and escape casts.
func ShouldExileOnResolve(item *StackItem) bool {
	if item == nil || item.CostMeta == nil {
		return false
	}
	v, ok := item.CostMeta["exile_on_resolve"]
	if !ok {
		return false
	}
	b, ok := v.(bool)
	return ok && b
}

// ---------------------------------------------------------------------------
// Zone manipulation helpers
// ---------------------------------------------------------------------------

// removeFromZone removes a card (by pointer identity) from the given
// zone of the seat. Returns true on success.
func removeFromZone(seat *Seat, card *Card, zone string) bool {
	if seat == nil || card == nil {
		return false
	}
	var zoneSlice *[]*Card
	switch strings.ToLower(zone) {
	case "hand", "":
		zoneSlice = &seat.Hand
	case "graveyard":
		zoneSlice = &seat.Graveyard
	case "exile":
		zoneSlice = &seat.Exile
	case "library":
		// Remove from top of library only (Bolas's Citadel).
		if len(seat.Library) > 0 && seat.Library[0] == card {
			seat.Library = seat.Library[1:]
			return true
		}
		// Fallback: search the library.
		for i, c := range seat.Library {
			if c == card {
				seat.Library = append(seat.Library[:i], seat.Library[i+1:]...)
				return true
			}
		}
		return false
	case "command_zone":
		zoneSlice = &seat.CommandZone
	default:
		return false
	}
	for i, c := range *zoneSlice {
		if c == card {
			*zoneSlice = append((*zoneSlice)[:i], (*zoneSlice)[i+1:]...)
			return true
		}
	}
	return false
}

// addToZone adds a card back to a zone (for rollback on failed cost
// payment).
func addToZone(seat *Seat, card *Card, zone string) {
	if seat == nil || card == nil {
		return
	}
	switch strings.ToLower(zone) {
	case "hand", "":
		seat.Hand = append(seat.Hand, card)
	case "graveyard":
		seat.Graveyard = append(seat.Graveyard, card)
	case "exile":
		seat.Exile = append(seat.Exile, card)
	case "library":
		// Put back on top.
		seat.Library = append([]*Card{card}, seat.Library...)
	case "command_zone":
		// Idempotent insert — matches moveToZone (state.go:1576) and
		// the §903.9b redirect in commander.go. A rollback that races
		// an SBA §704.6d sweep would otherwise stack two copies of the
		// same *Card in command_zone.
		for _, existing := range seat.CommandZone {
			if existing == card {
				return
			}
		}
		seat.CommandZone = append(seat.CommandZone, card)
	}
}

// ---------------------------------------------------------------------------
// Flashback / Escape permission constructors
// ---------------------------------------------------------------------------

// NewFlashbackPermission creates a ZoneCastPermission for flashback.
// flashbackCost is the mana cost to pay (use -1 for "same as card CMC").
func NewFlashbackPermission(flashbackCost int) *ZoneCastPermission {
	return &ZoneCastPermission{
		Zone:              ZoneGraveyard,
		Keyword:           "flashback",
		ManaCost:          flashbackCost,
		ExileOnResolve:    true,
		RequireController: -1,
	}
}

// NewEscapePermission creates a ZoneCastPermission for escape.
// escapeCost is the mana cost, exileCount is the number of other
// graveyard cards to exile.
func NewEscapePermission(escapeCost int, exileCount int) *ZoneCastPermission {
	return &ZoneCastPermission{
		Zone:     ZoneGraveyard,
		Keyword:  "escape",
		ManaCost: escapeCost,
		AdditionalCosts: []*AdditionalCost{
			{
				Kind:          AddCostKindExile,
				Label:         "exile cards from graveyard",
				ExileCount:    exileCount,
				ExileFromZone: "graveyard",
				ExileFilter:   "other",
			},
		},
		// CR §702.138 has no exile-instead-of-anywhere-else clause.
		// An escape-cast spell takes the ordinary post-stack routing.
		// Was true until r96; see keywords_escape.go.
		//
		// CORRECTED r98 — this comment used to justify the change by
		// listing the keywords that "legitimately" carry such a clause:
		// flashback, aftermath, omen, mayhem and jump-start. THAT LIST
		// WAS NEVER VERIFIED AND TWO OF THE FIVE ARE WRONG. Only three
		// carry the sentence, each explicitly:
		//   flashback   §702.34a
		//   aftermath   §702.127a
		//   jump-start  §702.133a
		// Mayhem's section has three subrules and none of them is an
		// exile clause; the engine cites its c subrule, which is the
		// costless variant of the alternative cost. And omen is not a
		// §702 keyword at all — it is §720, whose 3d subrule says an
		// Omen spell is SHUFFLED INTO ITS OWNER'S LIBRARY as it
		// resolves, not exiled. Both are filed in CLAUDE.md Open; do
		// not re-derive this list from a comment, read the CR.
		ExileOnResolve:    false,
		RequireController: -1,
	}
}

// NewExileCastPermission creates a ZoneCastPermission for static
// "you may cast this from exile" (Misthollow Griffin, Squee the
// Immortal).
func NewExileCastPermission() *ZoneCastPermission {
	return &ZoneCastPermission{
		Zone:              ZoneExile,
		Keyword:           "static_exile_cast",
		ManaCost:          -1, // use card's normal mana cost
		ExileOnResolve:    false,
		RequireController: -1,
	}
}

// NewLibraryCastPermission creates a ZoneCastPermission for casting
// from top of library (Bolas's Citadel, Future Sight). lifeCost is
// the CMC-based life payment; set to 0 for Future Sight (which uses
// normal mana cost).
func NewLibraryCastPermission(lifeCost int) *ZoneCastPermission {
	p := &ZoneCastPermission{
		Zone:              ZoneLibrary,
		Keyword:           "library_cast",
		ExileOnResolve:    false,
		RequireController: -1,
	}
	if lifeCost > 0 {
		p.LifeCostInsteadOfMana = lifeCost
		p.ManaCost = 0
	} else {
		p.ManaCost = -1 // use card's normal mana cost
	}
	return p
}

// NewFreeCastFromExilePermission creates a ZoneCastPermission for
// "cast from exile without paying its mana cost" effects like Release
// to the Wind. The permission is controller-restricted.
func NewFreeCastFromExilePermission(controllerSeat int, sourceName string) *ZoneCastPermission {
	return &ZoneCastPermission{
		Zone:              ZoneExile,
		Keyword:           "free_exile_cast",
		ManaCost:          0,
		ExileOnResolve:    false,
		RequireController: controllerSeat,
		SourceName:        sourceName,
	}
}

// RegisterZoneCastGrant registers a per-card zone-cast permission on
// the game state. The AI/Hat consults this when deciding whether to
// cast a card from a non-hand zone.
func RegisterZoneCastGrant(gs *GameState, card *Card, perm *ZoneCastPermission) {
	if gs == nil || card == nil || perm == nil {
		return
	}
	// CR §800.4a chokepoint guard (r63, seed-777 game 703): a card owned
	// by a player who has left the game left the game with them — it
	// cannot be granted cast permission. The eliminated seat's zone
	// slices keep their *Card pointers (with ceased InstanceIDs) for
	// forensic clarity, so any grant effect that scans cross-seat exiles
	// without a LeftGame check (Knowledge Pool's free-cast offer) would
	// otherwise re-enter the dead card into the census via the
	// ZoneCastGrants sideband walk — a permanent fabrication violation.
	// Owner >= 0 (r63 seed-1337 game 2293 fix): the LeftGame guard must
	// cover seat 0 too — `Owner > 0` exempted every seat-0-owned card
	// from §800.4a. The LeftGame condition is the real discriminator.
	if card.Owner >= 0 && card.Owner < len(gs.Seats) {
		if os := gs.Seats[card.Owner]; os != nil && os.LeftGame {
			gs.LogEvent(Event{
				Kind:   "zone_cast_grant_refused",
				Seat:   perm.RequireController,
				Source: perm.SourceName,
				Details: map[string]interface{}{
					"card":   card.DisplayName(),
					"rule":   "800.4a",
					"reason": "owner_left_game",
				},
			})
			return
		}
	}
	if gs.ZoneCastGrants == nil {
		gs.ZoneCastGrants = map[*Card]*ZoneCastPermission{}
	}
	gs.ZoneCastGrants[card] = perm
	gs.LogEvent(Event{
		Kind:   "zone_cast_grant_registered",
		Seat:   perm.RequireController,
		Source: perm.SourceName,
		Details: map[string]interface{}{
			"card":    card.DisplayName(),
			"zone":    perm.Zone,
			"keyword": perm.Keyword,
			"cost":    perm.ManaCost,
		},
	})
}

// RemoveZoneCastGrant removes a per-card zone-cast permission. Called
// when the card leaves exile (it was cast or moved elsewhere).
func RemoveZoneCastGrant(gs *GameState, card *Card) {
	if gs == nil || card == nil || gs.ZoneCastGrants == nil {
		return
	}
	if p, ok := gs.ZoneCastGrants[card]; ok {
		emitGrantExpired(gs, card, p, "removed")
		delete(gs.ZoneCastGrants, card)
	}
}

// emitGrantExpired logs a zone_cast_grant_expired event so Heimdall can
// observe the lifecycle of zone-cast permissions.
func emitGrantExpired(gs *GameState, card *Card, p *ZoneCastPermission, reason string) {
	if gs == nil || card == nil || p == nil {
		return
	}
	gs.LogEvent(Event{
		Kind:   "zone_cast_grant_expired",
		Seat:   p.RequireController,
		Source: p.SourceName,
		Details: map[string]interface{}{
			"card":     card.DisplayName(),
			"zone":     p.Zone,
			"keyword":  p.Keyword,
			"duration": p.Duration,
			"reason":   reason,
		},
	})
}

// GetZoneCastGrant returns the zone-cast permission for a card, if any.
func GetZoneCastGrant(gs *GameState, card *Card) *ZoneCastPermission {
	if gs == nil || card == nil {
		return nil
	}
	// "Cast spells from the top of your library" follows the top card
	// (top_of_library_cast.go).
	topOfLibraryGrant(gs, card)
	// "You may cast this card from your graveyard [as long as ...]"
	// (self_graveyard_cast.go).
	selfGraveyardGrant(gs, card)
	if gs.ZoneCastGrants == nil {
		return nil
	}
	return gs.ZoneCastGrants[card]
}

// NewBreachEscapePermission creates a ZoneCastPermission for
// Underworld Breach's granted escape (escape cost = card's mana cost
// + exile 3 other cards from graveyard).
func NewBreachEscapePermission(cardManaCost int) *ZoneCastPermission {
	return &ZoneCastPermission{
		Zone:     ZoneGraveyard,
		Keyword:  "escape",
		ManaCost: cardManaCost,
		AdditionalCosts: []*AdditionalCost{
			{
				Kind:          AddCostKindExile,
				Label:         "exile three other cards from graveyard (Underworld Breach)",
				ExileCount:    3,
				ExileFromZone: "graveyard",
				ExileFilter:   "other",
			},
		},
		// Underworld Breach's oracle text grants escape and nothing
		// else — no exile rider of its own, checked against the card.
		// Escape itself has none either (§702.138). False since r96.
		ExileOnResolve:    false,
		RequireController: -1,
		SourceName:        "Underworld Breach",
	}
}

// ---------------------------------------------------------------------------
// Zone-cast grant lifecycle — expiry and cleanup
// ---------------------------------------------------------------------------

// ExpireZoneCastGrants removes expired grants from gs.ZoneCastGrants.
// Called at end-of-turn cleanup (phases.go EndOfTurnCleanup).
func ExpireZoneCastGrants(gs *GameState) {
	if gs == nil || len(gs.ZoneCastGrants) == 0 {
		return
	}
	for card, p := range gs.ZoneCastGrants {
		if shouldExpireGrant(gs, p) {
			emitGrantExpired(gs, card, p, "duration_elapsed")
			delete(gs.ZoneCastGrants, card)
		}
	}
}

// SweepLeakedZoneCastGrants is the BACKSTOP for the ZoneCastGrantExpiry leak
// (CLAUDE.md Loki r41 open issue). EOT cleanup's ExpireZoneCastGrants only runs
// at the §514.2 cleanup step; an impulse-play / cast-from-exile grant that was
// registered AFTER that step ran (an end-step / cleanup-window trigger), or on
// a turn whose cleanup was skipped (mandatory-loop draw, mid-combat game end,
// SBA-cap), survives into a later turn and trips ZoneCastGrantExpiry — the
// grant outlives its declared "this turn" / "until your next turn" expiry.
//
// This sweep reaps every grant that is ALREADY PAST its declared expiry, using
// the SAME predicate the invariant uses (grantIsLeaked), so it can never
// prematurely reap a still-valid grant: a same-turn until_end_of_turn grant or
// an until_end_of_next_turn grant inside its window is left untouched. It runs
// at every ScanExpiredDurations call (notably the §502 untap step — the first
// step of each turn, before any cast decision or invariant observation), so a
// grant that should have died last turn is gone before anything can use it.
func SweepLeakedZoneCastGrants(gs *GameState) {
	if gs == nil || len(gs.ZoneCastGrants) == 0 {
		return
	}
	for card, p := range gs.ZoneCastGrants {
		if grantIsLeaked(gs, p) {
			emitGrantExpired(gs, card, p, "leaked_grant_swept")
			delete(gs.ZoneCastGrants, card)
		}
	}
}

// ExpireSourceGrants removes all source-keyed grants whose SourceTimestamp
// matches the given permanent's Timestamp. Called when a permanent leaves the
// battlefield. Covers ZoneCastGrants (impulse / cast-from-exile) AND
// while-source-on-battlefield CONTROL grants (Control Magic / Mind Control /
// Sower of Temptation — CR §613.1b: a control effect ends when its source
// leaves play, returning the creature to its owner).
func ExpireSourceGrants(gs *GameState, sourceTimestamp int) {
	if gs == nil || sourceTimestamp == 0 {
		return
	}
	RevertControlForLeavingSource(gs, sourceTimestamp)
	if len(gs.ZoneCastGrants) == 0 {
		return
	}
	for card, p := range gs.ZoneCastGrants {
		// #1190: "for as long as it remains exiled" (while_in_zone)
		// outlives its source; it ends when the card leaves the zone
		// (dropLeftZoneGrant).
		if p.SourceTimestamp == sourceTimestamp && !grantOutlivesSource(p.Duration) {
			emitGrantExpired(gs, card, p, "source_left_battlefield")
			delete(gs.ZoneCastGrants, card)
		}
	}
}

// grantOutlivesSource: a permission whose duration is a time window from a
// resolved effect ("you may cast it this turn", "until the end of your next
// turn") or "for as long as it remains exiled" lasts whatever happens to the
// object that created it. CR 611.2a: "A continuous effect generated by the
// resolution of a spell or ability lasts as long as stated by the spell or
// ability creating it (such as 'until end of turn')." Only a "while <source>
// is on the battlefield" permission, or one with no recorded duration, ends
// with its source. (#1190: Ragavan's "you may cast that card this turn"
// ended as soon as Ragavan died.)
func grantOutlivesSource(d string) bool {
	switch d {
	case GrantWhileInZone, "until_end_of_turn", "until_end_of_next_turn", "until_end_of_combat":
		return true
	}
	return false
}

// GrantWhileInZone is the ZoneCastPermission.Duration for "you may cast
// that card for as long as it remains exiled" (Rev, Tithe Extractor; Gonti,
// Canny Acquisitor; Edward Kenway). It survives the source leaving the
// battlefield and ends when the card leaves the granted zone: CR 400.7, "An
// object that moves from one zone to another becomes a new object with no
// memory of, or relation to, its previous existence." (#1190)
const GrantWhileInZone = "while_in_zone"

// dropLeftZoneGrant ends a while_in_zone grant once its card has left the
// granted zone. Casting it (zone → stack) keeps the grant until the spell
// leaves the stack, so the cast path can still read it.
func dropLeftZoneGrant(gs *GameState, card *Card, fromZone, toZone string) {
	if gs == nil || card == nil || gs.ZoneCastGrants == nil || fromZone == toZone {
		return
	}
	p := gs.ZoneCastGrants[card]
	if p == nil || p.Duration != GrantWhileInZone {
		return
	}
	switch {
	case fromZone == p.Zone && toZone == "stack":
		return
	case fromZone == p.Zone, fromZone == "stack":
		emitGrantExpired(gs, card, p, "card_left_zone")
		delete(gs.ZoneCastGrants, card)
	}
}

// ClearLinkedExileTagsForSource walks every seat's exile zone and
// resets each Card.ExiledByTimestamp that matches sourceTimestamp.
// Called when a permanent that stamped its timestamp on exiled cards
// (Knowledge Pool, River Song's Diary, Smirking Spelljacker,
// Transcendent Dragon, etc.) leaves play via a path that bypasses
// the canonical permanent_ltb dispatch — specifically seat
// elimination (HandleSeatElimination per CR §800.4a), which removes
// permanents directly without running per_card LTB handlers.
//
// Mirrors ExpireSourceGrants: cleans up the stale linkage marker
// that the ExileLinkageIntegrity invariant would otherwise flag as
// "card linked to source timestamp N which is no longer on any
// battlefield — LTB return missed". The exiled cards stay in
// exile — only the linkage tag is reset, since per CR §800.4a
// effects of the leaving player end without applying their normal
// return semantics.
//
// Loki r60 (2026-05-30): closed the 2 residual Myr Prototype hits
// in game 1044 where Knowledge Pool's controller (seat 1) was
// eliminated before KP died; HandleSeatElimination called
// ExpireSourceGrants but had no analogous cleanup for the
// ExiledByTimestamp tags KP had stamped on its imprinted cards.
func ClearLinkedExileTagsForSource(gs *GameState, sourceTimestamp int) {
	if gs == nil || sourceTimestamp == 0 {
		return
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, c := range s.Exile {
			if c == nil {
				continue
			}
			if c.ExiledByTimestamp == sourceTimestamp {
				c.ExiledByTimestamp = 0
			}
		}
	}
}

// ExpireGrantsForAbilityInstance reclaims any ZoneCastGrants whose
// AbilityInstanceID matches the given ID. Per design v2 §4.2 + §7,
// CastGrant-shape effects bind grant lifetime to the AbilityInstance
// (CR rule 113.1c — ability is independent of source on the stack), not to
// the source Permanent's battlefield-lifetime. Callers invoke this
// when the AbilityInstance resolves (or is countered) and the cast
// window closes. The exiled cards remain in exile; only the cast
// permission is reclaimed.
//
// Per-card example — Etali's attack trigger:
//
//  1. Trigger resolves: mints AbilityInstance(AB-x), exiles top of each
//     library, RegisterZoneCastGrant(card, grant{AbilityInstanceID: AB-x}).
//  2. Etali's controller exercises any free-casts during resolution.
//  3. Trigger resolution completes: ExpireGrantsForAbilityInstance(gs, AB-x)
//     reclaims any unused grants. Exiled cards stay in their owners' exiles.
func ExpireGrantsForAbilityInstance(gs *GameState, abilityInstanceID string) {
	if gs == nil || len(gs.ZoneCastGrants) == 0 || abilityInstanceID == "" {
		return
	}
	for card, p := range gs.ZoneCastGrants {
		if p != nil && p.AbilityInstanceID == abilityInstanceID {
			emitGrantExpired(gs, card, p, "ability_instance_resolved")
			delete(gs.ZoneCastGrants, card)
		}
	}
}

func shouldExpireGrant(gs *GameState, p *ZoneCastPermission) bool {
	if p == nil {
		return true
	}
	switch p.Duration {
	case "until_end_of_turn":
		return gs.Turn >= p.GrantTurn
	case "until_end_of_next_turn":
		return gs.Turn > p.GrantTurn
	case "while_source_on_bf":
		return !permanentWithTimestampExists(gs, p.SourceTimestamp)
	}
	return false
}

// grantIsLeaked reports whether a grant SHOULD have been cleaned up by
// a previous turn's cleanup pass and is therefore a true invariant
// violation. Distinct from shouldExpireGrant (which the cleanup itself
// uses): the invariant must NOT flag a grant registered earlier in
// the current turn — that grant is still alive until its own turn's
// cleanup runs. Using `>=` (cleanup semantics) inside the invariant
// false-positives on every grant observed before end-of-turn cleanup,
// which is most of the time. See Loki r60 / game 536 (Illusionary
// Mask → Midnight Covenant grant flagged at turn 55 draw step).
func grantIsLeaked(gs *GameState, p *ZoneCastPermission) bool {
	if p == nil {
		return true
	}
	switch p.Duration {
	case "until_end_of_turn":
		return gs.Turn > p.GrantTurn
	case "until_end_of_next_turn":
		return gs.Turn > p.GrantTurn+1
	case "while_source_on_bf":
		return !permanentWithTimestampExists(gs, p.SourceTimestamp)
	}
	return false
}

func permanentWithTimestampExists(gs *GameState, ts int) bool {
	return findPermanentByTimestamp(gs, ts) != nil
}

// findPermanentByTimestamp returns the on-battlefield permanent whose
// Timestamp matches ts, or nil if no such permanent exists. Used to
// resolve a ZoneCastPermission's SourceTimestamp back to the granting
// permanent so we can read/write its Flags (for once-per-turn gating).
func findPermanentByTimestamp(gs *GameState, ts int) *Permanent {
	if gs == nil || ts == 0 {
		return nil
	}
	for _, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		for _, perm := range seat.Battlefield {
			if perm != nil && perm.Timestamp == ts {
				return perm
			}
		}
	}
	return nil
}

// NewOncePerTurnGraveyardCastPermission builds a ZoneCastPermission for
// the "Once during each of your turns, you may cast a [filter] spell
// from your graveyard" family (Kess Dissident Mage, Maestros Ascendancy,
// Karador, Lurrus of the Dream-Den, Gisa & Geralf, ...).
//
// The permission attaches to a single graveyard card via
// RegisterZoneCastGrant. Callers are expected to scan the controller's
// graveyard at ETB and register one permission per eligible card, then
// refresh on graveyard-change events. The once-per-turn budget is
// enforced across all permissions sharing the same SourceTimestamp via
// the source permanent's Flags slot.
//
// Parameters:
//
//	controllerSeat   — RequireController; only this seat may cast.
//	sourceName       — Card name granting the permission (for logs).
//	sourceTimestamp  — Permanent.Timestamp of the granting permanent;
//	                   used for once-per-turn gating + lifecycle.
//	manaCost         — -1 to use the card's own mana cost, or a fixed
//	                   override (e.g. an alternative flat cost).
//	exileOnResolve   — true for Kess/Maestros ("If a spell cast this
//	                   way would be put into your graveyard, exile it
//	                   instead"); false for plain reanimate-style
//	                   privileges.
//	additionalCosts  — extra costs like "sacrifice a creature"
//	                   (Maestros), or "exile three other cards"
//	                   (Kotis). May be nil for Kess/Karador.
func NewOncePerTurnGraveyardCastPermission(
	controllerSeat int,
	sourceName string,
	sourceTimestamp int,
	manaCost int,
	exileOnResolve bool,
	additionalCosts []*AdditionalCost,
) *ZoneCastPermission {
	return &ZoneCastPermission{
		Zone:                 ZoneGraveyard,
		Keyword:              "once_per_turn_cast_from_graveyard",
		ManaCost:             manaCost,
		AdditionalCosts:      additionalCosts,
		ExileOnResolve:       exileOnResolve,
		RequireController:    controllerSeat,
		SourceName:           sourceName,
		SourceTimestamp:      sourceTimestamp,
		Duration:             "while_source_on_bf",
		OncePerTurnPerSource: true,
	}
}

// oncePerTurnConsumed returns true if the once-per-turn budget on the
// source permanent (resolved via SourceTimestamp) has already been
// spent this turn.
func oncePerTurnConsumed(gs *GameState, p *ZoneCastPermission) bool {
	if gs == nil || p == nil || !p.OncePerTurnPerSource {
		return false
	}
	src := findPermanentByTimestamp(gs, p.SourceTimestamp)
	if src == nil {
		// Source no longer on battlefield — grant should have expired;
		// treat as consumed to avoid an off-by-one with cleanup timing.
		return true
	}
	if src.Flags == nil {
		return false
	}
	return src.Flags[permanentOncePerTurnCastFlag] == gs.Turn
}

// markOncePerTurnConsumed stamps the source permanent so subsequent
// CanCastFromZone calls reject further casts this turn.
func markOncePerTurnConsumed(gs *GameState, p *ZoneCastPermission) {
	if gs == nil || p == nil || !p.OncePerTurnPerSource {
		return
	}
	src := findPermanentByTimestamp(gs, p.SourceTimestamp)
	if src == nil {
		return
	}
	if src.Flags == nil {
		src.Flags = map[string]int{}
	}
	src.Flags[permanentOncePerTurnCastFlag] = gs.Turn
}

// spellTextExilesItself: an instant or sorcery whose printed text ends with
// "Exile <this card's name>." (Teferi's Protection, Psionic Ritual,
// Deliver Unto Evil) and whose abilities exported as placeholders, so no
// Exile(self) node does it. Read from AST.OracleText, which astload keeps
// only for such cards. Only the resolve path asks (a countered spell
// never follows its instructions).
func spellTextExilesItself(c *Card) bool {
	if c == nil || c.AST == nil || c.AST.OracleText == "" {
		return false
	}
	name := strings.ToLower(strings.TrimSpace(strings.Split(c.Name, " // ")[0]))
	for _, line := range strings.Split(c.AST.OracleText, "\n") {
		l := strings.ToLower(strings.TrimSpace(line))
		if l == "exile "+name+"." || l == "exile this spell." {
			return true
		}
	}
	return false
}
