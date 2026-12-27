package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// damage_equal_tail.go — "Fling deals damage equal to the sacrificed
// creature's power to any target." (Fling, Thud, Kazuul's Fury, Pyrrhic
// Blast, Rite of Consumption).
//
// The exporter keeps the sentence as parsed_tail text with no Damage node,
// so the spell resolved and dealt nothing (lane 30 parsed_tail probe:
// SILENT). This rebuilds it as a Damage whose amount is the ScalingAmount
// the engine already evaluates for the same wording on other effects:
// object_stat (var_amounts.go — the sacrificed creature's power reads the
// cost's sacrificed permanent).

var damageEqualTailRE = regexp.MustCompile(`^~ deals damage equal to (.+?) to (any target|target creature or planeswalker|target creature|target player or planeswalker|target player|target opponent)$`)

func postProcessDamageEqualTail(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "parsed_tail" || len(st.Modification.Args) == 0 {
			continue
		}
		txt, _ := st.Modification.Args[0].(string)
		low := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(txt)), ".")
		m := damageEqualTailRE.FindStringSubmatch(low)
		if m == nil {
			continue
		}
		// Only the amount the engine evaluates to the right object: the
		// creature sacrificed to pay the spell's cost. "The exiled card's
		// power" / "that card's mana value" would fall back to the target's
		// stats, and "the number of …" counts already resolve through the
		// parsed_tail spell-body path, so those stay as exported.
		if m[1] != "the sacrificed creature's power" {
			continue
		}
		amount := varAmountScaling(low, false)
		if amount == nil {
			continue
		}
		var target gameast.Filter
		switch m[2] {
		case "any target":
			target = gameast.Filter{Base: "target", Quantifier: "any"}
		case "target creature or planeswalker", "target creature":
			target = gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true}
		case "target player or planeswalker", "target player":
			target = gameast.Filter{Base: "player", Quantifier: "one", Targeted: true}
		case "target opponent":
			target = gameast.Filter{Base: "opponent", Quantifier: "one", Targeted: true}
		}
		st.Modification = &gameast.Modification{
			ModKind: "typed_spell_effect",
			Args:    []interface{}{&gameast.Damage{Amount: *gameast.NumScaling(amount), Target: target}},
		}
	}
	for _, f := range card.Faces {
		postProcessDamageEqualTail(f)
	}
}
