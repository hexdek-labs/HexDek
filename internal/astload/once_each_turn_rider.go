package astload

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// once_each_turn_rider.go — prod hang 2026-12-27. Ondu Spiritdancer:
// "Whenever an enchantment you control enters, you may create a token
// that's a copy of it. Do this only once each turn." The exporter writes
// the second sentence as its own Static (once_per_turn) instead of the
// trigger's TimingRestriction, so the limit never applied: each token
// copy entered and triggered another copy, an unbounded loop that piled
// up 277 continuous effects and hung the server for an hour. The same
// shape is on ~35 cards ("do this only once each turn", "this ability
// triggers only once each turn"). The standalone rider binds to the
// triggered ability printed just before it.

func isOnceEachTurnRider(ab gameast.Ability) bool {
	st, ok := ab.(*gameast.Static)
	if !ok || st == nil {
		return false
	}
	r := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(st.Raw)), ".")
	return r == "do this only once each turn" || r == "this ability triggers only once each turn"
}

func postProcessOnceEachTurnRider(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for i := 1; i < len(card.Abilities); i++ {
		if !isOnceEachTurnRider(card.Abilities[i]) {
			continue
		}
		if t, ok := card.Abilities[i-1].(*gameast.Triggered); ok && t != nil && t.TimingRestriction == "" {
			t.TimingRestriction = "once_per_turn"
		}
	}
	for _, f := range card.Faces {
		postProcessOnceEachTurnRider(f)
	}
}
