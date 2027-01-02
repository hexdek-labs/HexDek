package gameengine

// combat_defense.go — an instant-speed answer during an opponent's
// declare attackers step.
//
// PriorityRound returns at once when the stack is empty, so a defending
// player never had a window to cast Fog, remove an attacker or flash in a
// blocker before blocks (MAS decision boards: new-fog-to-live,
// path-the-attacker, protection-to-live, new-flash-blocker ...). After the
// attack triggers resolve, each player being attacked whose Hat implements
// CombatDefenseChooser is offered its instant-speed cards it can pay for.
// The cast goes through FundManaForCost and CastSpell, so timing, costs,
// targets and the stack are the ordinary ones (CR 117.3a: the active
// player receives priority at the beginning of the step; CR 117.3d: when
// it passes, the next player in turn order receives priority).

// CombatDefenseChooser is an optional Hat decision: given the instant-
// speed cards seatIdx can pay for right now, pick one to cast (and its
// targets, nil to let the engine announce them), or nil to pass.
//
// Implementations MUST NOT mutate gs.
type CombatDefenseChooser interface {
	ChooseCombatDefense(gs *GameState, seatIdx int, options []*Card) (*Card, []Target)
}

// offerCombatDefense runs the window for every player an attacker is
// attacking, in APNAP order.
func offerCombatDefense(gs *GameState, attackerSeat int) {
	if gs == nil {
		return
	}
	attacked := map[int]bool{}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p != nil && p.IsAttacking() {
				if d, ok := AttackerDefender(p); ok {
					attacked[d] = true
				}
			}
		}
	}
	for _, seatIdx := range APNAPOrder(gs) {
		if seatIdx == attackerSeat || !attacked[seatIdx] || gs.CheckEnd() {
			continue
		}
		seat := gs.Seats[seatIdx]
		if seat == nil || seat.Lost || seat.LeftGame {
			continue
		}
		chooser, ok := seat.Hat.(CombatDefenseChooser)
		if !ok || chooser == nil {
			continue
		}
		est := AvailableResponseManaEstimate(gs, seat)
		var options []*Card
		for _, c := range seat.Hand {
			if c == nil || !legalityCardIsInstantSpeed(c) || cardHasType(c, "land") {
				continue
			}
			if CanPayCounterResponse(est, c, CalculateTotalCost(gs, c, seatIdx), false) {
				options = append(options, c)
			}
		}
		if len(options) == 0 {
			continue
		}
		card, targets := chooser.ChooseCombatDefense(gs, seatIdx, options)
		if card == nil {
			continue
		}
		cost := CalculateTotalCost(gs, card, seatIdx)
		if !FundManaForCost(gs, seat, card.ManaCostString, cost, card) {
			continue
		}
		if err := CastSpell(gs, seatIdx, card, targets); err != nil {
			gs.LogEvent(Event{Kind: "combat_defense_failed", Seat: seatIdx, Source: card.DisplayName(),
				Details: map[string]interface{}{"reason": err.Error()}})
			continue
		}
		StateBasedActions(gs)
	}
}

// LegalSpellTargets lists the permanents card could target as it is cast
// by seatIdx, for a spell whose effect has one required permanent target
// (destroy / exile / bounce / pump ...); nil otherwise.
func LegalSpellTargets(gs *GameState, seatIdx int, card *Card) []Target {
	if gs == nil || card == nil {
		return nil
	}
	eff := collectSpellEffect(card)
	if eff == nil {
		return nil
	}
	probe := &StackItem{Controller: seatIdx, Card: card, Effect: eff}
	f, _, ok := announceSpellTargetSpec(probe)
	if !ok || isPlayerFilter(f) || isAnyTargetShape(f) {
		return nil
	}
	src := &Permanent{Card: card, Controller: seatIdx, Owner: card.Owner, Flags: map[string]int{}}
	return legalSinglePermanentTargets(gs, f, seatIdx, src)
}
