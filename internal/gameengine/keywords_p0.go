package gameengine

// P0 keyword implementations — the 10 highest-impact unhandled keywords
// by card count. Each keyword is implemented at engine level so that
// cards with these keywords actually DO something in simulation.
//
// Keywords implemented here:
//
//   1. Cycling (300 cards)       — CR §702.29
//   2. Crew (161 cards)          — CR §702.122
//   3. Convoke (99 cards)        — CR §702.51
//   4. Infect (45 cards)         — CR §702.90
//   5. Shroud (36 cards)         — CR §702.18
//   6. Affinity for artifacts    — CR §702.41
//   7. Exalted (34 cards)        — CR §702.83
//   8. Landwalk family (102)     — CR §702.14
//   9. Bestow (42 cards)         — CR §702.103
//  10. Devoid (131 cards)        — CR §702.114

import (
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine/per_card/specs"
)

// ---------------------------------------------------------------------------
// 1. Cycling — CR §702.29
// ---------------------------------------------------------------------------
//
// "Pay cost, discard this card: Draw a card."
// Activated ability from HAND (not battlefield). Pay cycling cost + discard
// self → draw 1. Typecycling variant: search library for matching type
// instead of drawing.

// HasCycling reports whether the card has cycling or typecycling.
func HasCycling(card *Card) bool {
	return cyclingKeyword(card) != nil
}

// CyclingCost reports the mana value and availability of a supported cycling cost.
func CyclingCost(card *Card) (int, bool) {
	_, amount, _, ok := cyclingPayment(card)
	if !ok {
		return -1, false
	}
	return amount, true
}

// TypecyclingType returns the land or card type searched for by typecycling.
func TypecyclingType(card *Card) string {
	if kw := cyclingKeyword(card); kw != nil {
		return cyclingSubtype(kw)
	}
	return ""
}

// ActivateCycling performs the cycling activation from hand for a given
// seat. CR §702.29a: "Cycling is an activated ability that functions
// only while the card with cycling is in a player's hand."
//
// Steps:
//  1. Verify card is in hand and has cycling keyword
//  2. Pay cycling cost (mana)
//  3. Discard the card (move hand → graveyard)
//  4. Draw a card (plain cycling) OR search library (typecycling)
//  5. Fire "when you cycle" triggers
//
// Returns error if activation is illegal.
func ActivateCycling(gs *GameState, seatIdx int, card *Card) error {
	return ActivateCyclingX(gs, seatIdx, card, -1)
}

// cyclingXCount is the number of {X} in a cycling cost (Shark Typhoon's
// "Cycling {X}{1}{U}").
func cyclingXCount(mana string) int {
	return strings.Count(strings.ToUpper(mana), "{X}")
}

// ActivateCyclingX cycles card choosing X for an {X} in the cycling cost
// (CR 107.3: X is chosen as the ability is activated); x < 0 takes the
// largest X the pool affords.
func ActivateCyclingX(gs *GameState, seatIdx int, card *Card, x int) error {
	if gs == nil || card == nil {
		return &CastError{Reason: "nil game or card"}
	}
	if seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return &CastError{Reason: "invalid seat"}
	}
	seat := gs.Seats[seatIdx]

	// Verify card is in hand.
	handIdx := -1
	for i, c := range seat.Hand {
		if c == card {
			handIdx = i
			break
		}
	}
	if handIdx < 0 {
		return &CastError{Reason: "card not in hand"}
	}

	mana, cost, typeSearch, hasCycling := cyclingPayment(card)
	if !hasCycling {
		return &CastError{Reason: "card does not have a supported cycling cost"}
	}
	pool := EnsureTypedPool(seat)
	chosenX := 0
	if xs := cyclingXCount(mana); xs > 0 {
		if x < 0 {
			x = max(0, (pool.Total()-cost)/xs)
		}
		chosenX = x
		cost += x * xs
		mana = strings.ReplaceAll(strings.ReplaceAll(mana, "{X}", ""), "{x}", "")
		if x*xs > 0 {
			mana = "{" + strconv.Itoa(x*xs) + "}" + mana
		}
	}
	paid, ok := printedManaPayment(*pool, mana, cost, "cycling")
	if !ok {
		if pool.Total() < cost {
			return &CastError{Reason: "insufficient_mana"}
		}
		return &CastError{Reason: "insufficient_colored_mana"}
	}
	*pool = paid
	seat.ManaPool = pool.Total()

	// Discard the card (move from hand to graveyard).
	DiscardCard(gs, card, seatIdx)

	gs.LogEvent(Event{
		Kind:   "cycling",
		Seat:   seatIdx,
		Source: card.DisplayName(),
		Amount: cost,
		Details: map[string]interface{}{
			"rule": "702.29a",
		},
	})

	if count := specs.SelfCyclingMillCount(card.DisplayName()); count > 0 {
		source := &Permanent{Card: card, Controller: seatIdx, Owner: card.Owner}
		// Use the trigger's own handler so it resolves separately from the
		// per-card spell handler, which mills fourteen on a normal cast.
		QueuePerCardTrigger(gs, source, func(gs *GameState, source *Permanent, _ map[string]interface{}) {
			logMillResults(gs, source, MillBatch(gs, gs.Opponents(seatIdx), count, source))
		}, nil)
	}

	// Typecycling: search library for matching type.
	if typeSearch != "" {
		found := searchLibraryForType(gs, seatIdx, typeSearch)
		if found != nil {
			gs.LogEvent(Event{
				Kind:   "typecycling_search",
				Seat:   seatIdx,
				Source: card.DisplayName(),
				Details: map[string]interface{}{
					"type":  typeSearch,
					"found": found.DisplayName(),
					"rule":  "702.29e",
				},
			})
		}
	} else {
		// Use the shared draw pipeline so cycling can feed draw triggers.
		DrawN(gs, seatIdx, 1, &Permanent{Card: card, Owner: card.Owner, Controller: seatIdx})
	}

	// Fire "when you cycle" triggers on permanents, and the cycled card's
	// own "when you cycle this card" (CR 702.29c).
	fireCyclingTriggers(gs, seatIdx, card)
	fireSelfCycleTriggers(gs, seatIdx, card, chosenX)

	return nil
}

// searchLibraryForType finds the first card in library matching a given
// type (for typecycling), reveals it, moves it to hand, and shuffles the
// library. Returns the found card or nil.
//
// CR §702.29e: a typecycling ability is "search your library for a [type]
// card, reveal it, put it into your hand, then shuffle." The shuffle is
// mandatory and happens whether or not a matching card was found — per
// CR §701.24b searching a library shuffles it regardless of the result.
// Before this, the search moved the card to hand but never shuffled,
// leaking the post-search library order (the player would know the exact
// top cards after a Plainscycling/Swampcycling fetch — a real sequencing
// advantage).
func searchLibraryForType(gs *GameState, seatIdx int, cardType string) *Card {
	if seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return nil
	}
	seat := gs.Seats[seatIdx]
	// "Basic landcycling" searches for a basic land card: every word of
	// the type must be on the card. Comparing the whole phrase "basic
	// land" to single type words found nothing.
	want := strings.Fields(strings.ToLower(cardType))
	var found *Card
	for _, c := range seat.Library {
		if c != nil && len(want) > 0 && cardHasEveryTypeWord(c, want) {
			found = c
			break
		}
	}
	if found != nil {
		// §702.29e — reveal the found card, then put it into hand.
		gs.LogEvent(Event{
			Kind:   "reveal",
			Seat:   seatIdx,
			Source: found.DisplayName(),
			Details: map[string]interface{}{
				"reason": "typecycling",
				"type":   cardType,
				"rule":   "702.29e",
			},
		})
		MoveCard(gs, found, seatIdx, "library", "hand", "typecycling-to-hand")
	}
	// §702.29e / §701.24b — shuffle the library whether or not a matching
	// card was found (searching a library shuffles it).
	shuffleLibrary(gs, seatIdx)
	gs.LogEvent(Event{
		Kind:   "library_shuffled",
		Seat:   seatIdx,
		Target: seatIdx,
		Details: map[string]interface{}{
			"reason": "typecycling",
			"rule":   "702.29e",
		},
	})
	return found
}

// fireCyclingTriggers fires "whenever you cycle a card" or "when you
// cycle this card" triggers on the active player's permanents.
//
// Per CR §702.29: triggers that say "whenever you cycle a card" match
// any cycle event. Triggers that say "when you cycle THIS card" only
// match when the specific card is cycled. The cycled card identity is
// passed in context so per-card handlers can distinguish the two cases.
func fireCyclingTriggers(gs *GameState, seatIdx int, cycledCard *Card) {
	if seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return
	}

	// Fire the per-card trigger hook with the cycled card in context,
	// so per-card handlers can distinguish "any cycle" vs "this card cycled".
	FireCardTrigger(gs, "card_cycled", map[string]interface{}{
		"cycled_card":      cycledCard,
		"cycled_card_name": cycledCard.DisplayName(),
		"controller_seat":  seatIdx,
	})

	perms := append([]*Permanent{}, gs.Seats[seatIdx].Battlefield...)
	for _, p := range perms {
		if p == nil || p.Card == nil || p.Card.AST == nil {
			continue
		}
		for _, ab := range p.Card.AST.Abilities {
			t, ok := ab.(*gameast.Triggered)
			if !ok {
				continue
			}
			if EventEquals(t.Trigger.Event, "cycle") || t.Trigger.Event == "cycling" {
				// If the trigger has an Actor filter set to "self", it means
				// "when you cycle THIS card" — only fire when the cycled
				// card matches the permanent's card.
				if t.Trigger.Actor != nil && t.Trigger.Actor.Base == "self" {
					if cycledCard != p.Card {
						continue
					}
				}
				if t.Effect != nil {
					PushTriggeredAbilityNode(gs, p, t)
				}
			}
		}
	}
}

// fireSelfCycleTriggers puts the cycled card's own "When you cycle this
// card, ..." abilities on the stack. They trigger from the graveyard the
// card was discarded to (CR 702.29c), so the battlefield scan above never
// saw them: 50-odd cards (Shark Typhoon, Decree of Justice, the Sojourners,
// the Onslaught cyclers) did nothing when cycled. The exporter keeps the
// effect as a cast_trigger_tail "this card, <effect>"; the effect text is
// resolved as a residual sentence. x is the X paid for the cycling cost.
func fireSelfCycleTriggers(gs *GameState, seatIdx int, card *Card, x int) {
	if gs == nil || card == nil || card.AST == nil {
		return
	}
	for _, ab := range card.AST.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok || t.Effect == nil || !EventEquals(t.Trigger.Event, "cycle") {
			continue
		}
		raw := strings.ToLower(strings.TrimSpace(t.Raw))
		if !strings.HasPrefix(raw, "when you cycle this card, ") && !strings.HasPrefix(raw, "when you cycle ~, ") {
			continue
		}
		eff := t.Effect
		if m, ok := eff.(*gameast.ModificationEffect); ok && m.ModKind == "cast_trigger_tail" {
			body := strings.TrimPrefix(raw, "when you cycle this card, ")
			body = strings.TrimPrefix(body, "when you cycle ~, ")
			eff = &gameast.ModificationEffect{ModKind: "parsed_effect_residual", Args: []interface{}{body}}
		}
		src := &Permanent{Card: card, Controller: seatIdx, Owner: card.Owner, Flags: map[string]int{}}
		pushTriggeredAbility(gs, src, eff, t.InterveningIf, t, map[string]interface{}{
			"x_locked": true, "x_value": x,
		})
	}
}

// ---------------------------------------------------------------------------
// 2. Crew — CR §702.122 (Vehicles)
// ---------------------------------------------------------------------------
//
// "Crew N: Tap any number of creatures you control with total power N
// or greater: This Vehicle becomes an artifact creature until end of turn."

// IsVehicle returns true if the permanent is a Vehicle (artifact subtype).
func IsVehicle(p *Permanent) bool {
	if p == nil || p.Card == nil {
		return false
	}
	for _, t := range p.Card.Types {
		if strings.ToLower(t) == "vehicle" {
			return true
		}
	}
	if p.Card.TypeLine != "" && strings.Contains(strings.ToLower(p.Card.TypeLine), "vehicle") {
		return true
	}
	return false
}

// CrewCost extracts the crew cost N from the card's keywords.
// Returns (N, true) if found.
func CrewCost(card *Card) (int, bool) {
	if card == nil || card.AST == nil {
		return 0, false
	}
	for _, ab := range card.AST.Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if !ok {
			continue
		}
		if strings.ToLower(strings.TrimSpace(kw.Name)) == "crew" {
			n := 0
			if len(kw.Args) > 0 {
				switch v := kw.Args[0].(type) {
				case float64:
					n = int(v)
				case int:
					n = v
				}
			}
			return n, true
		}
	}
	return 0, false
}

// CrewVehicle activates the crew ability on a Vehicle permanent.
// CR §702.122a: tap creatures with total power >= N to crew.
// The vehicle becomes an artifact creature until end of turn.
func CrewVehicle(gs *GameState, seatIdx int, vehicle *Permanent, crewCreatures []*Permanent) error {
	if gs == nil || vehicle == nil {
		return &CastError{Reason: "nil game or vehicle"}
	}
	if seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return &CastError{Reason: "invalid seat"}
	}
	if vehicle.Controller != seatIdx {
		return &CastError{Reason: "not controller"}
	}
	if !IsVehicle(vehicle) {
		return &CastError{Reason: "not a vehicle"}
	}

	crewN, hasCrew := CrewCost(vehicle.Card)
	if !hasCrew {
		return &CastError{Reason: "no crew ability"}
	}

	// Calculate total power of crew creatures.
	totalPower := 0
	for _, c := range crewCreatures {
		if c == nil || !c.IsCreature() || c.Controller != seatIdx {
			return &CastError{Reason: "invalid crew creature"}
		}
		if c.Tapped {
			return &CastError{Reason: "crew creature already tapped"}
		}
		totalPower += c.Power()
	}
	if totalPower < crewN {
		return &CastError{Reason: "insufficient power to crew"}
	}

	// Tap the crew creatures.
	for _, c := range crewCreatures {
		c.Tapped = true
	}

	// CR §702.122c (Aug 7 2026) — the Vehicle is "crewed by" each creature
	// tapped to pay its crew cost. Record them so "crewed by" payoffs can
	// read the relationship (mirrors Mounts' SaddlersThisTurn).
	vehicle.CrewersThisTurn = append(vehicle.CrewersThisTurn, crewCreatures...)

	// Vehicle becomes an artifact creature until end of turn.
	if !vehicle.IsCreature() {
		vehicle.GrantedAbilities = append(vehicle.GrantedAbilities, "creature_type_granted")
		if vehicle.Card != nil {
			hasCreature := false
			for _, t := range vehicle.Card.Types {
				if t == "creature" {
					hasCreature = true
					break
				}
			}
			if !hasCreature {
				vehicle.Card.Types = append(vehicle.Card.Types, "creature")
			}
		}
		if vehicle.Flags == nil {
			vehicle.Flags = map[string]int{}
		}
		vehicle.Flags["crewed_until_eot"] = 1
	}

	gs.LogEvent(Event{
		Kind:   "crew",
		Seat:   seatIdx,
		Source: vehicle.Card.DisplayName(),
		Amount: crewN,
		Details: map[string]interface{}{
			"total_power": totalPower,
			"rule":        "702.122a",
		},
	})

	// CR §603 — "whenever you crew" / "whenever this Vehicle becomes crewed"
	// triggers (the self_crews_vehicle → crew alias family) fire here. The
	// crew action only logged an event before; the trigger event was never
	// dispatched, so crew-matters abilities were inert.
	FireCardTrigger(gs, "crew", map[string]interface{}{
		"seat":        seatIdx,
		"vehicle":     vehicle,
		"card":        vehicle.Card,
		"total_power": totalPower,
		"crew_cost":   crewN,
	})

	return nil
}

// CrewedByThisTurn returns the creatures tapped to crew this Vehicle this
// turn (CR §702.122c, Aug 7 2026 edition). Empty if it wasn't crewed this
// turn. Mirrors the Mounts SaddlersThisTurn accessor pattern.
func CrewedByThisTurn(vehicle *Permanent) []*Permanent {
	if vehicle == nil {
		return nil
	}
	return vehicle.CrewersThisTurn
}

// UncrewVehiclesAtEOT removes the creature type from vehicles whose
// crewed_until_eot flag is set. Called during cleanup step.
func UncrewVehiclesAtEOT(gs *GameState) {
	if gs == nil {
		return
	}
	for _, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		for _, p := range seat.Battlefield {
			if p == nil || p.Flags == nil {
				continue
			}
			if p.Flags["crewed_until_eot"] > 0 {
				delete(p.Flags, "crewed_until_eot")
				// Remove the creature type grant.
				if p.Card != nil {
					filtered := p.Card.Types[:0]
					for _, t := range p.Card.Types {
						if t != "creature" || !IsVehicle(p) {
							filtered = append(filtered, t)
						}
					}
					// Only remove "creature" if it was the granted type.
					// Keep if the vehicle naturally has creature type.
					p.Card.Types = filtered
				}
				kept := p.GrantedAbilities[:0]
				for _, g := range p.GrantedAbilities {
					if g != "creature_type_granted" {
						kept = append(kept, g)
					}
				}
				p.GrantedAbilities = kept
			}
		}
	}
}

// ---------------------------------------------------------------------------
// 3. Convoke — CR §702.51
// ---------------------------------------------------------------------------
//
// "Each creature you tap while casting this spell pays for {1} or one
// mana of that creature's color."
//
// Convoke cost reduction is handled in cost_modifiers.go via
// ConvokeCostReduction. This section provides the helper to detect
// and compute the convoke discount.

// HasConvoke returns true if the card has the convoke keyword.
func HasConvoke(card *Card) bool {
	if card == nil || card.AST == nil {
		return false
	}
	for _, ab := range card.AST.Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if !ok {
			continue
		}
		if strings.ToLower(strings.TrimSpace(kw.Name)) == "convoke" {
			return true
		}
	}
	return false
}

// ConvokeCostReduction counts untapped creatures on seatIdx's battlefield
// for convoke cost reduction. Each untapped creature contributes {1} or
// one mana of its color. Returns the maximum generic mana reduction.
func ConvokeCostReduction(gs *GameState, seatIdx int) int {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return 0
	}
	count := 0
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p == nil || !p.IsCreature() || p.Tapped {
			continue
		}
		count++
	}
	return count
}

// ---------------------------------------------------------------------------
// 4. Infect — CR §702.90
// ---------------------------------------------------------------------------
//
// Damage dealt to players → poison counters instead of life loss.
// Damage dealt to creatures → -1/-1 counters instead of marked damage.
//
// Core infect logic is wired into combat.go's applyCombatDamageToPlayer
// and applyCombatDamageToCreature functions. See the modifications there.

// HasInfect returns true if the permanent has the infect keyword.
func HasInfect(gs *GameState, p *Permanent) bool {
	if p == nil {
		return false
	}
	return keywordActive(gs, p, "infect")
}

// ---------------------------------------------------------------------------
// 5. Shroud — CR §702.18
// ---------------------------------------------------------------------------
//
// "This permanent can't be the target of spells or abilities."
// Unlike hexproof, shroud applies to BOTH opponents AND the controller.
//
// HasShroud, HasHexproof, and CanBeTargetedBy are defined in
// keywords_p1p2.go. Targeting check is wired into targets.go's
// pickPermanentTarget.

// ---------------------------------------------------------------------------
// 6. Affinity for artifacts — CR §702.41
// ---------------------------------------------------------------------------
//
// "This spell costs {1} less to cast for each artifact you control."
// Cost reduction is wired into cost_modifiers.go's ScanCostModifiers.

// HasAffinityForArtifacts returns true if the card has "affinity for
// artifacts" keyword.
func HasAffinityForArtifacts(card *Card) bool {
	if card == nil || card.AST == nil {
		return false
	}
	for _, ab := range card.AST.Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if !ok {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(kw.Name))
		raw := strings.TrimSpace(kw.Raw)
		if name == "affinity" && strings.Contains(raw, "artifact") {
			return true
		}
		if name == "affinity for artifacts" {
			return true
		}
	}
	return false
}

// CountArtifacts counts the number of artifacts on seatIdx's battlefield.
func CountArtifacts(gs *GameState, seatIdx int) int {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return 0
	}
	count := 0
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p != nil && p.IsArtifact() {
			count++
		}
	}
	return count
}

// HasAffinityForCreatures returns true if the card has the "affinity for
// creatures" keyword. Mirrors HasAffinityForArtifacts; used by Witherbloom,
// the Balancer (and any future Affinity-for-creatures spells).
func HasAffinityForCreatures(card *Card) bool {
	if card == nil || card.AST == nil {
		return false
	}
	for _, ab := range card.AST.Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if !ok {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(kw.Name))
		raw := strings.ToLower(strings.TrimSpace(kw.Raw))
		if name == "affinity" && strings.Contains(raw, "creature") {
			return true
		}
		if name == "affinity for creatures" {
			return true
		}
	}
	return false
}

// CountCreaturesOnBattlefield counts creatures on seatIdx's battlefield.
// Exported for cost-modifier callers (Witherbloom's affinity-for-creatures
// reduction). Mirrors the package-private countCreatures in combat.go.
func CountCreaturesOnBattlefield(gs *GameState, seatIdx int) int {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return 0
	}
	n := 0
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p != nil && p.IsCreature() {
			n++
		}
	}
	return n
}

// HasAffinityForArtifactCreatures returns true if the card has the
// "affinity for artifact creatures" keyword (Urza, Chief Artificer).
func HasAffinityForArtifactCreatures(card *Card) bool {
	if card == nil || card.AST == nil {
		return false
	}
	for _, ab := range card.AST.Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if !ok {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(kw.Name))
		raw := strings.ToLower(strings.TrimSpace(kw.Raw))
		if name == "affinity" && strings.Contains(raw, "artifact creature") {
			return true
		}
		if name == "affinity for artifact creatures" {
			return true
		}
	}
	return false
}

// CountArtifactCreatures counts artifact creatures on seatIdx's battlefield.
func CountArtifactCreatures(gs *GameState, seatIdx int) int {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return 0
	}
	n := 0
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p != nil && p.IsArtifact() && p.IsCreature() {
			n++
		}
	}
	return n
}

// ---------------------------------------------------------------------------
// 7. Exalted — CR §702.83
// ---------------------------------------------------------------------------
//
// "Whenever a creature you control attacks alone, that creature gets
// +1/+1 until end of turn."
//
// Each instance of exalted triggers separately. Wired into combat.go's
// DeclareAttackers (fires after attack triggers).

// CountExalted counts the number of exalted instances on permanents
// controlled by seatIdx.
func CountExalted(gs *GameState, seatIdx int) int {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return 0
	}
	count := 0
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p == nil {
			continue
		}
		if !keywordActive(gs, p, "exalted") {
			continue
		}
		// One per instance: printed exalted plus each grant (CR 702.83a;
		// tape r12 g1106 #487 counted Rafiq's printed and granted exalted
		// once).
		n := 0
		for _, kw := range GetEffectiveCharacteristics(gs, p).Keywords {
			if strings.EqualFold(kw, "exalted") {
				n++
			}
		}
		if n == 0 {
			n = 1
		}
		count += n
	}
	return count
}

// ApplyExalted gives the lone attacker +1/+1 until end of turn for
// each exalted instance on permanents controlled by seatIdx.
func ApplyExalted(gs *GameState, seatIdx int, attacker *Permanent) {
	if gs == nil || attacker == nil {
		return
	}
	n := CountExalted(gs, seatIdx)
	if n <= 0 {
		return
	}
	attacker.Modifications = append(attacker.Modifications, Modification{
		Power:     n,
		Toughness: n,
		Duration:  "until_end_of_turn",
		Timestamp: gs.NextTimestamp(),
	})
	gs.InvalidateCharacteristicsCache() // P/T modification changes characteristics
	gs.LogEvent(Event{
		Kind:   "exalted",
		Seat:   seatIdx,
		Source: attacker.Card.DisplayName(),
		Amount: n,
		Details: map[string]interface{}{
			"rule": "702.83",
		},
	})
}

// ---------------------------------------------------------------------------
// 8. Landwalk family — CR §702.14
// ---------------------------------------------------------------------------
//
// Swampwalk, Islandwalk, Forestwalk, Mountainwalk, Plainswalk.
// "This creature can't be blocked as long as defending player controls
// a [land type]."
//
// Evasion check during declare-blockers is wired into combat.go's canBlock.

// LandwalkType returns the land type if this permanent has a landwalk
// keyword, or "" if none.
// r81 — layer-aware. The five reads below are one characteristics-cache
// MISS plus four hits, not five misses, and canBlockGS already performs
// a layer query immediately afterwards (attackerHasProtectionFromGS ->
// ColorsOf), so the cache is warm on this path either way. Checked
// deliberately: r80 was a layer guard placed ahead of a cheap check
// inside a hot scan, which cost 55% of grinder throughput.
func LandwalkType(gs *GameState, p *Permanent) string {
	if p == nil {
		return ""
	}
	for _, kw := range landwalkKeywords {
		if keywordActive(gs, p, kw.keyword) {
			return kw.landType
		}
	}
	return ""
}

type landwalkEntry struct {
	keyword  string
	landType string
}

var landwalkKeywords = []landwalkEntry{
	{"swampwalk", "swamp"},
	{"islandwalk", "island"},
	{"forestwalk", "forest"},
	{"mountainwalk", "mountain"},
	{"plainswalk", "plains"},
}

// DefenderControlsLandType returns true if the defending seat controls
// at least one land of the given basic land type.
func DefenderControlsLandType(gs *GameState, defenderSeat int, landType string) bool {
	if gs == nil || defenderSeat < 0 || defenderSeat >= len(gs.Seats) {
		return false
	}
	want := strings.ToLower(landType)
	for _, p := range gs.Seats[defenderSeat].Battlefield {
		if p == nil || !p.IsLand() {
			continue
		}
		if p.Card != nil {
			for _, t := range p.Card.Types {
				if strings.ToLower(t) == want {
					return true
				}
			}
			// Also check card name for basic lands.
			if strings.ToLower(p.Card.DisplayName()) == want {
				return true
			}
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// 9. Bestow — CR §702.103
// ---------------------------------------------------------------------------
//
// "You may cast this card targeting a creature. If you do, it enters
// as an Aura enchantment with 'enchanted creature gets +P/+T and has
// [abilities].' If the enchanted creature leaves, this becomes a creature."

// HasBestow returns true if the card has the bestow keyword.
func HasBestow(card *Card) bool {
	if card == nil || card.AST == nil {
		return false
	}
	for _, ab := range card.AST.Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if !ok {
			continue
		}
		if strings.ToLower(strings.TrimSpace(kw.Name)) == "bestow" {
			return true
		}
	}
	return false
}

// BestowCost returns the bestow cost from the keyword args. If no
// explicit bestow cost, returns the card's CMC as fallback.
func BestowCost(card *Card) int {
	if card == nil || card.AST == nil {
		return 0
	}
	for _, ab := range card.AST.Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if !ok {
			continue
		}
		if strings.ToLower(strings.TrimSpace(kw.Name)) == "bestow" {
			if len(kw.Args) > 0 {
				switch v := kw.Args[0].(type) {
				case float64:
					return int(v)
				case int:
					return v
				}
			}
		}
	}
	return card.CMC
}

// CastWithBestow casts a card with bestow, attaching it to a target
// creature as an Aura enchantment. CR §702.103a.
func CastWithBestow(gs *GameState, seatIdx int, card *Card, target *Permanent) error {
	if gs == nil || card == nil || target == nil {
		return &CastError{Reason: "nil game, card, or target"}
	}
	if seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return &CastError{Reason: "invalid seat"}
	}
	if !HasBestow(card) {
		return &CastError{Reason: "card does not have bestow"}
	}
	if !target.IsCreature() {
		return &CastError{Reason: "bestow target must be a creature"}
	}

	seat := gs.Seats[seatIdx]
	// CR §118.9 / §601.2f — cost modifiers apply to the bestow alternative
	// cost too (cast from hand as an Aura).
	cost := EffectiveAlternativeCost(gs, card, seatIdx, BestowCost(card), CastContext{})

	// Find card in hand.
	handIdx := -1
	for i, c := range seat.Hand {
		if c == card {
			handIdx = i
			break
		}
	}
	if handIdx < 0 {
		return &CastError{Reason: "card not in hand"}
	}

	// Pay cost.
	if seat.ManaPool < cost {
		return &CastError{Reason: "insufficient_mana"}
	}
	seat.ManaPool -= cost
	SyncManaAfterSpend(seat)

	// Remove from hand.
	removeCardFromZone(gs, seatIdx, card, "hand")

	// Enter as Aura attached to target.
	perm := &Permanent{
		Card:       card,
		Controller: seatIdx,
		Owner:      seatIdx,
		Timestamp:  gs.NextTimestamp(),
		Counters:   map[string]int{},
		Flags:      map[string]int{"bestowed": 1},
		AttachedTo: target,
	}

	// Register a continuous effect (layer 4 — type-changing) that adds
	// "aura" and "enchantment" types while the bestowed flag is set.
	// This avoids mutating Card.Types directly per CR §702.103.
	gs.RegisterContinuousEffect(&ContinuousEffect{
		SourcePerm:     perm,
		Layer:          LayerType,
		HandlerID:      "bestow_" + card.DisplayName() + "_type",
		ControllerSeat: seatIdx,
		Duration:       DurationUntilConditionChanges,
		Predicate: func(gs *GameState, target *Permanent) bool {
			return target == perm && perm.Flags != nil && perm.Flags["bestowed"] == 1
		},
		ApplyFn: func(gs *GameState, target *Permanent, chars *Characteristics) {
			// Add aura/enchantment types without mutating the card
			hasAura := false
			hasEnchantment := false
			for _, t := range chars.Types {
				if t == "aura" {
					hasAura = true
				}
				if t == "enchantment" {
					hasEnchantment = true
				}
			}
			if !hasAura {
				chars.Types = append(chars.Types, "aura")
			}
			if !hasEnchantment {
				chars.Types = append(chars.Types, "enchantment")
			}
			// CR 702.103b: a bestowed permanent is an Aura enchantment,
			// not a creature.
			kept := chars.Types[:0]
			for _, t := range chars.Types {
				if t != "creature" {
					kept = append(kept, t)
				}
			}
			chars.Types = kept
		},
	})

	// The bonus to the enchanted creature is the Aura's own "Enchanted
	// creature gets +N/+N" static (CR 702.103b: it is an Aura). Adding the
	// card's power and toughness as a permanent modification as well
	// doubled the bonus (Springheart Nantuko: an 8/8 Grave Titan) and
	// outlived the Aura.
	gs.InvalidateCharacteristicsCache()

	seat.Battlefield = append(seat.Battlefield, perm)
	RegisterReplacementsForPermanent(gs, perm)
	FirePermanentETBTriggers(gs, perm)

	gs.LogEvent(Event{
		Kind:   "bestow",
		Seat:   seatIdx,
		Source: card.DisplayName(),
		Details: map[string]interface{}{
			"target":    target.Card.DisplayName(),
			"power":     card.BasePower,
			"toughness": card.BaseToughness,
			"rule":      "702.103a",
		},
	})

	return nil
}

// BestowFalloff handles the case where a bestowed creature's enchanted
// target leaves the battlefield. The bestow aura "falls off" and
// becomes a creature. CR §702.103e.
// Called from zone_change or SBA when an enchanted permanent leaves.
func BestowFalloff(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil || perm.Flags == nil {
		return
	}
	if perm.Flags["bestowed"] == 0 {
		return
	}

	// Clear the bestowed flag — the layer-4 type effect AND the
	// IsCreature/IsAura/IsEnchantment flag overrides both key off it, so
	// clearing the flag reverts the permanent to its printed creature
	// identity. No need to mutate Card.Types directly (CR §702.103e).
	perm.AttachedTo = nil
	perm.Flags["bestowed"] = 0
	// Re-evaluate layer-4 types now so the §704.5m Aura SBA (HasTypeOf-
	// based) sees the permanent as a creature, not a now-unattached Aura.
	gs.InvalidateCharacteristicsCache()

	gs.LogEvent(Event{
		Kind:   "bestow_falloff",
		Seat:   perm.Controller,
		Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{
			"rule": "702.103e",
		},
	})
}

// CheckBestowFalloffs checks all bestowed permanents and triggers
// falloff for any whose enchanted target is no longer on the battlefield.
// Called from SBA or after zone changes.
func CheckBestowFalloffs(gs *GameState) bool {
	if gs == nil {
		return false
	}
	changed := false
	for _, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		for _, p := range seat.Battlefield {
			if p == nil || p.Flags == nil || p.Flags["bestowed"] == 0 {
				continue
			}
			if p.AttachedTo == nil || !permanentOnBattlefield(gs, p.AttachedTo) {
				BestowFalloff(gs, p)
				changed = true
			}
		}
	}
	return changed
}

// permanentOnBattlefield is defined in sba.go — reused here for bestow
// falloff checks.

// ---------------------------------------------------------------------------
// 10. Devoid — CR §702.114
// ---------------------------------------------------------------------------
//
// "This card has no color." Simple color-override. Sets card's colors to
// empty/colorless regardless of mana cost.
//
// CardHasDevoid, HasDevoid, GetDevoidColors, and the continuous-effect
// registration are all implemented in keywords_p1p2.go.

// ApplyDevoid zeroes out a card's colors if it has devoid. Should be
// called at card load time or before color checks. CR §702.114a.
func ApplyDevoid(card *Card) {
	if CardHasDevoid(card) {
		card.Colors = nil
	}
}

// ---------------------------------------------------------------------------
// 11. Toxic — CR §702.165 (46 cards)
// ---------------------------------------------------------------------------
//
// "Toxic N — Whenever this creature deals combat damage to a player,
// that player gets N poison counters." This is IN ADDITION to normal
// damage (unlike infect which REPLACES damage with poison).

// HasToxic returns true and the toxic N value if the permanent has the
// toxic keyword. Checks AST keywords (Keyword{Name: "toxic", Args: [N]})
// and runtime flags ("kw:toxic", value = N). Toxic is an argument-bearing
// keyword (toxic N), so it is never placed onto the valueless
// GrantedAbilities string slice — the until-EOT grant whitelist in
// mod_tail_grant_keyword_eot_r63.go deliberately excludes it.
func HasToxic(p *Permanent) (bool, int) {
	if p == nil {
		return false, 0
	}
	// 1) AST-declared keywords.
	if p.Card != nil && p.Card.AST != nil {
		for _, ab := range p.Card.AST.Abilities {
			kw, ok := ab.(*gameast.Keyword)
			if !ok {
				continue
			}
			if strings.ToLower(strings.TrimSpace(kw.Name)) == "toxic" {
				n := 1 // default toxic 1
				if len(kw.Args) > 0 {
					switch v := kw.Args[0].(type) {
					case float64:
						n = int(v)
					case int:
						n = v
					}
				}
				return true, n
			}
		}
	}
	// 2) Runtime flag — "kw:toxic" with value = N.
	if p.Flags != nil {
		if n, ok := p.Flags["kw:toxic"]; ok && n > 0 {
			return true, n
		}
	}
	return false, 0
}

// cardHasEveryTypeWord: each word is one of the card's types, supertypes
// or subtypes (from Types or the type line), compared as whole words.
func cardHasEveryTypeWord(c *Card, words []string) bool {
	have := map[string]bool{}
	for _, t := range c.Types {
		have[strings.ToLower(t)] = true
	}
	for _, w := range strings.Fields(strings.ToLower(strings.ReplaceAll(c.TypeLine, "—", " "))) {
		have[w] = true
	}
	for _, w := range words {
		if !have[w] {
			return false
		}
	}
	return true
}
