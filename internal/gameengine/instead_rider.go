package gameengine

import (
	"reflect"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// instead_rider.go — ability-word "instead" riders (one shared part for
// every ability word).
//
//	Tragic Slip     Target creature gets -1/-1 until end of turn.
//	                Morbid — That creature gets -13/-13 until end of turn
//	                instead if a creature died this turn.
//	Grizzly Fate    Create two 2/2 green Bear creature tokens.
//	                Threshold — Create four ... instead if there are seven
//	                or more cards in your graveyard.
//
// The exporter writes the rider as Static{condition: <word>, ability_word
// [<word>, "instead", <Effect>]} (scripts/extensions/ability_words.py).
// When the spell resolves and the word's condition holds for its
// controller (abilityWordConditionHolds — the shared condition registry),
// the replacement effect resolves in place of the spell body it follows:
// the typed spell effect printed just before it. A replacement that names
// the original object by a pronoun ("that creature") takes the original
// effect's target, so it acts on the target announced when the spell was
// cast; if the original is not targeted there is nothing safe to bind and
// the spell resolves unchanged.

// insteadRider is one parsed rider on a spell.
type insteadRider struct {
	word string
	main gameast.Effect // the typed spell body it replaces
	repl gameast.Effect
}

// spellInsteadRiders lists card's instead riders paired with the body each
// replaces.
func spellInsteadRiders(card *Card) []insteadRider {
	if card == nil || card.AST == nil {
		return nil
	}
	var out []insteadRider
	var lastBody gameast.Effect
	for _, ab := range card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil {
			continue
		}
		m := st.Modification
		switch m.ModKind {
		case "typed_spell_effect", "spell_effect":
			if len(m.Args) > 0 {
				if e, ok := m.Args[0].(gameast.Effect); ok {
					lastBody = e
				}
			}
		case "ability_word":
			if len(m.Args) < 3 || lastBody == nil {
				continue
			}
			sub, _ := m.Args[1].(string)
			word, _ := m.Args[0].(string)
			repl, ok := m.Args[2].(gameast.Effect)
			if sub != "instead" || word == "" || !ok || repl == nil {
				continue
			}
			out = append(out, insteadRider{word: strings.ToLower(strings.TrimSpace(word)), main: lastBody, repl: repl})
		}
	}
	return out
}

// applyInsteadRiders returns the spell effect to resolve: eff with each
// rider whose condition holds swapped in for the body it replaces.
func applyInsteadRiders(gs *GameState, card *Card, seat int, eff gameast.Effect) gameast.Effect {
	if gs == nil || eff == nil {
		return eff
	}
	for _, r := range spellInsteadRiders(card) {
		if !abilityWordConditionHolds(gs, seat, r.word) {
			continue
		}
		repl := bindInsteadTarget(r.main, r.repl)
		if repl == nil {
			continue
		}
		if swapped, ok := replaceEffectNode(eff, r.main, repl); ok {
			gs.LogEvent(Event{
				Kind:   "instead_rider",
				Seat:   seat,
				Source: card.DisplayName(),
				Details: map[string]interface{}{
					"ability_word": r.word,
					"rule":         "614.1a",
				},
			})
			eff = swapped
		}
	}
	return eff
}

// abilityWordConditionHolds evaluates an ability word's condition for
// seat through the shared registry (activationConditionLabels).
func abilityWordConditionHolds(gs *GameState, seat int, word string) bool {
	if fn, ok := activationConditionLabels[strings.ToLower(strings.TrimSpace(word))]; ok && fn != nil {
		return fn(gs, seat)
	}
	return false
}

// pronounTargetBases are the filter bases the grammar gives a pronoun that
// names the original effect's object ("that creature", "that player").
var pronounTargetBases = map[string]bool{
	"that": true, "self": true, "it": true, "that_creature": true,
	"that_player": true, "that_permanent": true, "those": true,
}

// bindInsteadTarget gives the replacement the original effect's target
// when the replacement names it by a pronoun. nil when that is unsafe
// (the original effect has no targeted filter to inherit).
func bindInsteadTarget(main, repl gameast.Effect) gameast.Effect {
	rt, rok := effectTargetFilter(repl)
	if !rok {
		return repl
	}
	mt, mok := effectTargetFilter(main)
	if mok && reflect.DeepEqual(mt, rt) {
		return repl
	}
	pronoun := pronounTargetBases[strings.ToLower(rt.Base)]
	for _, x := range rt.Extra {
		if strings.EqualFold(x, "that") {
			pronoun = true
		}
	}
	if !pronoun || rt.Targeted {
		return repl
	}
	if !mok || !mt.Targeted {
		return nil
	}
	return withEffectTarget(repl, mt)
}

// effectTargetFilter reads an effect's Target filter, if it has one.
func effectTargetFilter(e gameast.Effect) (gameast.Filter, bool) {
	v := reflect.ValueOf(e)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return gameast.Filter{}, false
	}
	f := v.Elem().FieldByName("Target")
	if !f.IsValid() || f.Type() != reflect.TypeOf(gameast.Filter{}) {
		return gameast.Filter{}, false
	}
	return f.Interface().(gameast.Filter), true
}

// withEffectTarget returns a copy of e with its Target filter set to t.
func withEffectTarget(e gameast.Effect, t gameast.Filter) gameast.Effect {
	v := reflect.ValueOf(e)
	cp := reflect.New(v.Elem().Type())
	cp.Elem().Set(v.Elem())
	cp.Elem().FieldByName("Target").Set(reflect.ValueOf(t))
	out, ok := cp.Interface().(gameast.Effect)
	if !ok {
		return nil
	}
	return out
}

// replaceEffectNode returns tree with the node old replaced by repl (by
// identity), descending into sequences. ok=false when old is not in tree.
func replaceEffectNode(tree, old, repl gameast.Effect) (gameast.Effect, bool) {
	if tree == old {
		return repl, true
	}
	seq, ok := tree.(*gameast.Sequence)
	if !ok {
		return tree, false
	}
	for i, it := range seq.Items {
		if sub, ok := replaceEffectNode(it, old, repl); ok {
			items := append([]gameast.Effect(nil), seq.Items...)
			items[i] = sub
			return &gameast.Sequence{Items: items}, true
		}
	}
	return tree, false
}
