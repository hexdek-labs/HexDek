package gameengine

import (
	"sort"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// modal_cast_choice.go — modal spells choose their modes as they are cast
// (CR 601.2b, 700.2a), not as they resolve.
//
// A modal instant or sorcery whose whole body exported as one parsed_tail
// text ("choose two — • counter target spell. ; • return target permanent
// to its owner's hand. ; • tap all creatures your opponents control. ;
// • draw a card": Cryptic Command and the rest of the Commands / Charms
// in that shape) was resolved by ResolveModalText, which picked modes when
// the spell resolved: the first N that did something then. A Cryptic cast
// to counter a spell that had already left the stack by the time it
// resolved drew a card and tapped the team instead, and its counter mode
// countered whatever opposing spell was on top at resolution rather than
// the one it was cast at.
//
// Now CastSpell picks the modes (the useful ones in printed order, filled
// up to the required number) and the counter mode's spell, and stamps them
// on the stack item; ResolveModalText runs exactly those modes. A counter
// mode whose spell is gone does nothing (CR 608.2b).

const (
	costMetaModalText    = "modal_text"
	costMetaModalModes   = "modal_modes"
	costMetaModalCounter = "modal_counter_target"
)

// CastModalModes returns the mode indices (0-based, printed order) chosen
// when the modal spell on item was cast, for per_card OnResolve handlers
// that implement a modal spell themselves. ok is false when the cast
// recorded no choice.
func CastModalModes(item *StackItem) ([]int, bool) {
	if item == nil || item.CostMeta == nil {
		return nil, false
	}
	if modes, ok := item.CostMeta[costMetaModalModes].([]int); ok && len(modes) > 0 {
		return modes, true
	}
	modes, ok := item.CostMeta[costMetaChoiceModes].([]int)
	return modes, ok && len(modes) > 0
}

// CastModalCounterTarget returns the spell a counter mode of the modal
// spell on item was aimed at when it was cast, or nil.
func CastModalCounterTarget(item *StackItem) *StackItem {
	if item == nil || item.CostMeta == nil {
		return nil
	}
	if t, ok := item.CostMeta[costMetaModalCounter].(*StackItem); ok && t != nil {
		return t
	}
	t, _ := item.CostMeta[costMetaChoiceCounter].(*StackItem)
	return t
}

// CastModalTargetLegal reports whether the spell a counter mode was aimed
// at can still be countered: it is on the stack and not already countered
// (CR 608.2b).
func CastModalTargetLegal(gs *GameState, target *StackItem) bool {
	return gs != nil && target != nil && !target.Countered && stackHoldsItem(gs, target)
}

// SetCastModalModes records modes (0-based, printed order; a mode may
// repeat when the card allows it) and the spell a counter mode is aimed
// at as the choice made while the modal spell on item was cast (CR
// 601.2b, 700.2a). A per_card modal handler calls it from its OnCast
// handler, which runs while the spell is being cast, so its own policy
// makes the choice and its OnResolve handler carries it out via
// CastModalModes instead of choosing again at resolution.
func SetCastModalModes(gs *GameState, item *StackItem, modes []int, counter *StackItem) {
	if item == nil || len(modes) == 0 {
		return
	}
	chosen := append([]int(nil), modes...)
	sort.Ints(chosen)
	if item.CostMeta == nil {
		item.CostMeta = map[string]interface{}{}
	}
	item.CostMeta[costMetaModalModes] = chosen
	delete(item.CostMeta, costMetaModalCounter)
	if counter != nil {
		item.CostMeta[costMetaModalCounter] = counter
	}
	if _, ok := item.CostMeta[costMetaChoiceModes]; ok {
		item.CostMeta[costMetaChoiceModes] = chosen
		delete(item.CostMeta, costMetaChoiceCounter)
		if counter != nil {
			item.CostMeta[costMetaChoiceCounter] = counter
		}
	}
	if gs != nil && item.Card != nil {
		gs.LogEvent(Event{
			Kind:   "modal_modes_chosen",
			Seat:   item.Controller,
			Source: item.Card.DisplayName(),
			Details: map[string]interface{}{
				"modes": chosen,
				"by":    "per_card",
				"rule":  "700.2a",
			},
		})
	}
}

// parseModalText reads a "choose N —" modal text: its modes, how many to
// choose, and whether fewer may be chosen ("up to N", "one or both",
// "one or more").
func parseModalText(raw string) (modes []string, pick int, fewerOK bool, ok bool) {
	loc := reModalHeader.FindStringSubmatchIndex(raw)
	if loc == nil {
		return nil, 0, false, false
	}
	m := reModalHeader.FindStringSubmatch(raw)
	modes = splitModes(raw[loc[1]:])
	if len(modes) == 0 {
		return nil, 0, false, false
	}
	pick = wordToCount(m[2])
	switch {
	case strings.EqualFold(m[4], "both"):
		pick, fewerOK = 2, true
	case strings.EqualFold(m[4], "more"):
		pick, fewerOK = len(modes), true
	case strings.TrimSpace(m[1]) != "":
		fewerOK = true
	}
	if pick > len(modes) {
		pick = len(modes)
	}
	return modes, pick, fewerOK, true
}

// modalTextSpellBody returns the modal text of an instant or sorcery whose
// spell body is a single parsed_tail modal text, or "".
func modalTextSpellBody(card *Card) string {
	if card == nil || card.AST == nil || !(cardHasType(card, "instant") || cardHasType(card, "sorcery")) {
		return ""
	}
	me, ok := typedSpellBodyEffect(card).(*gameast.ModificationEffect)
	if !ok || me.ModKind != "parsed_tail" {
		return ""
	}
	raw := modArgString(me.Args, 0)
	if loc := reModalHeader.FindStringIndex(raw); loc == nil || loc[0] != 0 {
		return ""
	}
	return raw
}

// chooseModalTextModes picks the modes for a cast by seatIdx: the modes
// with something to do now, in printed order, up to pick; then, unless the
// spell allows fewer, the remaining modes in printed order until pick are
// chosen. Returns the chosen indices and the spell a counter mode targets.
func chooseModalTextModes(gs *GameState, seatIdx int, card *Card, modes []string, pick int, fewerOK bool) ([]int, *StackItem) {
	src := &Permanent{Card: card, Controller: seatIdx, Owner: seatIdx, Flags: map[string]int{}}
	var counterTarget *StackItem
	chosen := make([]int, 0, pick)
	taken := map[int]bool{}
	for i, mode := range modes {
		if len(chosen) >= pick {
			break
		}
		if reModeCounter.MatchString(strings.ToLower(mode)) {
			top := topCounterableSpell(gs, seatIdx)
			if top == nil {
				continue
			}
			counterTarget = top
		} else if !modalModeLegalAtCast(gs, seatIdx, mode) || !modalModeUsefulAtCast(gs, src, mode) {
			continue
		}
		chosen = append(chosen, i)
		taken[i] = true
	}
	if len(chosen) == 0 || !fewerOK {
		for i := range modes {
			if len(chosen) >= pick {
				break
			}
			// Only a mode with legal targets can be chosen
			// (modal_text_legality.go).
			if !taken[i] && modalModeLegalAtCast(gs, seatIdx, modes[i]) {
				chosen = append(chosen, i)
				taken[i] = true
			}
		}
	}
	// Printed order (CR 608.2c: the modes are followed in printed order).
	for i := 1; i < len(chosen); i++ {
		for j := i; j > 0 && chosen[j] < chosen[j-1]; j-- {
			chosen[j], chosen[j-1] = chosen[j-1], chosen[j]
		}
	}
	return chosen, counterTarget
}

// modalModeUsefulAtCast: whether a non-counter mode has something to do
// for src's controller right now. Unknown vocabulary counts as useful.
func modalModeUsefulAtCast(gs *GameState, src *Permanent, mode string) bool {
	seat := src.Controller
	low := strings.ToLower(mode)
	if mm := reModeDestroy.FindStringSubmatch(low); mm != nil {
		return pickHarmfulPermanentOfType(gs, seat, strings.TrimSpace(mm[1])) != nil
	}
	if mm := reModeDamage.FindStringSubmatch(low); mm != nil {
		if tgt := mm[2]; strings.Contains(tgt, "creature") && !strings.Contains(tgt, "player") {
			return pickHarmfulCreature(gs, seat) != nil
		}
		return true
	}
	if mm := reModePump.FindStringSubmatch(low); mm != nil {
		if strings.HasPrefix(mm[1], "-") || strings.HasPrefix(mm[2], "-") {
			return pickHarmfulCreature(gs, seat) != nil
		}
		return pickOwnCreature(gs, seat) != nil
	}
	if strings.HasPrefix(low, "return target ") && strings.Contains(low, "owner's hand") {
		typ := strings.TrimSpace(strings.TrimPrefix(low, "return target "))
		if i := strings.Index(typ, " to "); i >= 0 {
			typ = typ[:i]
		}
		return pickHarmfulPermanentOfType(gs, seat, typ) != nil
	}
	if strings.HasPrefix(low, "tap all creatures your opponents control") {
		for _, opp := range gs.Opponents(seat) {
			for _, p := range gs.Seats[opp].Battlefield {
				if p != nil && !p.Tapped && !p.PhasedOut && gs.IsCreatureOf(p) {
					return true
				}
			}
		}
		return false
	}
	return true
}

// stampModalCastChoice records a modal text spell's cast-time mode choice
// on its stack item. An entwined spell arrives with every mode chosen and
// the entwine cost paid (modeSet, mode_set_cast.go).
func stampModalCastChoice(gs *GameState, seatIdx int, card *Card, item *StackItem, modeSet *castModeSetResult) {
	raw := modalTextSpellBody(card)
	if raw == "" || item == nil {
		return
	}
	var chosen []int
	var counterTarget *StackItem
	if modeSet != nil && modeSet.node == nil && modeSet.text == raw {
		chosen, counterTarget = modeSet.chosen, modeSet.counter
	} else {
		modes, pick, fewerOK, ok := parseModalText(raw)
		if !ok {
			return
		}
		chosen, counterTarget = chooseModalTextModes(gs, seatIdx, card, modes, pick, fewerOK)
	}
	if item.CostMeta == nil {
		item.CostMeta = map[string]interface{}{}
	}
	if modeSet != nil && modeSet.node == nil && modeSet.extraMana > 0 {
		// Entwine mana, read by the legality cost check.
		item.CostMeta[costMetaModeExtraCost] = modeSet.extraMana
	}
	item.CostMeta[costMetaModalText] = strings.ToLower(strings.TrimSpace(raw))
	item.CostMeta[costMetaModalModes] = chosen
	if counterTarget != nil {
		item.CostMeta[costMetaModalCounter] = counterTarget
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

// lockedModalChoice returns the cast-time mode choice for the modal text
// raw when the resolving spell carries one.
func lockedModalChoice(gs *GameState, raw string) ([]int, *StackItem, bool) {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return nil, nil, false
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil || it.CostMeta == nil {
		return nil, nil, false
	}
	text, _ := it.CostMeta[costMetaModalText].(string)
	if text == "" || text != strings.ToLower(strings.TrimSpace(raw)) {
		return nil, nil, false
	}
	chosen, ok := it.CostMeta[costMetaModalModes].([]int)
	if !ok {
		return nil, nil, false
	}
	target, _ := it.CostMeta[costMetaModalCounter].(*StackItem)
	return chosen, target, true
}

// executeLockedMode runs one cast-time-chosen mode. A counter mode counters
// only the spell it was cast at, and only if that spell is still on the
// stack and not already countered.
func executeLockedMode(gs *GameState, src *Permanent, mode string, target *StackItem) bool {
	if !reModeCounter.MatchString(strings.ToLower(mode)) {
		return executeModeText(gs, src, mode)
	}
	if target == nil || target.Countered || !stackHoldsItem(gs, target) {
		gs.LogEvent(Event{Kind: "modal_mode_fizzled", Seat: controllerSeat(src), Source: sourceName(src),
			Details: map[string]interface{}{"mode": mode, "rule": "608.2b"}})
		return false
	}
	if modalCounterPaid(gs, src, mode, target) {
		return true
	}
	target.Countered = true
	gs.LogEvent(Event{Kind: "counter", Seat: controllerSeat(src), Source: sourceName(src),
		Details: map[string]interface{}{"via": "modal", "target_card": target.Card.DisplayName()}})
	return true
}

func stackHoldsItem(gs *GameState, it *StackItem) bool {
	for _, s := range gs.Stack {
		if s == it {
			return true
		}
	}
	return false
}
