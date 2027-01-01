package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// unless_pay_residual.go — the printed sentences where a trigger makes
// ANOTHER player choose whether to pay, read off the exporter's residual
// text and decided through OfferUnlessPayment (unless_pay_offer.go):
//
//	Smothering Tithe    "that player may pay {2}. If the player doesn't,
//	                     you create a Treasure token."
//	Horn of Plenty      "they may pay {1}. If they do, they draw a card."
//	Aether Barrier      "that player sacrifices a permanent of their choice
//	                     unless they pay {1}."
//	Isolation Cell      "that player loses 2 life unless they pay {2}."
//	Esper Sentinel      "draw a card unless that player pays {X}, where X
//	                     is this creature's power."
//
// "That player" / "they" is the trigger's event player (the drawer, the
// caster, the controller of the creature that entered). The "may pay"
// form reports paid / not paid to the "if the player does / doesn't"
// sentence after it (prior_action_tail.go); the "unless" form runs its
// effect only when the player didn't pay. The "unless" form is read only
// when "that player" is also the effect's subject; "that creature's
// controller ... unless they pay" (Death Charmer, Seizures) needs the
// creature's controller, not the event player, and is left alone.

var (
	reEnchantedControllerRemnant = regexp.MustCompile(`^enchanted (?:creature|land|enchantment|artifact|permanent)'s controller, (.+)$`)
	reThatPlayerMayPay           = regexp.MustCompile(`^(?:that player|they) may pay (?:((?:\{[0-9wubrgc]\})+)|(\d+) life)(?: or (\d+) life)?$`)
	reUnlessPays                 = regexp.MustCompile(`^(.+?) unless (they|that player|that opponent|target opponent|any player|that creature's controller|its controller) pays? (.+)$`)
	reUnlessCost                 = regexp.MustCompile(`^(?:\{(\d+|x)\}(?: or (\d+) life)?|(\d+) life)(,? where x is (?:this creature's power|its mana value))?$`)
)

// thatPlayerMayPayAmount matches "that player may pay {N}" (mana) or
// "that player may pay N life" (life).
func thatPlayerMayPayAmount(raw string) (int, bool) {
	o, ok := thatPlayerMayPayOffer(raw)
	return o.Amount + o.Life, ok
}

// thatPlayerMayPayOffer reads "that player may pay {2}", "... {R}{R} or 2
// life" (Emberwilde Djinn), "... 2 life" into an offer's cost.
func thatPlayerMayPayOffer(raw string) (UnlessPayOffer, bool) {
	m := reThatPlayerMayPay.FindStringSubmatch(normalizeUnlessRaw(raw))
	if m == nil {
		return UnlessPayOffer{}, false
	}
	var o UnlessPayOffer
	if m[2] != "" {
		o.Life, _ = strconv.Atoi(m[2])
		return o, true
	}
	o.Amount = cmcFromManaCostString(m[1])
	if activationHasColoredPips(m[1]) {
		o.ManaCost = strings.ToUpper(m[1])
	}
	if m[3] != "" {
		o.Life, _ = strconv.Atoi(m[3])
		o.EitherCost = true
	}
	return o, true
}

func normalizeUnlessRaw(raw string) string {
	return strings.TrimRight(strings.ToLower(strings.TrimSpace(raw)), ". ")
}

// thatPlayerMayPayReports: a residual "that player may pay {N}" reports
// to the next sentence's "if the player does / doesn't" gate.
func thatPlayerMayPayReports(e *gameast.ModificationEffect) bool {
	if e == nil || (e.ModKind != "parsed_effect_residual" && e.ModKind != "untyped_effect" && e.ModKind != "parsed_tail") {
		return false
	}
	raw := normalizeUnlessRaw(modArgString(e.Args, 0))
	if m := reEnchantedControllerRemnant.FindStringSubmatch(raw); m != nil {
		raw = m[1]
	}
	_, ok := thatPlayerMayPayAmount(raw)
	return ok
}

// mayPayTail finds the "if the player does / doesn't, <body>" sentence
// printed after a "that player may pay" on the source's card.
func mayPayTail(src *Permanent) (affirm bool, body string, ok bool) {
	if src == nil || src.Card == nil || src.Card.AST == nil {
		return false, "", false
	}
	for _, ab := range src.Card.AST.Abilities {
		st, isSt := ab.(*gameast.Static)
		if !isSt || st.Modification == nil || st.Modification.ModKind != "if_intervening_tail" || len(st.Modification.Args) < 2 {
			continue
		}
		subject, aff, isPrev := prevActionResponseArg(st.Modification.Args[0])
		if !isPrev {
			continue
		}
		switch subject {
		case "they", "that_player", "the_player":
		default:
			continue
		}
		b, _ := st.Modification.Args[1].(string)
		return aff, b, b != ""
	}
	return false, "", false
}

// resolveUnlessPayResidual resolves the two shapes above. It returns false
// (touching nothing) for any other text, or when no event player is known.
func resolveUnlessPayResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || src == nil {
		return false
	}
	low := normalizeUnlessRaw(raw)
	// "At the beginning of the upkeep of enchanted creature's controller,
	// that player ..." (Power Taint, Slow Motion, Soul Tithe, Mind Whip,
	// Paralyze): stripEnchantedControllerRemnant binds that player and
	// the enchanted permanent; "its mana value" is the latter's.
	auraX := -1
	if rest, ok := stripEnchantedControllerRemnant(gs, src, low); ok {
		low = rest
	}
	if ep := resolvingTriggerEventPerm(gs); ep != nil && ep == src.AttachedTo {
		auraX = ep.ManaValue()
	}
	// "may choose any number of tapped ... creatures ... and pay {N} for
	// each" (Mudslide; unless_pay_per_creature.go).
	if resolvePayPerTappedCreature(gs, src, low) {
		return true
	}
	if cost, ok := thatPlayerMayPayOffer(low); ok {
		payer, ok := thatPlayerEventSeat(gs)
		if !ok {
			return false
		}
		offer := cost
		offer.Source, offer.SourceSeat, offer.Stake = sourceName(src), controllerSeat(src), StakeEffect
		if affirm, body, ok := mayPayTail(src); ok {
			offer.Effect = body
			if affirm {
				offer.Stake = StakeForgoBenefit
			}
		}
		paid := OfferUnlessPayment(gs, payer, offer)
		reportEffectOutcome(gs, paid)
		return true
	}
	m := reUnlessPays.FindStringSubmatch(low)
	if m == nil {
		return false
	}
	body, who, costText := strings.TrimSpace(m[1]), m[2], m[3]
	cm := reUnlessCost.FindStringSubmatch(costText)
	if cm == nil {
		return false
	}
	offer := UnlessPayOffer{Source: sourceName(src), SourceSeat: controllerSeat(src), Stake: StakeEffect, Effect: body}
	switch {
	case cm[3] != "":
		offer.Life, _ = strconv.Atoi(cm[3])
	case cm[1] == "x" && strings.HasSuffix(cm[4], "its mana value") && auraX >= 0:
		// "{X}, where X is its mana value" (Soul Tithe): the enchanted
		// permanent's.
		offer.Amount = auraX
	case cm[1] == "x" && strings.Contains(cm[4], "power"):
		// "{X}, where X is this creature's power" (Esper Sentinel).
		offer.Amount = max(src.Power(), 0)
	case cm[1] == "x":
		// "{X}" with no definition: the resolving spell's X (Soul Strings).
		sp := currentResolvingSpell(gs, src)
		if sp == nil {
			return false
		}
		offer.Amount = sp.ChosenX
	default:
		offer.Amount, _ = strconv.Atoi(cm[1])
		if cm[2] != "" {
			// "{1} or 1 life" (Erosion): either pays.
			offer.Life, _ = strconv.Atoi(cm[2])
			offer.EitherCost = true
		}
	}
	// "that creature's controller loses 2 life unless they pay {2}"
	// (Death Charmer), "you gain 2 life unless that creature's controller
	// pays {2}" (Soul Charmer), "this aura deals 3 damage to that
	// creature's controller unless that player pays {3}" (Seizures),
	// "return target creature to its owner's hand unless its controller
	// pays {1}" (Erratic Portal, Crystal Shard): the payer is the
	// controller of the trigger's event creature or the ability's target,
	// bound as "that player".
	if who == "that creature's controller" || who == "its controller" || strings.Contains(body, "that creature's controller") {
		obj := unlessCreatureObject(gs, src)
		if obj == nil || !bindResolvingEventObject(gs, obj.Controller, obj) {
			return false
		}
		body = strings.ReplaceAll(body, "that creature's controller", "that player")
		who = "that creature's controller"
	}
	var payers []int
	switch who {
	case "that creature's controller":
		seat, ok := thatPlayerEventSeat(gs)
		if !ok {
			return false
		}
		payers = []int{seat}
	case "they", "that player":
		// "target player discards their hand unless they pay 7 life"
		// (Tyrannize): the caster targets the opponent least able to pay,
		// who is then "that player".
		if rest, ok := strings.CutPrefix(body, "target player "); ok {
			seat, ok := unlessTargetOpponent(gs, controllerSeat(src), offer)
			if !ok || !bindResolvingEventObject(gs, seat, nil) {
				return false
			}
			body = "that player " + rest
		}
		// The effect must be the event player's (or act on the event
		// object an Aura trigger bound); "that creature's controller
		// ... unless they pay" names another player.
		auraBound := auraX >= 0
		if !auraBound && !strings.HasPrefix(body, "that player ") && body != "draw a card" && body != "you draw a card" {
			return false
		}
		seat, ok := thatPlayerEventSeat(gs)
		if !ok {
			return false
		}
		payers = []int{seat}
	case "that opponent":
		// "put that card onto the battlefield under your control unless
		// that opponent pays 3 life" (Prince of Thralls).
		seat, ok := thatPlayerEventSeat(gs)
		if !ok || seat == controllerSeat(src) {
			return false
		}
		payers = []int{seat}
	case "target opponent":
		// "return it to your hand unless target opponent pays 3 life"
		// (Athreos): the controller targets the opponent least able to
		// pay.
		seat, ok := unlessTargetOpponent(gs, controllerSeat(src), offer)
		if !ok {
			return false
		}
		payers = []int{seat}
	case "any player":
		// "unless any player pays {2}" (Wild Might, Rhystic Shield,
		// Soul Strings, Aether Rift): each other player in turn order
		// may pay; the first who does stops it.
		payers = otherPlayersInTurnOrder(gs, controllerSeat(src))
	}
	paid := false
	for _, seat := range payers {
		if OfferUnlessPayment(gs, seat, offer) {
			paid = true
			break
		}
	}
	if paid {
		return true
	}
	if !resolveResidualByText(gs, src, body) {
		gs.LogEvent(Event{
			Kind:   "parsed_effect_residual",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"raw":    body,
				"reason": "unless_not_paid_body_unresolved",
			},
		})
	}
	return true
}

// unlessCreatureObject is "that creature" of an unless sentence: the
// resolving trigger's event object, else the resolving ability's or
// spell's first permanent target.
func unlessCreatureObject(gs *GameState, src *Permanent) *Permanent {
	if p := resolvingTriggerEventPerm(gs); p != nil {
		return p
	}
	if len(gs.resolvingItems) == 0 {
		return nil
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil {
		return nil
	}
	for _, t := range it.Targets {
		if t.Kind == TargetKindPermanent && t.Permanent != nil {
			return t.Permanent
		}
	}
	// "Whenever enchanted creature becomes tapped, ... that creature's
	// controller" (Seizures).
	if src != nil && src.AttachedTo != nil {
		return src.AttachedTo
	}
	return nil
}

// otherPlayersInTurnOrder lists the living players after seat in turn
// order (seat itself excluded).
func otherPlayersInTurnOrder(gs *GameState, seat int) []int {
	var out []int
	n := len(gs.Seats)
	for i := 1; i < n; i++ {
		s := (seat + i + n) % n
		if gs.Seats[s] != nil && !gs.Seats[s].Lost {
			out = append(out, s)
		}
	}
	return out
}

// unlessTargetOpponent picks the opponent a controller targets with
// "unless target opponent pays": one who can't pay if any, else the one
// with the least life.
func unlessTargetOpponent(gs *GameState, controller int, offer UnlessPayOffer) (int, bool) {
	best, bestLife := -1, 0
	for _, s := range otherPlayersInTurnOrder(gs, controller) {
		if !unlessOfferAffordable(gs, s, offer) {
			return s, true
		}
		if best < 0 || gs.Seats[s].Life < bestLife {
			best, bestLife = s, gs.Seats[s].Life
		}
	}
	return best, best >= 0
}

var reStakeLifeN = regexp.MustCompile(`(?:loses?|deals?) (\d+) (?:life|damage)`)

// stakeEffectValue is a rough mana value of the printed effect text.
func stakeEffectValue(effect string) int {
	e := strings.ToLower(effect)
	switch {
	case strings.Contains(e, "gain control"), strings.Contains(e, "onto the battlefield under your control"):
		return 5
	case strings.Contains(e, "sacrifice"), strings.Contains(e, "destroy"), strings.Contains(e, "exile"),
		strings.Contains(e, "to its owner's hand"), strings.Contains(e, "to their owner's hand"):
		return 3
	case strings.Contains(e, "discards"), strings.Contains(e, "draw"):
		return 2
	}
	if m := reStakeLifeN.FindStringSubmatch(e); m != nil {
		n, _ := strconv.Atoi(m[1])
		return max(1, n/2)
	}
	return 1
}

// bindResolvingEventObject records seat and perm as the resolving
// trigger's event player and object, for "that player" / "that creature"
// / "it" in this and the following sentences. A trigger that already
// recorded a different event player is left alone (reports false).
func bindResolvingEventObject(gs *GameState, seat int, perm *Permanent) bool {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return false
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil {
		return false
	}
	if it.HasEventCtx && it.EventSeat >= 0 && it.EventSeat != seat {
		return false
	}
	it.HasEventCtx = true
	it.EventSeat = seat
	it.EventPerm = perm
	return true
}

// stripEnchantedControllerRemnant removes the "enchanted creature's
// controller, " the exporter leaves in front of an "at the beginning of
// the upkeep of enchanted creature's controller, <sentence>" effect and
// binds that player and the enchanted permanent as the trigger's event
// player and object (~30 Auras: Apathy, Cursed Land, Feedback, Power
// Taint, Slow Motion, Unstable Mutation ...).
func stripEnchantedControllerRemnant(gs *GameState, src *Permanent, low string) (string, bool) {
	m := reEnchantedControllerRemnant.FindStringSubmatch(low)
	if m == nil || src == nil {
		return low, false
	}
	host := src.AttachedTo
	if host == nil || host.Controller < 0 || host.Controller >= len(gs.Seats) {
		return low, false
	}
	if !bindResolvingEventObject(gs, host.Controller, host) {
		return low, false
	}
	return m[1], true
}
