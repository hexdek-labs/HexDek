package astload

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// effect_limits.go restores two things the exporter drops from an
// ability although its raw text still says them:
//   - "card with mana value N or less" on a Reanimate (Sun Titan, General Leo
//     Cristophe, Phoenix Down returned any card);
//   - "amass Orcs N", exported as a plain 0/0 "zombie_army" token.

var (
	reanimateMVRE = regexp.MustCompile(`return (?:up to one )?target [a-z ]*card with mana value (\d+) or less from your graveyard`)
	amassTypeNRE  = regexp.MustCompile(`amass ([a-z]+?)s (\d+)`)
)

func postProcessEffectLimits(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			a.Effect = restoreEffectLimits(a.Effect, strings.ToLower(a.Raw))
		case *gameast.Activated:
			a.Effect = restoreEffectLimits(a.Effect, strings.ToLower(a.Raw))
		case *gameast.Static:
			// "Zack Fair enters with a +1/+1 counter on it" arrives as a bare tag.
			if m := a.Modification; m != nil && m.ModKind == "custom" && len(m.Args) == 1 && m.Args[0] == "zack_fair_etb_with_counter" {
				m.ModKind, m.Args = "etb_with_counters", []interface{}{1, "+1/+1"}
			}
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" && len(a.Modification.Args) == 1 {
				if e, ok := a.Modification.Args[0].(gameast.Effect); ok {
					a.Modification.Args[0] = restoreEffectLimits(e, strings.ToLower(a.Raw))
				}
			}
		}
	}
	for _, f := range card.Faces {
		postProcessEffectLimits(f)
	}
}

func restoreEffectLimits(e gameast.Effect, raw string) gameast.Effect {
	switch x := e.(type) {
	case *gameast.Optional_:
		x.Body = restoreEffectLimits(x.Body, raw)
	case *gameast.Sequence:
		for i := range x.Items {
			x.Items[i] = restoreEffectLimits(x.Items[i], raw)
		}
	case *gameast.Choice:
		for i := range x.Options {
			x.Options[i] = restoreEffectLimits(x.Options[i], raw)
		}
	case *gameast.Reanimate:
		if m := reanimateMVRE.FindStringSubmatch(raw); m != nil && x.Query.ManaValueOp == "" {
			n, _ := strconv.Atoi(m[1])
			x.Query.ManaValueOp, x.Query.ManaValue = "<=", &n
		}
	case *gameast.CreateToken:
		if len(x.Types) != 1 || x.Types[0] != "zombie_army" {
			return e
		}
		if m := amassTypeNRE.FindStringSubmatch(raw); m != nil {
			n, _ := strconv.Atoi(m[2])
			return &gameast.ModificationEffect{ModKind: "amass", Args: []interface{}{n, m[1]}}
		}
	}
	return e
}
