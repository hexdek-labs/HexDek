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
// Control Magic did nothing at all.
//
// The exporter now runs the grammar first. When it parses the card with
// no parse error, the row carries the grammar's abilities with the stub's
// placeholders appended as markers whose raw text starts "<yield:" (the
// stub's own raw with "yield:" inserted). This pass decides which one the
// engine uses:
//
//   - a Go per_card handler implements the card (PlaceholderHandled):
//     keep the stub (its raw text restored) and the keywords only,
//     exactly the shape the handler was written against, so nothing
//     fires twice;
//   - otherwise: drop the markers; the grammar's abilities are the card.
//
// A row with no "<yield:" marker (the grammar still fails, or the stub
// never yields) is left as exported.

// PlaceholderHandled reports whether a per_card handler implements the
// named card. Installed by the per_card package at init; nil means no
// handlers are linked in (offline tools), so every stub yields.
var PlaceholderHandled func(name string) bool

const yieldMarkerPrefix = "<yield:"

func postProcessLongTailYield(card *gameast.CardAST) {
	if card == nil {
		return
	}
	markers := 0
	for _, ab := range card.Abilities {
		if strings.HasPrefix(abilityRawText(ab), yieldMarkerPrefix) {
			markers++
		}
	}
	if markers == 0 {
		return
	}
	handled := PlaceholderHandled != nil && PlaceholderHandled(card.Name)
	kept := card.Abilities[:0]
	for _, ab := range card.Abilities {
		marker := strings.HasPrefix(abilityRawText(ab), yieldMarkerPrefix)
		_, keyword := ab.(*gameast.Keyword)
		switch {
		case handled && marker:
			setAbilityRawText(ab, "<"+strings.TrimPrefix(abilityRawText(ab), yieldMarkerPrefix))
			kept = append(kept, ab)
		case handled && keyword, !handled && !marker:
			kept = append(kept, ab)
		}
	}
	card.Abilities = kept
}

func abilityRawText(ab gameast.Ability) string {
	switch a := ab.(type) {
	case *gameast.Static:
		return a.Raw
	case *gameast.Triggered:
		return a.Raw
	case *gameast.Activated:
		return a.Raw
	}
	return ""
}

func setAbilityRawText(ab gameast.Ability, raw string) {
	switch a := ab.(type) {
	case *gameast.Static:
		a.Raw = raw
	case *gameast.Triggered:
		a.Raw = raw
	case *gameast.Activated:
		a.Raw = raw
	}
}
