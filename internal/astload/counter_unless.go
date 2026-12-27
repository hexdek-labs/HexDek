package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// counter_unless.go — "Counter target spell unless its controller pays
// {3}." (Mana Leak's wording on ~90 spells and abilities: Syncopate,
// No More Lies, Mindswipe, Power Sink, Sage's Dousing, Divert Disaster,
// Don't Make a Sound, Spell Pierce, Force Spike …).
//
// The exporter writes the CounterSpell with "unless": null, so the
// engine countered the spell outright and its controller never got the
// chance to pay. This reads the cost back from the sentence ({N} or {X})
// into CounterSpell.Unless; resolveCounterSpellGenericN then lets the
// controller pay it. Costs that count something ("{1} for each …",
// "{X}, where X is …") stay as exported: counter_resolve.go reads those
// from the raw text itself.

var counterUnlessCostRE = regexp.MustCompile(`\bcounter (?:target|that|it)[^.]*? unless its controller pays ((?:\{[0-9x]\})+)( for each|,? where x is)?`)
var counterUnlessSymRE = regexp.MustCompile(`\{([0-9x])\}`)

// "If that spell is countered this way, exile it instead of putting it
// into its owner's graveyard." (Dissipate, Force of Negation, Syncopate,
// No More Lies, Void Shatter, Deny Existence + ~12): the exporter files it
// as a replacement_static nothing reads, so the countered spell went to
// the graveyard (flashback / recursion stayed open). It binds to the
// card's CounterSpell nodes.
var counterExileRiderRE = regexp.MustCompile(`^if that spell is countered this way, exile it instead of putting it into its owner's graveyard\b`)

func postProcessCounterUnless(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || !counterExileRiderRE.MatchString(strings.ToLower(strings.TrimSpace(st.Raw))) {
			continue
		}
		for _, other := range card.Abilities {
			forEachCounterSpell(other, func(cs *gameast.CounterSpell) { cs.ExileIfCountered = true })
		}
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			bindCounterUnless(a.Effect, a.Raw, 0)
		case *gameast.Activated:
			bindCounterUnless(a.Effect, a.Raw, 0)
		case *gameast.Static:
			if a.Modification == nil {
				continue
			}
			for _, arg := range a.Modification.Args {
				if e, ok := arg.(gameast.Effect); ok {
					bindCounterUnless(e, a.Raw, 0)
				}
			}
		}
	}
	for _, f := range card.Faces {
		postProcessCounterUnless(f)
	}
}

func bindCounterUnless(eff gameast.Effect, raw string, depth int) {
	if eff == nil || depth > 8 {
		return
	}
	switch e := eff.(type) {
	case *gameast.CounterSpell:
		if e.Unless != nil {
			return
		}
		m := counterUnlessCostRE.FindStringSubmatch(strings.ToLower(raw))
		if m == nil || m[2] != "" {
			return
		}
		mc := &gameast.ManaCost{}
		for _, s := range counterUnlessSymRE.FindAllStringSubmatch(m[1], -1) {
			sym := gameast.ManaSymbol{Raw: "{" + s[1] + "}"}
			if s[1] == "x" {
				sym.IsX = true
			} else {
				sym.Generic = int(s[1][0] - '0')
			}
			mc.Symbols = append(mc.Symbols, sym)
		}
		e.Unless = &gameast.Cost{Mana: mc}
	case *gameast.Sequence:
		for _, it := range e.Items {
			bindCounterUnless(it, raw, depth+1)
		}
	case *gameast.Choice:
		for _, it := range e.Options {
			bindCounterUnless(it, raw, depth+1)
		}
	case *gameast.Optional_:
		bindCounterUnless(e.Body, raw, depth+1)
	case *gameast.Conditional:
		bindCounterUnless(e.Body, raw, depth+1)
		bindCounterUnless(e.ElseBody, raw, depth+1)
	}
}

// forEachCounterSpell calls fn for every CounterSpell an ability makes.
func forEachCounterSpell(ab gameast.Ability, fn func(*gameast.CounterSpell)) {
	var walk func(e gameast.Effect, depth int)
	walk = func(e gameast.Effect, depth int) {
		if e == nil || depth > 8 {
			return
		}
		switch x := e.(type) {
		case *gameast.CounterSpell:
			fn(x)
		case *gameast.Sequence:
			for _, it := range x.Items {
				walk(it, depth+1)
			}
		case *gameast.Choice:
			for _, it := range x.Options {
				walk(it, depth+1)
			}
		case *gameast.Optional_:
			walk(x.Body, depth+1)
		case *gameast.Conditional:
			walk(x.Body, depth+1)
			walk(x.ElseBody, depth+1)
		}
	}
	switch a := ab.(type) {
	case *gameast.Triggered:
		walk(a.Effect, 0)
	case *gameast.Activated:
		walk(a.Effect, 0)
	case *gameast.Static:
		if a.Modification != nil {
			for _, arg := range a.Modification.Args {
				if e, ok := arg.(gameast.Effect); ok {
					walk(e, 0)
				}
			}
		}
	}
}
