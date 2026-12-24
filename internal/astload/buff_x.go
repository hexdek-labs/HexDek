package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// buff_x.go — #1292 (Perrie, the Pulverizer) and the whole "gets +X/+X"
// family.
//
// "Target creature you control gains trample and gets +X/+X until end of
// turn, where X is …" is exported as Buff{power: 0, toughness: 0}: the X
// term is dropped, so every such pump or shrink did nothing (155 nodes in
// the 2026-12-23 export — Yew Spirit, Elder of Laurels, Untamed Might,
// Sickening Shoal, Bloodtithe Harvester, …). This pass records the X term
// on the Buff (X, PowerX, ToughnessX) from the sentence:
//
//	"where X is <its|this creature's|target creature's> power|toughness"
//	                       → object_stat (the target when the subject is
//	                         "target creature", else the source)
//	"where X is <count>"   → count_phrase (var_counts.go)
//	no "where X is"        → "x" (the X paid for the spell / ability)

var (
	buffXSignsRE = regexp.MustCompile(`\bgets? ([+-])(x|0)/([+-])(x|0)\b`)
	buffWhereXRE = regexp.MustCompile(`\bwhere x is ([^.;]+)`)
	buffStatRE   = regexp.MustCompile(`^(its|this creature's|~'s|target creature's) (power|toughness)$`)
)

func postProcessBuffX(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			bindBuffX(a.Effect, a.Raw)
		case *gameast.Activated:
			bindBuffX(a.Effect, a.Raw)
		case *gameast.Static:
			if a.Modification == nil {
				continue
			}
			switch a.Modification.ModKind {
			case "typed_spell_effect", "spell_effect":
				for _, arg := range a.Modification.Args {
					if eff, ok := arg.(gameast.Effect); ok {
						bindBuffX(eff, a.Raw)
					}
				}
			}
		}
	}
	for _, f := range card.Faces {
		postProcessBuffX(f)
	}
}

func bindBuffX(eff gameast.Effect, raw string) {
	switch e := eff.(type) {
	case *gameast.Buff:
		if e.Power != 0 || e.Toughness != 0 || e.X != nil {
			return
		}
		low := strings.ToLower(raw)
		m := buffXSignsRE.FindStringSubmatch(low)
		if m == nil || (m[2] != "x" && m[4] != "x") {
			return
		}
		sign := func(s, v string) int {
			if v != "x" {
				return 0
			}
			if s == "-" {
				return -1
			}
			return 1
		}
		x := buffXAmount(low)
		if x == nil {
			return
		}
		e.X = x
		e.PowerX = sign(m[1], m[2])
		e.ToughnessX = sign(m[3], m[4])
	case *gameast.Sequence:
		for _, it := range e.Items {
			bindBuffX(it, raw)
		}
	case *gameast.Choice:
		for _, it := range e.Options {
			bindBuffX(it, raw)
		}
	case *gameast.Optional_:
		bindBuffX(e.Body, raw)
	case *gameast.Conditional:
		bindBuffX(e.Body, raw)
		bindBuffX(e.ElseBody, raw)
	}
}

func buffXAmount(low string) *gameast.NumberOrRef {
	w := buffWhereXRE.FindStringSubmatch(low)
	if w == nil {
		if strings.Contains(low, "equal to") {
			return nil
		}
		return gameast.NumStr("x")
	}
	phrase := cpTrimPhrase(strings.TrimSpace(w[1]))
	if m := buffStatRE.FindStringSubmatch(phrase); m != nil {
		whose := "self"
		if m[1] == "target creature's" || (m[1] == "its" && strings.Contains(low, "target creature")) {
			whose = "target"
		}
		return gameast.NumScaling(&gameast.ScalingAmount{ScalingKind: "object_stat", Args: []interface{}{m[2], whose}})
	}
	if sa := cpScaling(1, phrase); sa != nil {
		return gameast.NumScaling(sa)
	}
	return nil
}
