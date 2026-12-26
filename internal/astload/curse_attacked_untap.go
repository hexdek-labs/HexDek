package astload

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// curse_attacked_untap.go — Curse of Bounty: "Enchant player / Whenever
// enchanted player is attacked, untap all nonland permanents you control.
// Each opponent attacking that player untaps all nonland permanents they
// control."
//
// The exporter wrote the whole card as one "<long-tail:curse_of_bounty>"
// placeholder with no per_card handler, so the Curse attached (player_aura
// .go reads the Curse subtype) and then never triggered. Rebuild it in the
// shape the exporter writes for its siblings (Curse of Opulence, Curse of
// Verbosity): an "enchant player" keyword, the enchanted_player_attacked
// trigger with Dramatic Reversal's untap effect, and the "each opponent
// attacking that player does the same" line the engine's Curse dispatcher
// (gameengine/curse_attacked.go) reads.

const curseAttackedUntapOracle = "whenever enchanted player is attacked, untap all nonland permanents you control. each opponent attacking that player untaps all nonland permanents they control."

func recoverCurseAttackedUntap(card *gameast.CardAST, oracle string) bool {
	found := false
	for _, line := range strings.Split(oracle, "\n") {
		l := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(line, "’", "'")))
		if l == curseAttackedUntapOracle {
			found = true
		}
	}
	if !found {
		return false
	}
	card.Abilities = []gameast.Ability{
		&gameast.Keyword{Name: "enchant player", Raw: "enchant player"},
		&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "enchanted_player_attacked"},
			Effect: &gameast.UntapEffect{Target: gameast.Filter{
				Base: "permanent", Quantifier: "all", YouControl: true, Extra: []string{"non-land"},
			}},
			Raw: "whenever enchanted player is attacked, untap all nonland permanents you control",
		},
		&gameast.Static{
			Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{
				&gameast.Modification{ModKind: "parsed_effect_residual", Args: []interface{}{"each opp attacking that player does the same"}},
			}},
			Raw:          "each opponent attacking that player does the same",
		},
	}
	return true
}
