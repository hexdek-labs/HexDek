package astload

import (
	"reflect"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// dealt_damage_to_you.go — "destroy target creature that dealt damage to
// you this turn" (Giltspire Avenger, Spear of Heliod, Otherworldly Escort,
// Reciprocate; Retaliate's "destroy all creatures that ...").
//
// The export keeps only "target creature" / "all creatures", so the
// restriction was lost (tape r19 g1801: Giltspire Avenger destroyed a
// creature every upkeep). The filter is marked with DealtDamageToYouExtra,
// which the engine binds to the ability's controller and enforces
// (gameengine dealt_damage_to_you.go).

// DealtDamageToYouExtra marks a creature filter restricted to creatures
// that dealt damage to the ability's controller this turn.
const DealtDamageToYouExtra = "dealt_damage_to_you_this_turn"

func recoverDealtDamageToYou(raw string, root interface{}) {
	r := strings.ToLower(raw)
	if !strings.Contains(r, "creature that dealt damage to you this turn") &&
		!strings.Contains(r, "creatures that dealt damage to you this turn") {
		return
	}
	var fs []*gameast.Filter
	filtersWithBase(reflect.ValueOf(root), "creature", &fs, 0)
	if len(fs) != 1 {
		return
	}
	addExtra(fs[0], DealtDamageToYouExtra)
}

func postProcessDealtDamageToYou(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			recoverDealtDamageToYou(a.Raw, a.Effect)
		case *gameast.Triggered:
			recoverDealtDamageToYou(a.Raw, a.Effect)
		case *gameast.Static:
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" {
				recoverDealtDamageToYou(a.Raw, a.Modification.Args)
			}
		}
	}
	for _, f := range card.Faces {
		postProcessDealtDamageToYou(f)
	}
}
