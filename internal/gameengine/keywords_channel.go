package gameengine

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// keywords_channel.go — Channel (Kamigawa: Neon Dynasty 2022) ability word.
// Channel is not a keyword with its own CR rule, but an ability word
// (CR §207.2c). It represents hand-only activated abilities with discard-as-cost.
//
// "Channel — [cost], Discard this card: [effect]" is an activated ability
// that can be activated only from the player's hand. It uses the stack but
// is not a spell. The discard of the card is part of paying the activation
// cost, not part of the effect (so the card hits the graveyard before the
// effect resolves; cards that count graveyards see the discard first).
// Different cards print different Channel effects. The effect itself is
// per-card and dispatched by the per-card handler registry; this file
// plumbs the cost-payment + zone-move scaffolding.
//
// Engine surface:
//
//   - HasChannel(card) bool
//       Detects the Channel keyword on the card's AST.
//
//   - ActivateChannel(gs, seat, cardInHand, channelCost) error
//       Verifies the card is in `seat`'s hand and carries the Channel
//       keyword, that the seat can pay `channelCost` mana, then:
//         1. Pays the mana from seat.ManaPool
//         2. Discards the card via DiscardCard (channel is an ability word, CR §207.2c — discard
//            is part of the cost)
//         3. Pushes a StackItem onto the stack tagged
//            CostMeta["channel_activate"] = true and CastZone "hand"
//            so resolve dispatch + per-card handlers can recognize
//            the activation.
//
// The Channel EFFECT itself is per-card and runs at stack-resolution
// time via the per-card handler registry (e.g. Boseiju's
// destroy-target-permanent). This helper only handles the activation
// scaffolding; the resolution-time effect dispatch happens through the
// same trigger channel any spell uses.

// ---------------------------------------------------------------------------
// HasChannel
// ---------------------------------------------------------------------------

// HasChannel returns true if the card has the channel keyword.
// The parser emits "Channel —" preambles as a Keyword ability with name
// "channel" on the card's AST.
func HasChannel(card *Card) bool {
	if _, idx := channelAbility(card); idx >= 0 {
		return true
	}
	return cardHasKeywordByName(card, "channel")
}

// channelAbility is the card's "Channel — <cost>, Discard this card:
// <effect>" activated ability: the exporter leaves its labelled cost in
// Cost.Extra as "channel - {1}{g}" (the loader lifts the mana into
// Cost.Mana).
func channelAbility(card *Card) (*gameast.Activated, int) {
	if card == nil || card.AST == nil {
		return nil, -1
	}
	for i, ab := range card.AST.Abilities {
		a, ok := ab.(*gameast.Activated)
		if !ok {
			continue
		}
		for _, e := range a.Cost.Extra {
			if strings.HasPrefix(strings.ToLower(strings.TrimSpace(e)), "channel - ") {
				return a, i
			}
		}
	}
	return nil, -1
}

// reAbilityCostsLessEach: "This ability costs {1} less to activate for each
// legendary creature you control" (the Kamigawa channel lands).
var reAbilityCostsLessEach = regexp.MustCompile(`^this ability costs \{(\d+)\} less to activate for each (.+?)\.?$`)

// ChannelManaCost is the mana seatIdx pays to channel card, after its own
// "costs {N} less to activate for each ..." reduction (generic mana only,
// CR 601.2f). ok is false when the card has no channel ability with a
// structured cost.
func ChannelManaCost(gs *GameState, seatIdx int, card *Card) (cost string, total int, ok bool) {
	ab, idx := channelAbility(card)
	if ab == nil || ab.Cost.Mana == nil {
		return "", 0, false
	}
	pips := 0
	generic := 0
	colored := ""
	for _, sym := range ab.Cost.Mana.Symbols {
		switch {
		case sym.Generic > 0:
			generic += sym.Generic
		case sym.Raw != "":
			colored += strings.ToUpper(sym.Raw)
			pips++
		case len(sym.Color) == 1:
			colored += "{" + sym.Color[0] + "}"
			pips++
		}
	}
	if gs != nil && seatIdx >= 0 && seatIdx < len(gs.Seats) {
		src := &Permanent{Card: card, Controller: seatIdx, Owner: card.Owner, Flags: map[string]int{}}
		for j := idx + 1; j < len(card.AST.Abilities); j++ {
			st, isStatic := card.AST.Abilities[j].(*gameast.Static)
			if !isStatic {
				break
			}
			m := reAbilityCostsLessEach.FindStringSubmatch(strings.ToLower(strings.TrimSpace(st.Raw)))
			if m == nil {
				continue
			}
			per, _ := strconv.Atoi(m[1])
			if n, counted := evalCountPhrase(gs, src, m[2]); counted {
				generic -= per * n
			}
		}
	}
	if generic < 0 {
		generic = 0
	}
	if generic > 0 {
		cost = fmt.Sprintf("{%d}", generic)
	}
	return cost + colored, generic + pips, true
}

// ---------------------------------------------------------------------------
// ActivateChannel
// ---------------------------------------------------------------------------

// ActivateChannel runs the hand-only Channel activation for a specific
// card in `seatIdx`'s hand.
//
// Validation (atomic — no mutation happens on failure):
//
//   - card must be non-nil and carry the Channel keyword
//   - card must actually be in seat.Hand (Channel can only activate from hand)
//   - seat must be able to afford channelCost mana
//   - sorcery-speed timing is NOT enforced here — Channel abilities
//     have varied timing windows (Otawara is instant-speed, Boseiju is
//     instant-speed, Cleansing Bolt-style channels could be sorcery-
//     speed). Per-card handlers wrap ActivateChannel and gate timing
//     themselves.
//
// On success:
//
//   - seat.ManaPool decreases by channelCost (logged as a pay_mana event
//     with reason="channel_cost")
//   - The card is moved hand → graveyard via DiscardCard (CR §207.2c (channel is an ability word)
//     — discard is part of the cost; fires the canonical card_discarded
//     trigger so Liliana's Caress, Waste Not, etc. see it)
//   - A StackItem is pushed with CostMeta["channel_activate"] = true,
//     CastZone = "hand", and CostMeta["channel_cost"] = channelCost so
//     resolve.go's ResolveStackTop can dispatch to the appropriate
//     per-card handler and resolution-time observers can filter.
//   - A "channel_activate" log event is emitted.
//   - FireCardTrigger("channel_activated", ctx) fires so per-card
//     handlers receive a structured hook with the card name + cost.
//
// Returns nil on success, a *CastError describing the failure
// otherwise.
func ActivateChannel(gs *GameState, seatIdx int, card *Card, channelCost int) error {
	if gs == nil {
		return &CastError{Reason: "nil_game"}
	}
	if seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return &CastError{Reason: "invalid_seat"}
	}
	seat := gs.Seats[seatIdx]
	if seat == nil {
		return &CastError{Reason: "nil_seat"}
	}
	if card == nil {
		return &CastError{Reason: "nil_card"}
	}
	if !HasChannel(card) {
		return &CastError{Reason: "no_channel_keyword"}
	}
	if channelCost < 0 {
		return &CastError{Reason: "invalid_channel_cost"}
	}
	// Channel activates from HAND. Reject if the card isn't actually in
	// this seat's hand (graveyard / battlefield / stack / exile / library
	// all fail).
	inHand := false
	for _, c := range seat.Hand {
		if c == card {
			inHand = true
			break
		}
	}
	if !inHand {
		return &CastError{Reason: "card_not_in_hand"}
	}
	ab, abIdx := channelAbility(card)
	costStr := ""
	if ab != nil {
		if c, n, ok := ChannelManaCost(gs, seatIdx, card); ok {
			costStr, channelCost = c, n
		}
	}
	if seat.ManaPool < channelCost {
		return &CastError{Reason: "insufficient_mana_for_channel"}
	}
	// The printed effect resolves through the activated-ability path
	// (CR 602.2); its targets are announced before costs are paid
	// (CR 602.2b), and with none legal it can't be activated.
	var announced []Target
	if ab != nil && ab.Effect != nil {
		probe := &StackItem{Card: card, Controller: seatIdx, Kind: "activated", Effect: ab.Effect, AbilityIdx: abIdx}
		if f, eff, ok := announceSpellTargetSpec(probe); ok {
			src := &Permanent{Card: card, Controller: seatIdx, Owner: card.Owner, Flags: map[string]int{}}
			announced = AnnounceTargetsForEffect(gs, src, seatIdx, f, eff)
			if len(announced) == 0 && effectTargets(eff) {
				return &CastError{Reason: "no_legal_channel_target"}
			}
		}
	}
	// Coloured pips are paid with their colour (CR 107.4a).
	if activationHasColoredPips(costStr) {
		p := EnsureTypedPool(seat)
		if !CanSupplyColoredPipsForCost(p, costStr) {
			RerouteFloatFor(gs, seat, costStr)
			p = EnsureTypedPool(seat)
		}
		paid, ok := printedManaPayment(*p, costStr, channelCost, "activated")
		if !ok {
			return &CastError{Reason: "insufficient_colored_mana"}
		}
		*p = paid
	}
	// Drannith Magistrate restricts cast-from-non-hand zones — Channel
	// activates from hand, so it's NOT a Drannith violation. Skip the
	// drannithRestrictsZoneCast gate here.

	name := card.DisplayName()

	// 1. Pay mana cost.
	seat.ManaPool -= channelCost
	SyncManaAfterSpend(seat)
	if channelCost > 0 {
		gs.LogEvent(Event{
			Kind:   "pay_mana",
			Seat:   seatIdx,
			Amount: channelCost,
			Source: name,
			Details: map[string]interface{}{
				"reason": "channel_cost",
				"rule":   "207.2c",
			},
		})
	}

	// 2. Discard the card (part of the cost, not the effect). DiscardCard
	// fires the canonical card_discarded trigger so Madness, Mayhem, and
	// similar discard-driven mechanics see it.
	DiscardCard(gs, card, seatIdx)

	// 3. Push the activation onto the stack. The resolution-time effect
	// is per-card; the per-card handler reads CostMeta["channel_activate"]
	// when dispatching (or hooks the channel_activated FireCardTrigger
	// fan-out directly).
	item := &StackItem{
		Card:       card,
		Controller: seatIdx,
		Kind:       "activated",
		CastZone:   ZoneHand,
		CostMeta: map[string]interface{}{
			"channel_activate": true,
			"channel_cost":     channelCost,
		},
	}
	if ab != nil && ab.Effect != nil {
		item.Effect = ab.Effect
		item.AbilityIdx = abIdx
		item.Targets = announced
	}
	PushStackItem(gs, item)

	gs.LogEvent(Event{
		Kind:   "channel_activate",
		Seat:   seatIdx,
		Source: name,
		Amount: channelCost,
		Details: map[string]interface{}{
			"rule": "207.2c",
		},
	})

	FireCardTrigger(gs, "channel_activated", map[string]interface{}{
		"card":            card,
		"card_name":       name,
		"controller_seat": seatIdx,
		"channel_cost":    channelCost,
	})

	return nil
}
