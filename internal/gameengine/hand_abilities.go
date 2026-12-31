package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// hand_abilities.go — activated abilities that work while the card is in
// its owner's hand (CR 602.2, 113.6):
//
//   - "Exile this card from your hand: Add {R}." (Simian / Elvish Spirit
//     Guide) and "{2}, Exile this card from your hand: ..." — a cost that
//     exiles the card itself from the hand.
//   - Transmute (CR 702.53a): "[Cost], Discard this card: Search your
//     library for a card with the same mana value as the discarded card,
//     reveal that card, and put it into your hand. Then shuffle your
//     library. Activate only as a sorcery."
//
// The engine activated abilities of permanents only, so these cards could
// never use the ability their text is about.

// handExileAbility returns the card's activated ability whose cost exiles
// the card from its owner's hand, and its index.
func handExileAbility(card *Card) (*gameast.Activated, int) {
	if card == nil || card.AST == nil {
		return nil, -1
	}
	for i, ab := range card.AST.Abilities {
		a, ok := ab.(*gameast.Activated)
		if !ok || a.Effect == nil || !a.Cost.ExileSelf {
			continue
		}
		cost := strings.ToLower(a.Raw)
		if j := strings.Index(cost, ":"); j >= 0 {
			cost = cost[:j]
		}
		if strings.Contains(cost, "from your hand") {
			return a, i
		}
	}
	return nil, -1
}

// HasHandExileAbility reports a "..., exile this card from your hand: ..."
// ability.
func HasHandExileAbility(card *Card) bool {
	a, _ := handExileAbility(card)
	return a != nil
}

func cardInHand(seat *Seat, card *Card) bool {
	for _, c := range seat.Hand {
		if c == card {
			return true
		}
	}
	return false
}

// ActivateHandExileAbility activates the card's "exile this card from your
// hand" ability: pays any mana part, exiles the card (the cost), then a
// mana ability resolves at once (CR 605.3a) and any other ability goes on
// the stack.
func ActivateHandExileAbility(gs *GameState, seatIdx int, card *Card) error {
	if gs == nil || card == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return &CastError{Reason: "invalid"}
	}
	seat := gs.Seats[seatIdx]
	ab, idx := handExileAbility(card)
	if ab == nil {
		return &CastError{Reason: "no_hand_ability"}
	}
	if !cardInHand(seat, card) {
		return &CastError{Reason: "card_not_in_hand"}
	}
	if ab.Cost.Mana != nil {
		if cost := manaCostString(ab.Cost.Mana); cost != "" {
			if !FundAndPayManaCost(gs, seat, cost, "activation_cost", card.DisplayName()) {
				return &CastError{Reason: "insufficient_mana"}
			}
		}
	}
	MoveCard(gs, card, seatIdx, "hand", "exile", "activation_cost")
	gs.LogEvent(Event{
		Kind: "activate_ability", Seat: seatIdx, Source: card.DisplayName(),
		Details: map[string]interface{}{"ability_idx": idx, "zone": "hand", "rule": "602.2"},
	})
	if isManaEffect(ab.Effect) {
		src := &Permanent{Card: card, Controller: seatIdx, Owner: card.Owner, Flags: map[string]int{}, Counters: map[string]int{}}
		ResolveEffect(gs, src, ab.Effect)
		return nil
	}
	PushStackItem(gs, &StackItem{Card: card, Controller: seatIdx, Kind: "activated", CastZone: ZoneHand, Effect: ab.Effect, AbilityIdx: idx})
	return nil
}

func isManaEffect(e gameast.Effect) bool {
	_, ok := e.(*gameast.AddMana)
	return ok
}

func manaCostString(mc *gameast.ManaCost) string {
	if mc == nil {
		return ""
	}
	var b strings.Builder
	for _, s := range mc.Symbols {
		b.WriteString(strings.ToUpper(s.Raw))
	}
	return b.String()
}

// TransmuteCost is the card's transmute cost ("{1}{U}{U}"), or "".
func TransmuteCost(card *Card) string {
	if card == nil || card.AST == nil {
		return ""
	}
	for _, ab := range card.AST.Abilities {
		k, ok := ab.(*gameast.Keyword)
		if !ok || !strings.EqualFold(strings.TrimSpace(k.Name), "transmute") || len(k.Args) == 0 {
			continue
		}
		if s, _ := k.Args[0].(string); strings.HasPrefix(strings.TrimSpace(s), "{") {
			return strings.ToUpper(strings.TrimSpace(s))
		}
	}
	return ""
}

// ActivateTransmute activates transmute (CR 702.53a): sorcery speed; pay
// the cost and discard the card; the ability searches the library for a
// card with the same mana value, reveals it and puts it into the hand,
// then shuffles.
func ActivateTransmute(gs *GameState, seatIdx int, card *Card) error {
	if gs == nil || card == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return &CastError{Reason: "invalid"}
	}
	seat := gs.Seats[seatIdx]
	cost := TransmuteCost(card)
	if cost == "" {
		return &CastError{Reason: "no_transmute"}
	}
	if !cardInHand(seat, card) {
		return &CastError{Reason: "card_not_in_hand"}
	}
	if !sorceryTimingNow(gs, seatIdx) {
		return &CastError{Reason: "sorcery_speed_timing"}
	}
	if !FundAndPayManaCost(gs, seat, cost, "transmute", card.DisplayName()) {
		return &CastError{Reason: "insufficient_mana"}
	}
	mv := ManaCostOf(card)
	DiscardCard(gs, card, seatIdx)
	gs.LogEvent(Event{
		Kind: "activate_ability", Seat: seatIdx, Source: card.DisplayName(),
		Details: map[string]interface{}{"keyword": "transmute", "zone": "hand", "rule": "702.53a"},
	})
	tutor := &gameast.Tutor{
		Query:        gameast.Filter{Base: "card", Quantifier: "one", ManaValueOp: "==", ManaValue: &mv},
		Destination:  "hand",
		Count:        gameast.NumberOrRef{IsInt: true, Int: 1},
		Reveal:       true,
		ShuffleAfter: true,
	}
	PushStackItem(gs, &StackItem{Card: card, Controller: seatIdx, Kind: "activated", CastZone: ZoneHand, Effect: tutor, AbilityIdx: -1})
	return nil
}
