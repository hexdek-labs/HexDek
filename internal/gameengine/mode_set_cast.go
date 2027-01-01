package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// mode_set_cast.go — the cast side of mode_set_choice.go: a "choose one or
// more" instant or sorcery chooses its modes while it is cast (CR 700.2a)
// and pays escalate for each mode beyond the first (CR 702.120a; paid
// like any additional cost, CR 601.2f-h). CastSpell calls castModeSet
// after the mana cost, kicker and buyback are paid (the engine's order
// for additional costs) and stamps the result on the stack item through
// stampChoiceCastModes; resolveChoice then runs exactly those modes.

// castModeSetResult is the cast-time mode choice for an or_more Choice.
type castModeSetResult struct {
	node      *gameast.Choice
	chosen    []int
	extraMana int // mana paid for the extra modes (escalate)
}

// modeExtraCost is a modal spell's cost for choosing more modes.
type modeExtraCost struct {
	mana    string // mana per extra mode ("{1}", "{1}{W}")
	discard int    // cards discarded per extra mode ("Escalate—Discard a card")
	known   bool   // false: the card has escalate but its cost isn't modelled
}

// escalateCost reads a card's escalate cost. ok is false for a card
// without escalate.
func escalateCost(card *Card) (modeExtraCost, bool) {
	if card == nil || card.AST == nil {
		return modeExtraCost{}, false
	}
	for _, ab := range card.AST.Abilities {
		switch a := ab.(type) {
		case *gameast.Static:
			if a.Modification == nil {
				continue
			}
			switch a.Modification.ModKind {
			case "keyword_escalate":
				mana := strings.TrimSpace(firstStringArg(a.Modification.Args))
				return modeExtraCost{mana: strings.ToUpper(mana), known: mana != ""}, true
			case "keyword_escalate_nonmana":
				return nonManaEscalate(a.Raw), true
			}
		case *gameast.Keyword:
			if strings.EqualFold(a.Name, "escalate") {
				mana := strings.TrimSpace(firstStringArg(a.Args))
				if strings.HasPrefix(mana, "{") {
					return modeExtraCost{mana: strings.ToUpper(mana), known: true}, true
				}
				return nonManaEscalate(a.Raw), true
			}
		}
	}
	return modeExtraCost{}, false
}

// nonManaEscalate reads "escalate-discard a card" / "escalate—discard a
// card". Other non-mana escalate costs (Collective Effort's "tap an
// untapped creature you control") are not modelled: known stays false
// and only one mode can be chosen.
func nonManaEscalate(raw string) modeExtraCost {
	low := strings.ToLower(raw)
	low = strings.TrimLeft(strings.TrimPrefix(low, "escalate"), " -—–")
	if strings.TrimSpace(strings.TrimSuffix(low, ".")) == "discard a card" {
		return modeExtraCost{discard: 1, known: true}
	}
	return modeExtraCost{}
}

// castModeSet chooses (and pays for) the modes of an or_more instant or
// sorcery being cast. It returns nil for any other spell, leaving the
// fixed-number path (stampChoiceCastModes) unchanged.
func castModeSet(gs *GameState, seatIdx int, card *Card, eff gameast.Effect) *castModeSetResult {
	if gs == nil || card == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil ||
		!(cardHasType(card, "instant") || cardHasType(card, "sorcery")) {
		return nil
	}
	src := &Permanent{Card: card, Controller: seatIdx, Owner: seatIdx, Flags: map[string]int{}}
	node := castChoiceNode(gs, src, eff)
	if node == nil || !node.OrMore || len(node.Options) == 0 {
		return nil
	}
	seat := gs.Seats[seatIdx]
	esc, hasEsc := escalateCost(card)
	req := ModeSetRequest{
		Card:  card,
		Modes: node.Options,
		Legal: legalChoiceOptions(gs, seatIdx, card, node),
		Min:   choiceMinPick(gs, src, node),
		Max:   len(node.Options),
	}
	if hasEsc {
		req.ExtraCost = "escalate"
		req.Allowed = func(n int) bool { return canPayEscalate(seat, card, esc, n-1) }
	}
	chosen := chooseModeSet(gs, seatIdx, req)
	res := &castModeSetResult{node: node, chosen: chosen}
	if extra := len(chosen) - 1; hasEsc && extra > 0 {
		res.extraMana = payEscalate(gs, seatIdx, card, esc, extra)
	}
	return res
}

// canPayEscalate reports whether seat can pay esc extra times now.
func canPayEscalate(seat *Seat, card *Card, esc modeExtraCost, extra int) bool {
	if extra <= 0 {
		return true
	}
	if !esc.known {
		return false
	}
	if esc.mana != "" {
		pool := EnsureTypedPool(seat)
		if _, ok := printedManaPayment(*pool, strings.Repeat(esc.mana, extra), cmcFromManaCostString(esc.mana)*extra, spellTypeForPool(pool, card)); !ok {
			return false
		}
	}
	if esc.discard > 0 {
		others := 0
		for _, h := range seat.Hand {
			if h != nil && h != card {
				others++
			}
		}
		if others < esc.discard*extra {
			return false
		}
	}
	return true
}

// payEscalate pays esc extra times (CR 702.120a) and returns the mana
// spent.
func payEscalate(gs *GameState, seatIdx int, card *Card, esc modeExtraCost, extra int) int {
	seat := gs.Seats[seatIdx]
	spent := 0
	if esc.mana != "" {
		pool := EnsureTypedPool(seat)
		amount := cmcFromManaCostString(esc.mana) * extra
		if paid, ok := printedManaPayment(*pool, strings.Repeat(esc.mana, extra), amount, spellTypeForPool(pool, card)); ok {
			*pool = paid
			seat.ManaPool = pool.Total()
			spent = amount
			gs.LogEvent(Event{
				Kind:   "pay_mana",
				Seat:   seatIdx,
				Amount: amount,
				Source: card.DisplayName(),
				Details: map[string]interface{}{
					"reason": "escalate",
					"rule":   "702.120a",
					"extra":  extra,
				},
			})
		}
	}
	if n := esc.discard * extra; n > 0 {
		final, _ := payDiscardCost(gs, seatIdx, card, n, false)
		gs.LogEvent(Event{
			Kind:    "escalate_discard",
			Seat:    seatIdx,
			Amount:  len(final),
			Source:  card.DisplayName(),
			Details: map[string]interface{}{"rule": "702.120a"},
		})
	}
	return spent
}
