package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// haste_rider.go — "That token gains haste until end of turn." /
// "They gain haste until end of turn." as their own sentence.
//
// The exporter files the rider as a separate Static after the ability that
// made the objects: Loyal Apprentice's Thopter (a parsed_effect_residual
// typed_spell_effect) and Wake the Past's returned artifacts
// (pronoun_grant_multi). Neither reached the objects, so the Thopter and
// the returned creatures couldn't attack that turn (tape r8 g702, g705).
// This pass folds the rider into the previous ability: a CreateToken gets
// the haste keyword (a token's haste only matters while it is summoning
// sick, which ends with the turn), a Reanimate gets the "haste"
// modification the engine grants until end of turn. The rider Static is
// then dropped so it can't fire on its own.

// The duration is optional: "That token gains haste." (Saheeli Rai's −2,
// Nahiri) is the same rider — the token is exiled or sacrificed at the
// next end step anyway.
var hasteRiderRE = regexp.MustCompile(`^(?:that token|those tokens|the token|it|they|those creatures) gains? haste(?: until end of turn)?\.?$`)

func postProcessHasteRider(card *gameast.CardAST) {
	if card == nil {
		return
	}
	kept := card.Abilities[:0]
	for i, ab := range card.Abilities {
		if i > 0 && isHasteRiderStatic(ab) && foldHasteRider(card.Abilities[i-1]) {
			continue
		}
		kept = append(kept, ab)
	}
	card.Abilities = kept
	for _, f := range card.Faces {
		postProcessHasteRider(f)
	}
}

func isHasteRiderStatic(ab gameast.Ability) bool {
	st, ok := ab.(*gameast.Static)
	if !ok || st.Modification == nil {
		return false
	}
	if !hasteRiderRE.MatchString(strings.ToLower(strings.TrimSpace(st.Raw))) {
		return false
	}
	switch st.Modification.ModKind {
	case "typed_spell_effect", "pronoun_grant_multi", "parsed_effect_residual", "pronoun_grant":
		return true
	}
	return false
}

// foldHasteRider adds haste to the token(s) or returned card(s) the
// previous ability makes. Reports whether it found one.
func foldHasteRider(prev gameast.Ability) bool {
	var eff gameast.Effect
	switch a := prev.(type) {
	case *gameast.Triggered:
		eff = a.Effect
	case *gameast.Activated:
		eff = a.Effect
	case *gameast.Static:
		if a.Modification == nil {
			return false
		}
		for _, arg := range a.Modification.Args {
			switch v := arg.(type) {
			case gameast.Effect:
				if eff == nil {
					eff = v
				}
			case *gameast.Triggered:
				eff = v.Effect
			}
		}
	}
	return addHasteToMade(eff, 0)
}

func addHasteToMade(eff gameast.Effect, depth int) bool {
	if eff == nil || depth > 8 {
		return false
	}
	switch e := eff.(type) {
	case *gameast.CreateToken:
		for _, k := range e.Keywords {
			if strings.EqualFold(k, "haste") {
				return true
			}
		}
		e.Keywords = append(e.Keywords, "haste")
		return true
	case *gameast.CopyPermanent:
		if !e.AsToken {
			return false
		}
		for _, k := range e.Keywords {
			if strings.EqualFold(k, "haste") {
				return true
			}
		}
		e.Keywords = append(e.Keywords, "haste")
		return true
	case *gameast.Reanimate:
		for _, m := range e.WithModifications {
			if m == "haste" {
				return true
			}
		}
		e.WithModifications = append(e.WithModifications, "haste")
		return true
	case *gameast.Sequence:
		found := false
		for _, it := range e.Items {
			found = addHasteToMade(it, depth+1) || found
		}
		return found
	case *gameast.Conditional:
		a := addHasteToMade(e.Body, depth+1)
		b := addHasteToMade(e.ElseBody, depth+1)
		return a || b
	case *gameast.Optional_:
		return addHasteToMade(e.Body, depth+1)
	}
	return false
}
