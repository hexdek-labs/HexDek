package astload

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// postProcessSacrificeGreatest recovers "… sacrifices a creature with the
// greatest power / mana value among creatures they control" (#1399). The
// export keeps only "sacrifices a creature", so Flare of Malice made each
// opponent sacrifice whichever creature it liked least (a 2/2 token over a
// four-drop). The loader marks the Sacrifice node; resolveSacrifice limits
// the choice to the creatures tied for the greatest value.
func postProcessSacrificeGreatest(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		raw := ""
		switch a := ab.(type) {
		case *gameast.Triggered:
			raw = a.Raw
		case *gameast.Activated:
			raw = a.Raw
		case *gameast.Static:
			raw = a.Raw
		}
		low := strings.ToLower(raw)
		if !strings.Contains(low, "sacrifice") {
			continue
		}
		greatest := ""
		switch {
		case strings.Contains(low, "with the greatest mana value"):
			greatest = "mana_value"
		case strings.Contains(low, "with the greatest power"):
			greatest = "power"
		default:
			continue
		}
		forEachSacrifice(ab, func(s *gameast.Sacrifice) {
			if s.Actor == "controller" || s.Actor == "" || s.Actor == "self" {
				return // "sacrifice a creature" as a cost-like clause, not the edict
			}
			s.Greatest = greatest
		})
	}
	for _, f := range card.Faces {
		postProcessSacrificeGreatest(f)
	}
}

func forEachSacrifice(ab gameast.Ability, fn func(*gameast.Sacrifice)) {
	var visit func(eff gameast.Effect)
	visit = func(eff gameast.Effect) {
		switch e := eff.(type) {
		case *gameast.Sacrifice:
			if e != nil {
				fn(e)
			}
		case *gameast.Sequence:
			if e != nil {
				for _, it := range e.Items {
					visit(it)
				}
			}
		}
	}
	switch a := ab.(type) {
	case *gameast.Triggered:
		visit(a.Effect)
	case *gameast.Activated:
		visit(a.Effect)
	case *gameast.Static:
		if a.Modification != nil && len(a.Modification.Args) > 0 &&
			(a.Modification.ModKind == "typed_spell_effect" || a.Modification.ModKind == "spell_effect") {
			if eff, ok := a.Modification.Args[0].(gameast.Effect); ok {
				visit(eff)
			}
		}
	}
}
