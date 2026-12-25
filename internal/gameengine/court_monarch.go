package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// court_monarch.go — the Courts' upgrade sentence. Court of Ambition: "At
// the beginning of your upkeep, each opponent loses 3 life unless they
// discard a card. If you're the monarch, instead each opponent loses 6 life
// unless they discard two cards." The second sentence exports as a separate
// Static{if_intervening_tail [state_flag_check monarch, "instead ..."]}
// that nothing read, so the upkeep trigger always did the base effect.

// monarchInsteadText returns the "instead" effect text of src's card when
// its controller is the monarch.
func monarchInsteadText(gs *GameState, src *Permanent) (string, bool) {
	if gs == nil || src == nil || src.Card == nil || src.Card.AST == nil {
		return "", false
	}
	if !IsMonarch(gs, src.Controller) {
		return "", false
	}
	for _, ab := range src.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil {
			continue
		}
		kind, args, ok := modShape(st.Modification)
		if !ok || kind != "if_intervening_tail" || len(args) < 2 {
			continue
		}
		condKind, condArgs, ok := modShape(args[0])
		if !ok || condKind != "state_flag_check" || len(condArgs) < 1 {
			continue
		}
		if flag, _ := condArgs[0].(string); !strings.EqualFold(flag, "monarch") {
			continue
		}
		tail, _ := args[1].(string)
		alt, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(tail)), "instead ")
		if !ok || alt == "" {
			continue
		}
		return alt, true
	}
	return "", false
}
