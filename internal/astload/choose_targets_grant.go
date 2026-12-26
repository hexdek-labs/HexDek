package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// choose_targets_grant.go — "Choose any number of target creatures. Each
// of those creatures gains <keyword> until end of turn." (Cauldron Haze;
// Cauldron of Souls' {T} ability).
//
// The exporter splits it into a parsed_effect_residual "choose any number
// of target creatures" (a spell-body Static, or the Activated ability's
// effect) followed by a parsed_tail Static "each of those creatures gains
// persist until end of turn". Neither half did anything (tape r11: Cauldron
// Haze resolved granting nothing). The controller's choice for a grant
// like persist is its own creatures, so the pair becomes one GrantAbility
// on each creature you control until end of turn.

var chooseTargetsGrantTailRE = regexp.MustCompile(`^each of those creatures gains ([a-z ]+) until end of turn\.?$`)

const chooseAnyNumberTargetCreatures = "choose any number of target creatures"

func postProcessChooseTargetsGrant(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for i := 0; i+1 < len(card.Abilities); i++ {
		tail, ok := card.Abilities[i+1].(*gameast.Static)
		if !ok || tail.Modification == nil || tail.Modification.ModKind != "parsed_tail" || len(tail.Modification.Args) == 0 {
			continue
		}
		txt, _ := tail.Modification.Args[0].(string)
		m := chooseTargetsGrantTailRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(txt)))
		if m == nil {
			continue
		}
		grant := &gameast.GrantAbility{
			AbilityName: strings.TrimSpace(m[1]),
			Target:      gameast.Filter{Base: "creature", Quantifier: "each", YouControl: true},
			Duration:    "until_end_of_turn",
		}
		switch a := card.Abilities[i].(type) {
		case *gameast.Activated:
			if !isChooseAnyNumberResidual(a.Effect) {
				continue
			}
			a.Effect = grant
		case *gameast.Static:
			if a.Modification == nil || a.Modification.ModKind != "typed_spell_effect" || len(a.Modification.Args) != 1 {
				continue
			}
			if !isChooseAnyNumberResidualArg(a.Modification.Args[0]) {
				continue
			}
			a.Modification.Args[0] = grant
		default:
			continue
		}
		card.Abilities = append(card.Abilities[:i+1], card.Abilities[i+2:]...)
	}
}

func isChooseAnyNumberResidual(e gameast.Effect) bool {
	m, ok := e.(*gameast.ModificationEffect)
	if !ok || m == nil {
		return false
	}
	return isChooseAnyNumberText(m.ModKind, m.Args)
}

func isChooseAnyNumberResidualArg(arg interface{}) bool {
	switch m := arg.(type) {
	case *gameast.Modification:
		return m != nil && isChooseAnyNumberText(m.ModKind, m.Args)
	case *gameast.ModificationEffect:
		return m != nil && isChooseAnyNumberText(m.ModKind, m.Args)
	}
	return false
}

func isChooseAnyNumberText(kind string, args []interface{}) bool {
	if kind != "parsed_effect_residual" || len(args) == 0 {
		return false
	}
	s, _ := args[0].(string)
	return strings.TrimSpace(strings.ToLower(s)) == chooseAnyNumberTargetCreatures
}
