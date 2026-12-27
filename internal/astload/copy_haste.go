package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// copy_haste.go — "Create a token that's a copy of target creature you
// control, except it has haste and "At the beginning of the end step,
// sacrifice this token."" (Heat Shimmer, Electroduplicate, Kindle the
// Inner Flame, Chandra, Flameshaper's +1, Minion Reflector).
//
// The exporter keeps only the copy: the token had no haste and stayed on
// the battlefield for good. This adds haste to the copy and, for the
// quoted end-step clause, the "sacrifice/exile it" + "at the beginning of
// the next end step" pair the exporter writes for the same wording
// elsewhere ("It gains haste. Sacrifice it at the beginning of the next
// end step."), so the delayed-rider part (delayed_rider.go) removes the
// token at the end step. The token's own "at the beginning of the end
// step" trigger and a one-shot delayed trigger at the next end step
// remove it at the same moment; neither re-triggers anything.

var copyHasteExceptRE = regexp.MustCompile(`except it has haste(?:\.|$| and "at the beginning of the end step, (sacrifice|exile) this (?:token|permanent|creature)\.?"\.?$)`)

func postProcessCopyHaste(card *gameast.CardAST) {
	if card == nil {
		return
	}
	var out []gameast.Ability
	for _, ab := range card.Abilities {
		out = append(out, ab)
		ct, raw := copyHasteToken(ab)
		if ct == nil {
			continue
		}
		m := copyHasteExceptRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(raw)))
		if m == nil {
			continue
		}
		hasHaste := false
		for _, k := range ct.Keywords {
			if strings.EqualFold(k, "haste") {
				hasHaste = true
			}
		}
		if !hasHaste {
			ct.Keywords = append(ct.Keywords, "haste")
		}
		if m[1] == "" {
			continue
		}
		that := gameast.Filter{Base: "that_thing", Quantifier: "one"}
		var act gameast.Effect = &gameast.Exile{Target: that}
		if m[1] == "sacrifice" {
			act = &gameast.Sacrifice{Query: that, Actor: "controller"}
		}
		out = append(out,
			&gameast.Static{
				Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{act}},
				Raw:          m[1] + " it",
			},
			&gameast.Static{
				Modification: &gameast.Modification{ModKind: "delayed_trigger", Args: []interface{}{placeholderNextEndStep}},
				Raw:          placeholderNextEndStep,
			})
	}
	card.Abilities = out
	for _, f := range card.Faces {
		postProcessCopyHaste(f)
	}
}

// copyHasteToken returns the token-copy effect an ability makes directly
// and the ability's text.
func copyHasteToken(ab gameast.Ability) (*gameast.CreateToken, string) {
	var eff gameast.Effect
	raw := ""
	switch a := ab.(type) {
	case *gameast.Activated:
		eff, raw = a.Effect, a.Raw
	case *gameast.Triggered:
		eff, raw = a.Effect, a.Raw
	case *gameast.Static:
		if a.Modification == nil || a.Modification.ModKind != "typed_spell_effect" || len(a.Modification.Args) == 0 {
			return nil, ""
		}
		eff, _ = a.Modification.Args[0].(gameast.Effect)
		raw = a.Raw
	}
	ct, ok := eff.(*gameast.CreateToken)
	if !ok || ct.IsCopyOf == nil {
		return nil, ""
	}
	return ct, raw
}
