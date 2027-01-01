package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// mode_set_cast.go — the cast side of mode_set_choice.go: a "choose one or
// more" instant or sorcery chooses its modes while it is cast (CR 700.2a)
// and pays escalate for each mode beyond the first (CR 702.120a); an
// entwine spell may choose all its modes for its entwine cost (CR
// 702.42a). Both are paid like any additional cost (CR 601.2f-h). CastSpell calls castModeSet
// after the mana cost, kicker and buyback are paid (the engine's order
// for additional costs) and stamps the result on the stack item through
// stampChoiceCastModes; resolveChoice then runs exactly those modes.

// castModeSetResult is the cast-time mode choice for an or_more Choice.
type castModeSetResult struct {
	node      *gameast.Choice // the Choice body, or nil for a modal text body
	text      string          // the modal text body (entwined text spells)
	chosen    []int
	counter   *StackItem // the spell a chosen text counter mode is aimed at
	extraMana int        // mana paid for the extra modes (escalate, entwine)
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

// entwineCost reads a card's entwine mana cost. Non-mana entwine costs
// (Solar Tide's "sacrifice two lands") are not modelled: ok is false and
// the spell is cast with its normal number of modes.
func entwineCost(card *Card) (modeExtraCost, bool) {
	if card == nil || card.AST == nil {
		return modeExtraCost{}, false
	}
	for _, ab := range card.AST.Abilities {
		if kw, ok := ab.(*gameast.Keyword); ok && strings.EqualFold(kw.Name, "entwine") {
			mana := strings.TrimSpace(firstStringArg(kw.Args))
			if strings.HasPrefix(mana, "{") {
				return modeExtraCost{mana: strings.ToUpper(mana), known: true}, true
			}
			return modeExtraCost{}, false
		}
	}
	return modeExtraCost{}, false
}

// castModeSet chooses (and pays for) the modes of an instant or sorcery
// being cast whose controller picks how many: an or_more Choice
// (escalate), or an entwine spell (a Choice, or a modal text body) whose
// caster chooses to entwine. It returns nil for any other spell, and for
// an entwine spell that isn't entwined, leaving the fixed-number paths
// (stampChoiceCastModes, stampModalCastChoice) unchanged.
func castModeSet(gs *GameState, seatIdx int, card *Card, eff gameast.Effect) *castModeSetResult {
	if gs == nil || card == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil ||
		!(cardHasType(card, "instant") || cardHasType(card, "sorcery")) {
		return nil
	}
	src := &Permanent{Card: card, Controller: seatIdx, Owner: seatIdx, Flags: map[string]int{}}
	node := castChoiceNode(gs, src, eff)
	if node != nil && len(node.Options) > 0 && node.OrMore {
		return castOrMoreModeSet(gs, seatIdx, card, src, node)
	}
	ent, hasEnt := entwineCost(card)
	if !hasEnt {
		return nil
	}
	if node != nil && len(node.Options) > 0 {
		pick, _ := evalNumber(gs, src, &node.Pick)
		req := ModeSetRequest{Card: card, Modes: node.Options, Legal: legalChoiceOptions(gs, seatIdx, card, node)}
		chosen := chooseEntwine(gs, seatIdx, card, req, pick, ent)
		if chosen == nil {
			return nil
		}
		return &castModeSetResult{node: node, chosen: chosen, extraMana: payModeCost(gs, seatIdx, card, ent, 1, "entwine", "702.42a")}
	}
	raw := modalTextSpellBody(card)
	modes, pick, _, ok := parseModalText(raw)
	if !ok {
		return nil
	}
	req := ModeSetRequest{Card: card}
	for i, m := range modes {
		req.Modes = append(req.Modes, &gameast.ModificationEffect{ModKind: "parsed_tail", Args: []interface{}{m}})
		if modalModeLegalAtCast(gs, seatIdx, m) {
			req.Legal = append(req.Legal, i)
		}
	}
	chosen := chooseEntwine(gs, seatIdx, card, req, pick, ent)
	if chosen == nil {
		return nil
	}
	res := &castModeSetResult{text: raw, chosen: chosen, extraMana: payModeCost(gs, seatIdx, card, ent, 1, "entwine", "702.42a")}
	for _, m := range modes {
		if reModeCounter.MatchString(strings.ToLower(m)) {
			res.counter = topCounterableSpell(gs, seatIdx)
		}
	}
	return res
}

// castOrMoreModeSet is castModeSet for an or_more Choice: the caster picks
// how many modes, paying escalate for each beyond the first.
func castOrMoreModeSet(gs *GameState, seatIdx int, card *Card, src *Permanent, node *gameast.Choice) *castModeSetResult {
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
		req.Allowed = func(n int) bool { return canPayModeCost(seat, card, esc, n-1) }
	}
	chosen := chooseModeSet(gs, seatIdx, req)
	res := &castModeSetResult{node: node, chosen: chosen}
	if extra := len(chosen) - 1; hasEsc && extra > 0 {
		res.extraMana = payModeCost(gs, seatIdx, card, esc, extra, "escalate", "702.120a")
	}
	return res
}

// chooseEntwine asks the caster whether to entwine (CR 702.42a: all modes
// instead of pick, for the entwine cost). Returns every mode when they
// entwine, nil otherwise. A mode without legal targets can't be chosen
// (CR 700.2a), so entwining needs every mode legal.
func chooseEntwine(gs *GameState, seatIdx int, card *Card, req ModeSetRequest, pick int, ent modeExtraCost) []int {
	if pick < 1 {
		pick = 1
	}
	n := len(req.Modes)
	if n <= pick || len(req.Legal) != n || !canPayModeCost(gs.Seats[seatIdx], card, ent, 1) {
		return nil
	}
	req.Min, req.Max, req.ExtraCost = pick, n, "entwine"
	req.Allowed = func(k int) bool { return k == pick || k == n }
	if chosen := chooseModeSet(gs, seatIdx, req); len(chosen) == n {
		return chosen
	}
	return nil
}

// canPayModeCost reports whether seat can pay c times times now.
func canPayModeCost(seat *Seat, card *Card, c modeExtraCost, times int) bool {
	if times <= 0 {
		return true
	}
	if !c.known {
		return false
	}
	if c.mana != "" {
		pool := EnsureTypedPool(seat)
		if _, ok := printedManaPayment(*pool, strings.Repeat(c.mana, times), cmcFromManaCostString(c.mana)*times, spellTypeForPool(pool, card)); !ok {
			return false
		}
	}
	if c.discard > 0 {
		others := 0
		for _, h := range seat.Hand {
			if h != nil && h != card {
				others++
			}
		}
		if others < c.discard*times {
			return false
		}
	}
	return true
}

// payModeCost pays c times times (escalate, CR 702.120a; entwine, CR
// 702.42a) and returns the mana spent.
func payModeCost(gs *GameState, seatIdx int, card *Card, c modeExtraCost, times int, reason, rule string) int {
	seat := gs.Seats[seatIdx]
	spent := 0
	if c.mana != "" {
		pool := EnsureTypedPool(seat)
		amount := cmcFromManaCostString(c.mana) * times
		if paid, ok := printedManaPayment(*pool, strings.Repeat(c.mana, times), amount, spellTypeForPool(pool, card)); ok {
			*pool = paid
			seat.ManaPool = pool.Total()
			spent = amount
			gs.LogEvent(Event{
				Kind:   "pay_mana",
				Seat:   seatIdx,
				Amount: amount,
				Source: card.DisplayName(),
				Details: map[string]interface{}{
					"reason": reason,
					"rule":   rule,
					"times":  times,
				},
			})
		}
	}
	if n := c.discard * times; n > 0 {
		final, _ := payDiscardCost(gs, seatIdx, card, n, false)
		gs.LogEvent(Event{
			Kind:    reason + "_discard",
			Seat:    seatIdx,
			Amount:  len(final),
			Source:  card.DisplayName(),
			Details: map[string]interface{}{"rule": rule},
		})
	}
	return spent
}
