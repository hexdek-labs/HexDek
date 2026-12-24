package astload

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// self_thing.go — #1292 (Tezzeret, Cruel Captain).
//
// "Put a loyalty counter on Tezzeret" / "put three +1/+1 counters on
// Shang-Chi" reach the exporter as "… on ~", and the counter's recipient
// comes out as Filter{base: "thing"} — the parser's untyped fallback,
// which matches ANY permanent. So the counters went on whatever the target
// picker chose: an opponent's creature for Shang-Chi's activated ability.
// 192 CounterMod nodes in the 2026-12-23 export have this shape.
//
// An untargeted "thing" recipient of "… counter(s) on ~" is the source
// itself: rewrite the base to "self".

func postProcessSelfThing(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			bindSelfThing(a.Effect, a.Raw)
		case *gameast.Activated:
			bindSelfThing(a.Effect, a.Raw)
		case *gameast.Static:
			if a.Modification == nil {
				continue
			}
			for _, arg := range a.Modification.Args {
				switch x := arg.(type) {
				case gameast.Effect:
					bindSelfThing(x, a.Raw)
				case *gameast.Triggered:
					bindSelfThing(x.Effect, x.Raw)
				}
			}
		}
	}
	for _, f := range card.Faces {
		postProcessSelfThing(f)
	}
}

func bindSelfThing(eff gameast.Effect, raw string) {
	switch e := eff.(type) {
	case *gameast.CounterMod:
		if e.Target.Base == "thing" && !e.Target.Targeted && strings.Contains(strings.ToLower(raw), " on ~") {
			e.Target.Base = "self"
		}
	case *gameast.Sequence:
		for _, it := range e.Items {
			bindSelfThing(it, raw)
		}
	case *gameast.Choice:
		for _, it := range e.Options {
			bindSelfThing(it, raw)
		}
	case *gameast.Optional_:
		bindSelfThing(e.Body, raw)
	case *gameast.Conditional:
		bindSelfThing(e.Body, raw)
		bindSelfThing(e.ElseBody, raw)
	}
}
