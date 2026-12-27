package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// counter_target_base.go — "remove a -1/-1 counter from target creature
// you control" (Decimator Beetle), "move a +1/+1 counter from this
// artifact onto target creature you control" (Costume Closet), "remove a
// -1/-1 counter from target creature" (Woeleecher) and ~20 more.
//
// Two export gaps on CounterMod:
//   - the whole noun phrase lands in the filter base — Filter{base:
//     "target creature you control"} — which no target picker recognises,
//     so the counter was put on or removed from nothing. The phrase is
//     split back into a filter (type, controller, targeted). Plural
//     phrases ("target creatures", distributing counters) keep their
//     export.
//   - a "move" names only one object. When the text moves the counter
//     FROM the source ("from this artifact onto target creature" —
//     Costume Closet, Weapon Rack, Afiya Grove, Simic Fluxmage, Steel
//     Dromedary, Explorer's Cache, Diamond City) the target gets the
//     Extra "move_from_self" the engine's move reads. Moves from a target
//     onto the source or between two targets stay as exported.

var counterMoveFromSelfRE = regexp.MustCompile(`\bmove (?:a|an|one|two|three) [a-z0-9+/-]+ counters? from this (?:artifact|creature|enchantment|land|permanent) onto (?:another )?target\b`)

func postProcessCounterTargetBase(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			fixCounterTargetBase(a.Effect, a.Raw, 0)
		case *gameast.Activated:
			fixCounterTargetBase(a.Effect, a.Raw, 0)
		case *gameast.Static:
			if a.Modification == nil {
				continue
			}
			for _, arg := range a.Modification.Args {
				if e, ok := arg.(gameast.Effect); ok {
					fixCounterTargetBase(e, a.Raw, 0)
				}
			}
		}
	}
	for _, f := range card.Faces {
		postProcessCounterTargetBase(f)
	}
}

func fixCounterTargetBase(eff gameast.Effect, raw string, depth int) {
	if eff == nil || depth > 8 {
		return
	}
	switch e := eff.(type) {
	case *gameast.CounterMod:
		if noun, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(e.Target.Base)), "target "); ok {
			if f, ok := libraryTuckFilter(noun); ok {
				// Keep what the export did get right (an "up to one" count).
				if e.Target.Quantifier == "up_to_n" {
					f.Quantifier, f.Count = e.Target.Quantifier, e.Target.Count
				}
				f.Extra = append(f.Extra, e.Target.Extra...)
				e.Target = f
			}
		}
		if e.Op == "move" && counterMoveFromSelfRE.MatchString(strings.ToLower(raw)) {
			e.Target.Extra = append(e.Target.Extra, "move_from_self")
		}
	case *gameast.Sequence:
		for _, it := range e.Items {
			fixCounterTargetBase(it, raw, depth+1)
		}
	case *gameast.Choice:
		for _, it := range e.Options {
			fixCounterTargetBase(it, raw, depth+1)
		}
	case *gameast.Optional_:
		fixCounterTargetBase(e.Body, raw, depth+1)
	case *gameast.Conditional:
		fixCounterTargetBase(e.Body, raw, depth+1)
		fixCounterTargetBase(e.ElseBody, raw, depth+1)
	}
}
