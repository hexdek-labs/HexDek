package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// target_creature_qualifiers.go — "target creature with flying" and
// "target [attacking] creature with a +1/+1 counter on it".
//
// The exporter keeps these targets as Filter{base: creature} and drops the
// "with ..." rider, so Bow of Nylea's "2 damage to target creature with
// flying" hit non-flyers and Urdnan's "target attacking creature with a
// +1/+1 counter on it" picked creatures without one (tape r7 g601, g606).
// This pass marks the filter with Extra "flying" / "with_counter:+1/+1";
// the engine's permanent matcher reads both.
//
// A modal ability ("choose one — • ... ; • ...") is matched mode by mode:
// the raw text's bullet segments pair with the Choice options when the
// counts agree, so a rider in one mode never leaks into another.

var (
	reTargetCreatureWithFlying = regexp.MustCompile(`\btarget (?:[a-z]+ )?creature with flying\b`)
	reTargetCreatureWithCounter = regexp.MustCompile(`\btarget (?:[a-z]+ )?creature with an? ([+\-0-9/a-z]+) counter on it\b`)
)

func postProcessTargetCreatureQualifiers(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			markTargetCreatureQualifiers(a.Effect, a.Raw)
		case *gameast.Triggered:
			markTargetCreatureQualifiers(a.Effect, a.Raw)
		case *gameast.Static:
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" {
				for _, arg := range a.Modification.Args {
					if e, ok := arg.(gameast.Effect); ok {
						markTargetCreatureQualifiers(e, a.Raw)
					}
				}
			}
		}
	}
	for _, f := range card.Faces {
		postProcessTargetCreatureQualifiers(f)
	}
}

func markTargetCreatureQualifiers(eff gameast.Effect, raw string) {
	if eff == nil || raw == "" {
		return
	}
	low := strings.ToLower(raw)
	if ch, ok := eff.(*gameast.Choice); ok {
		segs := strings.Split(low, "•")
		if len(segs)-1 == len(ch.Options) {
			for i, opt := range ch.Options {
				markTargetCreatureQualifiers(opt, segs[i+1])
			}
		}
		return
	}
	flying := reTargetCreatureWithFlying.MatchString(low)
	counter := ""
	if m := reTargetCreatureWithCounter.FindStringSubmatch(low); m != nil {
		counter = m[1]
	}
	if !flying && counter == "" {
		return
	}
	for _, f := range targetedCreatureFilters(eff) {
		if flying {
			addExtra(f, "flying")
		}
		if counter != "" {
			addExtra(f, "with_counter:"+counter)
		}
	}
}

// targetedCreatureFilters returns the single-creature target filters of
// the common effect nodes (walking Sequences).
func targetedCreatureFilters(eff gameast.Effect) []*gameast.Filter {
	var f *gameast.Filter
	switch e := eff.(type) {
	case *gameast.Sequence:
		var out []*gameast.Filter
		for _, it := range e.Items {
			out = append(out, targetedCreatureFilters(it)...)
		}
		return out
	case *gameast.Damage:
		f = &e.Target
	case *gameast.GrantAbility:
		f = &e.Target
	case *gameast.Buff:
		f = &e.Target
	case *gameast.CounterMod:
		f = &e.Target
	case *gameast.Destroy:
		f = &e.Target
	case *gameast.Exile:
		f = &e.Target
	case *gameast.Bounce:
		f = &e.Target
	}
	if f == nil || !f.Targeted || strings.ToLower(strings.TrimSpace(f.Base)) != "creature" {
		return nil
	}
	return []*gameast.Filter{f}
}
