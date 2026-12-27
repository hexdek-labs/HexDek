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

func postProcessCounterUnless(card *gameast.CardAST) {
	if card == nil {
		return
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
