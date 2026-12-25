package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// then_counter_on_self.go — "..., then put a +1/+1 counter on ~" riders
// the exporter drops (Grimgrin, Corpse-Born: "Whenever Grimgrin attacks,
// destroy target creature defending player controls, then put a +1/+1
// counter on Grimgrin" exported as the Destroy alone; tape r6 g504 #1417).
//
// When an ability's text ends with that rider and its effect is a single
// effect with no counter placement of its own, append the counter on the
// source.

var reThenCounterOnSelf = regexp.MustCompile(`, then put a \+1/\+1 counter on (~|it|this creature)\.?$`)

func postProcessThenCounterOnSelf(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			a.Effect = withSelfCounterRider(a.Raw, a.Effect)
		case *gameast.Activated:
			a.Effect = withSelfCounterRider(a.Raw, a.Effect)
		}
	}
	for _, f := range card.Faces {
		postProcessThenCounterOnSelf(f)
	}
}

func withSelfCounterRider(raw string, eff gameast.Effect) gameast.Effect {
	if eff == nil || !reThenCounterOnSelf.MatchString(strings.ToLower(strings.TrimSpace(raw))) {
		return eff
	}
	switch eff.(type) {
	case *gameast.Sequence, *gameast.CounterMod, *gameast.Conditional, *gameast.Optional_, *gameast.Choice,
		*gameast.ModificationEffect, *gameast.UnknownEffect:
		return eff
	}
	return &gameast.Sequence{Items: []gameast.Effect{
		eff,
		&gameast.CounterMod{Op: "put", Count: *gameast.NumInt(1), CounterKind: "+1/+1",
			Target: gameast.Filter{Base: "self", Quantifier: "one"}},
	}}
}
