package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// counter_cast_gate.go — "Counter target spell" can't be cast with no
// spell on the stack to target (CR 601.2c). Tape r13 g1202 #2008: Buster
// Sword's free cast let S3 cast Mana Drain with an empty stack (the
// per_card handler then logged no_spell_on_stack). Only a spell whose body
// IS the counter is gated; a modal spell with a counter mode (Cryptic
// Command) has other modes to choose.

// counterBodyNeedsSpell reports whether eff is a counterspell body: a
// CounterSpell, or a Sequence with a counter step ("Counter target spell.
// At the beginning of your next main phase, ...").
func counterBodyNeedsSpell(eff gameast.Effect) bool {
	switch e := eff.(type) {
	case *gameast.CounterSpell:
		return true
	case *gameast.Sequence:
		// Any counter step in a straight sequence ("Surveil 2, then
		// counter the chosen spell": Swallowed by Leviathan).
		for _, it := range e.Items {
			if _, ok := it.(*gameast.CounterSpell); ok {
				return true
			}
		}
	}
	return false
}

// stackHasCounterableSpell reports whether any uncountered spell is on the
// stack.
func stackHasCounterableSpell(gs *GameState) bool {
	if gs == nil {
		return false
	}
	for _, it := range gs.Stack {
		if it != nil && !it.Countered && it.Card != nil && (it.Kind == "" || it.Kind == "spell") {
			return true
		}
	}
	return false
}
