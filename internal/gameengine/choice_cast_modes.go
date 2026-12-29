package gameengine

import (
	"sort"

	"github.com/hexdek/hexdek/internal/gameast"
)

// choice_cast_modes.go — modal spells whose body is a Choice (the
// orphan-header modal spells: Mystic Confluence and the other Confluences,
// the Will cycle, Inscriptions, See Double, ...; spell_orphan_modal.go)
// chose their modes when they RESOLVED, through resolveChoice. Modes are
// chosen as the spell is cast (CR 700.2a, 601.2b), and a counter mode's
// spell is chosen then too: #1696 did this for modal text spells (Cryptic
// Command); this does it for Choice bodies.
//
// CastSpell picks the option indices with the same Hat loop resolveChoice
// uses and stamps them, with the spell a counter mode is aimed at, on the
// stack item. resolveChoice then runs exactly those options; a counter
// option whose spell is gone or already countered does nothing (CR
// 608.2b).

const (
	costMetaChoiceNode    = "choice_node"
	costMetaChoiceModes   = "choice_modes"
	costMetaChoiceCounter = "choice_counter_target"
)

// castChoiceNode returns the Choice a spell body resolves through: the
// body itself, or the branch of a "you may choose both instead"
// Conditional its condition selects now.
func castChoiceNode(gs *GameState, src *Permanent, eff gameast.Effect) *gameast.Choice {
	switch e := eff.(type) {
	case *gameast.Choice:
		return e
	case *gameast.Conditional:
		bc, ok1 := e.Body.(*gameast.Choice)
		ec, ok2 := e.ElseBody.(*gameast.Choice)
		if !ok1 || !ok2 {
			return nil
		}
		if evalCondition(gs, src, e.Condition) {
			return bc
		}
		return ec
	}
	return nil
}

// chooseChoiceIndices picks e's options for seatIdx through the Hat, in
// printed order; with no Hat, the first N.
func chooseChoiceIndices(gs *GameState, seatIdx int, src *Permanent, e *gameast.Choice) []int {
	if e == nil || len(e.Options) == 0 {
		return nil
	}
	pick, _ := evalNumber(gs, src, &e.Pick)
	if pick < 1 {
		pick = 1
	}
	if pick > len(e.Options) {
		pick = len(e.Options)
	}
	// Only modes with legal targets can be chosen (choice_mode_legality.go).
	var card *Card
	if src != nil {
		card = src.Card
	}
	legal := legalChoiceOptions(gs, seatIdx, card, e)
	if len(legal) == 0 {
		return nil
	}
	if pick > len(legal) {
		pick = len(legal)
	}
	// "Choose one or more": every mode that hits an opponent.
	if e.OrMore {
		if all := worthwhileOptions(gs, src, e, legal); len(all) > 0 {
			return all
		}
	}
	var chosen []int
	if seatIdx >= 0 && seatIdx < len(gs.Seats) && gs.Seats[seatIdx] != nil && gs.Seats[seatIdx].Hat != nil {
		hat := gs.Seats[seatIdx].Hat
		var remaining []gameast.Effect
		var remainingIdx []int
		for _, i := range legal {
			remaining = append(remaining, e.Options[i])
			remainingIdx = append(remainingIdx, i)
		}
		for len(chosen) < pick && len(remaining) > 0 {
			local := hat.ChooseMode(gs, seatIdx, remaining)
			if local < 0 || local >= len(remaining) {
				break
			}
			chosen = append(chosen, remainingIdx[local])
			remaining = append(remaining[:local], remaining[local+1:]...)
			remainingIdx = append(remainingIdx[:local], remainingIdx[local+1:]...)
		}
	}
	if len(chosen) == 0 {
		chosen = append(chosen, legal[:pick]...)
	}
	sort.Ints(chosen)
	return chosen
}

// stampChoiceCastModes records a Choice-bodied spell's cast-time choice on
// its stack item.
func stampChoiceCastModes(gs *GameState, seatIdx int, card *Card, item *StackItem) {
	if gs == nil || item == nil || card == nil || !(cardHasType(card, "instant") || cardHasType(card, "sorcery")) {
		return
	}
	src := &Permanent{Card: card, Controller: seatIdx, Owner: seatIdx, Flags: map[string]int{}}
	node := castChoiceNode(gs, src, item.Effect)
	if node == nil {
		return
	}
	chosen := chooseChoiceIndices(gs, seatIdx, src, node)
	if item.CostMeta == nil {
		item.CostMeta = map[string]interface{}{}
	}
	item.CostMeta[costMetaChoiceNode] = node
	item.CostMeta[costMetaChoiceModes] = chosen
	for _, i := range chosen {
		if _, ok := node.Options[i].(*gameast.CounterSpell); ok {
			if top := topCounterableSpell(gs, seatIdx); top != nil {
				item.CostMeta[costMetaChoiceCounter] = top
			}
			break
		}
	}
	gs.LogEvent(Event{
		Kind:   "modal_modes_chosen",
		Seat:   seatIdx,
		Source: card.DisplayName(),
		Details: map[string]interface{}{
			"modes": chosen,
			"rule":  "700.2a",
		},
	})
}

// lockedChoiceModes returns the cast-time choice for e when the resolving
// spell carries one for this Choice node.
func lockedChoiceModes(gs *GameState, e *gameast.Choice) ([]int, *StackItem, bool) {
	if gs == nil || e == nil || len(gs.resolvingItems) == 0 {
		return nil, nil, false
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil || it.CostMeta == nil {
		return nil, nil, false
	}
	node, _ := it.CostMeta[costMetaChoiceNode].(*gameast.Choice)
	if node != e {
		return nil, nil, false
	}
	chosen, ok := it.CostMeta[costMetaChoiceModes].([]int)
	if !ok {
		return nil, nil, false
	}
	target, _ := it.CostMeta[costMetaChoiceCounter].(*StackItem)
	return chosen, target, true
}

// resolveLockedChoice runs the cast-time-chosen options of e.
func resolveLockedChoice(gs *GameState, src *Permanent, e *gameast.Choice, chosen []int, counterTarget *StackItem) {
	for _, i := range chosen {
		if i < 0 || i >= len(e.Options) {
			continue
		}
		if _, ok := e.Options[i].(*gameast.CounterSpell); ok {
			if counterTarget == nil || counterTarget.Countered || !stackHoldsItem(gs, counterTarget) {
				gs.LogEvent(Event{Kind: "modal_mode_fizzled", Seat: controllerSeat(src), Source: sourceName(src),
					Details: map[string]interface{}{"mode": "counter", "rule": "608.2b"}})
				continue
			}
			counterTarget.Countered = true
			gs.LogEvent(Event{Kind: "counter", Seat: controllerSeat(src), Source: sourceName(src),
				Details: map[string]interface{}{"via": "modal_choice", "target_card": counterTarget.Card.DisplayName()}})
			continue
		}
		ResolveEffect(gs, src, e.Options[i])
	}
}

// worthwhileOptions keeps the legal options of a "choose one or more" spell
// that are not a removal mode with only the caster's own permanents to hit.
func worthwhileOptions(gs *GameState, src *Permanent, e *gameast.Choice, legal []int) []int {
	var out []int
	for _, i := range legal {
		if d, ok := e.Options[i].(*gameast.Destroy); ok {
			hits := false
			for _, t := range PickTargetHarmful(gs, src, d.Target) {
				hits = hits || t.Permanent != nil && src != nil && t.Permanent.Controller != src.Controller
			}
			if !hits {
				continue
			}
		}
		out = append(out, i)
	}
	return out
}
