package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// gain_control_all_that_player.go — "Whenever this creature deals combat
// damage to a player, gain control of all artifacts that player controls"
// (Hellkite Tyrant). The exporter left the effect as an untyped_effect
// Modification that nothing resolves, so the trigger did nothing (lane 28
// probe, #1847). Rebuild it as a GainControl over every permanent of the
// named types the trigger's event player controls (that_player_controls,
// narrowed by the engine to the damaged player).

var gainControlAllThatPlayerRE = regexp.MustCompile(`^gain control of all ([a-z ,]+?) that player controls$`)

func postProcessGainControlAllThatPlayer(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok {
			continue
		}
		m, ok := t.Effect.(*gameast.ModificationEffect)
		if !ok || m.ModKind != "untyped_effect" || len(m.Args) == 0 {
			continue
		}
		txt, _ := m.Args[0].(string)
		mm := gainControlAllThatPlayerRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(txt)))
		if mm == nil {
			continue
		}
		f, ok := libraryTuckFilter(placeholderFlickerNoun(mm[1]))
		if !ok || f.YouControl || f.OpponentControls {
			continue
		}
		f.Quantifier, f.Targeted = "all", false
		f.Extra = append(f.Extra, ThatPlayerControlsExtra)
		t.Effect = &gameast.GainControl{Target: f, Duration: "permanent"}
	}
	for _, face := range card.Faces {
		postProcessGainControlAllThatPlayer(face)
	}
}
