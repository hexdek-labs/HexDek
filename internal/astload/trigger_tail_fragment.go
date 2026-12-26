package astload

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// trigger_tail_fragment.go — "At the beginning of each player's end step,
// this enchantment deals X damage to that player, where X is the number of
// untapped lands they control" (Citadel of Pain), "At the beginning of each
// player's draw step, that player loses 3 life, searches their library for
// a card, ..." (Mornsong Aria), and ~95 other "each player's / each
// opponent's / enchanted player's <step>" triggers.
//
// The exporter's trigger regex stops at the possessive apostrophe, so the
// trigger keeps only the owner word ("player", "opponent") as its phase and
// the rest of the sentence — "'s end step, <effect>" — falls through to the
// catch-all phrase rule, which wraps it as Modification
// "trigger_tail_fragment". The engine only logs that kind, so the trigger
// fired and did nothing.
//
// Rewrite the fragment to parsed_tail, which the engine resolves from text
// (gameengine/residual_that_player_step.go reads the "that player" shapes).
// The step itself is read off the raw clause by the phase dispatcher. An
// effect led by an intervening "if" ("if that player has no cards in hand,
// ...") is left as it was: the trigger-time check (CR 603.4) runs before
// "that player" is bound, so it cannot be evaluated correctly yet.

func postProcessTriggerTailFragment(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok {
			continue
		}
		me, ok := t.Effect.(*gameast.ModificationEffect)
		if !ok || me.ModKind != "trigger_tail_fragment" || len(me.Args) == 0 {
			continue
		}
		frag, _ := me.Args[0].(string)
		body := triggerTailFragmentBody(frag)
		if body == "" {
			continue
		}
		if strings.HasPrefix(body, "if ") {
			continue
		}
		t.Effect = &gameast.ModificationEffect{ModKind: "parsed_tail", Args: []interface{}{body}}
	}
	for _, f := range card.Faces {
		postProcessTriggerTailFragment(f)
	}
}

// triggerTailFragmentBody returns the effect text of a "'s <step>, <effect>"
// fragment, or "" when the fragment has no such shape.
func triggerTailFragmentBody(frag string) string {
	f := strings.ToLower(strings.TrimSpace(frag))
	if !strings.HasPrefix(f, "'s ") {
		return ""
	}
	i := strings.Index(f, ",")
	if i < 0 {
		return ""
	}
	return strings.TrimSpace(f[i+1:])
}
