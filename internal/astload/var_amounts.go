package astload

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// var_amounts.go — #1290.
//
// The exporter writes the string "var" for an amount it cannot express:
// "you lose life equal to that permanent's mana value" (Feed the Swarm),
// "you gain life equal to the life lost this way" (Gray Merchant),
// "that creature deals damage equal to its power" (Too Greedily, Too Deep),
// "you gain that much life" (Exalted Angel). The engine evaluates "var" to
// 0, so every one of those effects did nothing.
//
// The amount is still written out in the ability's own sentence. This pass
// reads it back and replaces "var" with a ScalingAmount the engine knows
// how to evaluate (scaling.go / effect_chain.go):
//
//	that_much              args=()             the trigger event's amount, or
//	                                           what the previous effect of the
//	                                           same resolution dealt / lost /
//	                                           gained
//	life_lost_this_way     args=()             total life lost earlier in the
//	                                           same resolution
//	damage_dealt_this_way  args=()             total damage dealt earlier in
//	                                           the same resolution
//	chosen_amount          args=(per)          per × the number chosen for an
//	                                           "any number" clause earlier in
//	                                           the same resolution
//	object_stat            args=(stat, whose)  power / toughness / mana_value
//	                                           of: self, the sacrificed
//	                                           object, the target, or the
//	                                           object the previous effect
//	                                           acted on ("referent";
//	                                           "referent_or_self" when the
//	                                           ability is the source's own
//	                                           enters / dies trigger)
//
// Anything else keeps "var" (and keeps evaluating to 0, as before).

var (
	varStatRE = regexp.MustCompile(`equal to (that creature's|that permanent's|that card's|that creature card's|that artifact's|that spell's|the sacrificed creature's|the sacrificed permanent's|the sacrificed artifact's|the exiled card's|the exiled creature's|the destroyed creature's|its|this creature's|target creature's) (power|toughness|mana value)\b`)
	// "this creature deals damage equal to its power": the subject is
	// the source, so "its" is the source.
	varSelfSubjectRE = regexp.MustCompile(`(?:^|[:.,] |\bthen )(?:this creature|~|it|have it) deals? damage equal to its (?:power|toughness)`)
	// "that creature deals damage equal to its power": the creature the
	// previous effect acted on is the damage source.
	varReferentSubjectRE = regexp.MustCompile(`^(?:then )?that creature deals damage equal to its power`)
	varLifeLostRE        = regexp.MustCompile(`equal to the (?:total )?life lost this way`)
	varDamageDealtRE     = regexp.MustCompile(`equal to the damage dealt this way`)
	varThatMuchRE        = regexp.MustCompile(`\bthat (?:much|many)\b`)
	// "you gain 2 life for each permanent sacrificed this way" (Renounce):
	// per unit of the number chosen for an "any number" clause earlier in
	// the resolution (the engine's amount decision).
	varPerChosenRE      = regexp.MustCompile(`\b(\d+|a|an|one|two|three) [a-z/+0-9 ]*?for each [a-z ]+? (?:sacrificed|discarded) this way`)
	varPlusOrTimesStats = regexp.MustCompile(`equal to (?:twice|half|the total|that creature's power plus)`)
)

// varAmountScaling returns the ScalingAmount that "var" stands for in raw,
// or nil when the sentence is not a recognised shape. selfTrigger is true
// for the source's own enters / dies trigger.
func varAmountScaling(raw string, selfTrigger bool) *gameast.ScalingAmount {
	raw = strings.ToLower(raw)
	if varPlusOrTimesStats.MatchString(raw) {
		return nil
	}
	if m := varStatRE.FindStringSubmatch(raw); m != nil {
		stat := strings.ReplaceAll(m[2], " ", "_")
		whose := "referent"
		switch {
		case m[1] == "this creature's":
			whose = "self"
		case strings.HasPrefix(m[1], "the sacrificed"):
			whose = "sacrificed"
		case m[1] == "target creature's":
			whose = "target"
		case m[1] == "its" && varSelfSubjectRE.MatchString(raw):
			whose = "self"
		case selfTrigger:
			whose = "referent_or_self"
		}
		return &gameast.ScalingAmount{ScalingKind: "object_stat", Args: []interface{}{stat, whose}}
	}
	if m := varPerChosenRE.FindStringSubmatch(raw); m != nil {
		mult := 1
		switch m[1] {
		case "a", "an", "one":
		case "two":
			mult = 2
		case "three":
			mult = 3
		default:
			if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
				mult = n
			}
		}
		return &gameast.ScalingAmount{ScalingKind: "chosen_amount", Args: []interface{}{mult}}
	}
	if varLifeLostRE.MatchString(raw) {
		return &gameast.ScalingAmount{ScalingKind: "life_lost_this_way"}
	}
	if varDamageDealtRE.MatchString(raw) {
		return &gameast.ScalingAmount{ScalingKind: "damage_dealt_this_way"}
	}
	if varThatMuchRE.MatchString(raw) && !strings.Contains(raw, "equal to") {
		return &gameast.ScalingAmount{ScalingKind: "that_much"}
	}
	if isDieResultAmount(raw) {
		return &gameast.ScalingAmount{ScalingKind: "die_result"}
	}
	return nil
}

// varDieResultRE is "draw cards equal to the result" (Ancient Silver
// Dragon) / "put X +1/+1 counters ..., where X is the result" (Ancient
// Bronze Dragon) / "put a number of charge counters on this artifact equal
// to the result" (Vexing Puzzlebox): the die just rolled. "the result
// minus 1" (Velukan Dragon) is not this amount.
var varDieResultRE = regexp.MustCompile(`(?:equal to|where x is) the result\b`)

func isDieResultAmount(raw string) bool {
	return varDieResultRE.MatchString(raw) && !strings.Contains(raw, "the result minus") &&
		!strings.Contains(raw, "the result plus")
}

func postProcessVarAmounts(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		bindAbilityVarAmounts(ab)
	}
	for _, f := range card.Faces {
		postProcessVarAmounts(f)
	}
}

func bindAbilityVarAmounts(ab gameast.Ability) {
	switch a := ab.(type) {
	case *gameast.Triggered:
		self := false
		if a.Trigger.Event == "etb" || a.Trigger.Event == "die" {
			self = true
		}
		bindVarAmounts(a.Effect, a.Raw, self)
	case *gameast.Activated:
		bindVarAmounts(a.Effect, a.Raw, false)
	case *gameast.Static:
		if a.Modification == nil {
			return
		}
		switch a.Modification.ModKind {
		case "typed_spell_effect", "spell_effect":
			for _, arg := range a.Modification.Args {
				if eff, ok := arg.(gameast.Effect); ok {
					bindVarAmounts(eff, a.Raw, false)
				}
			}
		case "ability_word":
			// "undergrowth — when this creature enters, ..." wraps the
			// real ability (Kraul Foragers).
			for _, arg := range a.Modification.Args {
				if inner, ok := arg.(gameast.Ability); ok {
					bindAbilityVarAmounts(inner)
				}
			}
		}
	}
}

// bindVarAmounts rewrites the "var" amounts inside eff (and the effects it
// directly contains) from the sentence raw.
func bindVarAmounts(eff gameast.Effect, raw string, selfTrigger bool) {
	bindAs := func(n *gameast.NumberOrRef, verb string) {
		if n == nil || !n.IsStr {
			return
		}
		// "put X +1/+1 counters on ..., where X is the result": X is the
		// die roll, not a paid {X}.
		if strings.EqualFold(n.Str, "x") && isDieResultAmount(strings.ToLower(raw)) {
			*n = *gameast.NumScaling(&gameast.ScalingAmount{ScalingKind: "die_result"})
			return
		}
		if n.Str != "var" {
			return
		}
		if sa := varAmountScaling(raw, selfTrigger); sa != nil {
			*n = *gameast.NumScaling(sa)
			return
		}
		if sa := varCountScaling(raw, verb); sa != nil {
			*n = *gameast.NumScaling(sa)
		}
	}
	switch e := eff.(type) {
	case *gameast.GainLife:
		bindAs(&e.Amount, "gain")
	case *gameast.LoseLife:
		bindAs(&e.Amount, "lose")
	case *gameast.Damage:
		bindAs(&e.Amount, "damage")
		// Only when the recipient is not itself a back-reference ("… to
		// this creature", "… to him"), which resolves against the source.
		switch e.Target.Base {
		case "this", "self", "it", "its", "thing", "him", "the", "that":
		default:
			if varReferentSubjectRE.MatchString(strings.ToLower(raw)) {
				e.FromReferent = true
			}
		}
	case *gameast.Draw:
		bindAs(&e.Count, "draw")
	case *gameast.Discard:
		bindAs(&e.Count, "discard")
	case *gameast.CounterMod:
		bindAs(&e.Count, "counters")
	case *gameast.CreateToken:
		// "create X <tokens>, where X is <phrase>" (Priest of the Blessed
		// Graf): the exporter writes the count as the bare string "x",
		// which the engine read as 1.
		if e.Count.IsStr && strings.EqualFold(e.Count.Str, "x") {
			if m := cpWhereX.FindStringSubmatch(strings.ToLower(raw)); m != nil {
				// An object's stat ("where x is the sacrificed creature's
				// power") is an object_stat amount; anything else is a
				// counted phrase.
				if sa := varAmountScaling("equal to "+strings.TrimSpace(m[1]), selfTrigger); sa != nil && sa.ScalingKind == "object_stat" {
					e.Count = *gameast.NumScaling(sa)
				} else if sa := cpScaling(1, m[1]); sa != nil {
					e.Count = *gameast.NumScaling(sa)
				}
			}
		}
	case *gameast.Sequence:
		for _, it := range e.Items {
			bindVarAmounts(it, raw, selfTrigger)
		}
	case *gameast.Choice:
		for _, it := range e.Options {
			bindVarAmounts(it, raw, selfTrigger)
		}
	case *gameast.Optional_:
		bindVarAmounts(e.Body, raw, selfTrigger)
	case *gameast.Conditional:
		bindVarAmounts(e.Body, raw, selfTrigger)
		bindVarAmounts(e.ElseBody, raw, selfTrigger)
	}
}
