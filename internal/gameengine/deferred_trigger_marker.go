package gameengine

import (
	"github.com/hexdek/hexdek/internal/gameast"
)

// deferred_trigger_marker.go — "When ~ dies, return it to its owner's hand
// at the beginning of the next end step." (The Scarab God family), "When
// this creature dies, create a 4/4 red Bird ... at the beginning of the
// next end step." (Rukh Egg), "{G}, Sacrifice this creature: Create a 1/1
// ... Insect ... at the beginning of the next end step." (Giant
// Caterpillar), "Whenever a creature you control with a +1/+1 counter on it
// dies, return that card to the battlefield ... at the beginning of the
// next end step." (Marchesa), Nine-Lives Familiar.
//
// The exporter splits the timing off into a separate delayed_trigger marker
// Static right after the ability, so the action happened at once. When an
// ability is followed directly by such a marker and its effect is one
// action, the action now becomes a delayed triggered ability (CR 603.7)
// that resolves at that time with the triggering event remembered.

// deferrableToMarker reports an effect that is a single action the marker
// times: not a choice, an optional "you may", or several sentences (there
// the marker belongs to one part only).
func deferrableToMarker(eff gameast.Effect) bool {
	switch e := eff.(type) {
	case nil:
		return false
	case *gameast.Choice, *gameast.Optional_, *gameast.Sequence:
		return false
	case *gameast.ModificationEffect:
		switch e.ModKind {
		case "return_effect", "conditional_effect", "parsed_effect_residual", "exile_effect":
			return true
		}
		return false
	}
	return true
}

// deferToDelayedMarker registers eff as a delayed trigger when the ability
// at idx is directly followed by a bare delayed_trigger marker. It reports
// whether eff was deferred (the caller then does not resolve it now).
func deferToDelayedMarker(gs *GameState, item *StackItem, src *Permanent, ast *gameast.CardAST, idx int, eff gameast.Effect) bool {
	if gs == nil || item == nil || ast == nil || idx < 0 || idx+1 >= len(ast.Abilities) || !deferrableToMarker(eff) {
		return false
	}
	st, ok := ast.Abilities[idx+1].(*gameast.Static)
	if !ok {
		return false
	}
	raw, ok := delayedRiderMarker(st)
	if !ok {
		return false
	}
	timing := delayedRiderTiming(raw)
	if timing == "" {
		return false
	}
	saved := item
	gs.RegisterDelayedTrigger(&DelayedTrigger{
		TriggerAt:       timing,
		ControllerSeat:  item.Controller,
		SourceCardName:  sourceName(src),
		SourceTimestamp: gs.NextTimestamp(),
		OneShot:         true,
		EffectFn: func(gs *GameState) {
			// The triggering event ("that card", "it") is read from the
			// resolving item, as when the trigger itself resolves.
			gs.resolvingItems = append(gs.resolvingItems, saved)
			frame := pushPronounFrame(gs)
			ResolveEffect(gs, src, eff)
			popPronounFrame(gs, frame)
			gs.resolvingItems = gs.resolvingItems[:len(gs.resolvingItems)-1]
		},
	})
	gs.LogEvent(Event{
		Kind: "delayed_trigger_registered", Seat: item.Controller, Source: sourceName(src),
		Details: map[string]interface{}{"trigger_at": timing, "raw": raw, "deferred_ability": true, "rule": "603.7"},
	})
	return true
}

// triggerIndexOf is the index of the resolving trigger's ability in its
// source's AST: by its Triggered node, or (a trigger pushed with only its
// effect, as leave-the-battlefield triggers are) by that effect.
func triggerIndexOf(item *StackItem) int {
	if item == nil || item.Source == nil || item.Source.Card == nil || item.Source.Card.AST == nil {
		return -1
	}
	ast := item.Source.Card.AST
	if item.Trigger != nil {
		return abilityIndex(ast, item.Trigger)
	}
	if item.Effect == nil {
		return -1
	}
	for i, ab := range ast.Abilities {
		if t, ok := ab.(*gameast.Triggered); ok && t.Effect == item.Effect {
			return i
		}
	}
	return -1
}
