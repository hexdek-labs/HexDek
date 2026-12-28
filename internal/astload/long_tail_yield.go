package astload

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// long_tail_yield.go — the exporter's long-tail stubs
// (scripts/extensions/long_tail_handlers.py) replaced a card's WHOLE AST
// with one `<long-tail:slug>` custom static, because the grammar once
// left one clause of the card unparsed. The grammar has since learned
// most of those clauses, but the stub still won, so a card such as
// Reflector Mage did nothing at all: no enter trigger, no keywords.
//
// The exporter now runs the grammar first. When it parses the card with
// no parse error, the row carries the grammar's abilities with the stub
// appended as a marker. This pass decides which one the engine uses:
//
//   - a Go per_card handler implements the card (PlaceholderHandled):
//     keep the stub and the keywords only, exactly the shape the handler
//     was written against, so nothing fires twice;
//   - otherwise: drop the stub; the grammar's abilities are the card.
//
// A row with the stub alone (the grammar still fails on it) is left as
// exported.

// PlaceholderHandled reports whether a per_card handler implements the
// named card. Installed by the per_card package at init; nil means no
// handlers are linked in (offline tools), so every stub yields.
var PlaceholderHandled func(name string) bool

func isLongTailStub(ab gameast.Ability) bool {
	st, ok := ab.(*gameast.Static)
	return ok && st.Modification != nil && st.Modification.ModKind == "custom" &&
		strings.HasPrefix(st.Raw, "<long-tail:")
}

func postProcessLongTailYield(card *gameast.CardAST) {
	if card == nil {
		return
	}
	stubs, others := 0, 0
	for _, ab := range card.Abilities {
		switch {
		case isLongTailStub(ab):
			stubs++
		case isKeywordAbility(ab):
		default:
			others++
		}
	}
	if stubs == 0 || others == 0 {
		return
	}
	handled := PlaceholderHandled != nil && PlaceholderHandled(card.Name)
	kept := card.Abilities[:0]
	for _, ab := range card.Abilities {
		stub := isLongTailStub(ab)
		if handled && (stub || isKeywordAbility(ab)) || !handled && !stub {
			kept = append(kept, ab)
		}
	}
	card.Abilities = kept
}

func isKeywordAbility(ab gameast.Ability) bool {
	_, ok := ab.(*gameast.Keyword)
	return ok
}
