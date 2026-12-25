package astload

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// leave_graveyard_effect.go — "Whenever one or more cards leave your
// graveyard[ during your turn], <effect>" (Tormod, Ark of Hunger, Fuming
// Effigy, Kheru Goldkeeper, ...).
//
// The exporter doesn't know the verb "leave", so it cut the trigger
// condition after "one or more cards leave" and left the rest of the
// condition at the head of the effect: an untyped_effect whose text is
// "your graveyard, this creature deals 1 damage to each opponent". The
// residual text resolver can't read that. This pass drops the stray
// condition tail so the effect text is just the effect.

func postProcessLeaveGraveyardEffect(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok || !strings.Contains(strings.ToLower(t.Raw), " leave your graveyard") {
			continue
		}
		m, ok := t.Effect.(*gameast.ModificationEffect)
		if !ok || m.ModKind != "untyped_effect" || len(m.Args) == 0 {
			continue
		}
		s, ok := m.Args[0].(string)
		if !ok {
			continue
		}
		for _, lead := range []string{"your graveyard during your turn, ", "your graveyard, "} {
			if rest, cut := strings.CutPrefix(s, lead); cut && strings.TrimSpace(rest) != "" {
				m.Args[0] = rest
				break
			}
		}
	}
	for _, f := range card.Faces {
		postProcessLeaveGraveyardEffect(f)
	}
}
