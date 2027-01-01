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
	reThatPlayerMayPay           = regexp.MustCompile(`^(?:that player|they) may pay \{(\d+)\}$`)
	reUnlessThatPlayerPays       = regexp.MustCompile(`^(that player .+?|(?:you )?draw a card) unless (?:they|that player) pays? \{(\d+|x)\}(,? where x is (?:this creature's power|its mana value))?$`)
)

// thatPlayerMayPayAmount matches "that player may pay {N}".
func thatPlayerMayPayAmount(raw string) (int, bool) {
	m := reThatPlayerMayPay.FindStringSubmatch(normalizeUnlessRaw(raw))
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil
}

func normalizeUnlessRaw(raw string) string {
	return strings.TrimRight(strings.ToLower(strings.TrimSpace(raw)), ". ")
}

// thatPlayerMayPayReports: a residual "that player may pay {N}" reports
// to the next sentence's "if the player does / doesn't" gate.
func thatPlayerMayPayReports(e *gameast.ModificationEffect) bool {
	if e == nil || (e.ModKind != "parsed_effect_residual" && e.ModKind != "untyped_effect") {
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
	if n, ok := thatPlayerMayPayAmount(low); ok {
		payer, ok := thatPlayerEventSeat(gs)
		if !ok {
			return false
		}
		offer := UnlessPayOffer{Source: sourceName(src), SourceSeat: controllerSeat(src), Amount: n, Stake: StakeEffect}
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
	m := reUnlessThatPlayerPays.FindStringSubmatch(low)
	if m == nil {
		return false
	}
	payer, ok := thatPlayerEventSeat(gs)
	if !ok {
		return false
	}
	var n int
	switch {
	case m[2] == "x" && strings.HasSuffix(m[3], "its mana value") && auraX >= 0:
		// "{X}, where X is its mana value" (Soul Tithe): the enchanted
		// permanent's.
		n = auraX
	case m[2] == "x" && m[3] != "" && strings.Contains(m[3], "power"):
		// "{X}, where X is this creature's power" (Esper Sentinel).
		n = max(src.Power(), 0)
	case m[2] == "x":
		return false
	default:
		var err error
		if n, err = strconv.Atoi(m[2]); err != nil {
			return false
		}
	}
	body := strings.TrimSpace(m[1])
	if OfferUnlessPayment(gs, payer, UnlessPayOffer{
		Source: sourceName(src), SourceSeat: controllerSeat(src), Amount: n, Stake: StakeEffect, Effect: body,
	}) {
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
