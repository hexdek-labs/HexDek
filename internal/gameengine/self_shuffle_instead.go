package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// self_shuffle_instead.go — "If <this card> would be put into a graveyard
// from anywhere, reveal it and shuffle it into its owner's library instead."
// (Blightsteel Colossus, Darksteel Colossus, Progenitus, Legacy Weapon,
// Nexus of Fate.)
//
// The export keeps the sentence as if_intervening_tail(this_would_zone_change
// die_anywhere, "... shuffle it into its owner's library instead"), which
// nothing read: Blightsteel Colossus died to -X/-X and stayed in the
// graveyard. It is a replacement effect of the card itself that works in
// every zone, so it is applied where every move to a graveyard is decided
// (fireZoneChangeInner). With Rest in Peace also applying, the owner picks
// the order (CR 616.1, 616.1e) and picks this one, which keeps the card.

// shufflesIntoLibraryInsteadOfGraveyard reports whether card's own text
// replaces its being put into a graveyard with a shuffle into its owner's
// library.
func shufflesIntoLibraryInsteadOfGraveyard(card *Card) bool {
	if card == nil || card.AST == nil {
		return false
	}
	for _, ab := range card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "if_intervening_tail" || len(st.Modification.Args) < 2 {
			continue
		}
		cond, ok := st.Modification.Args[0].(*gameast.Modification)
		if !ok || cond.ModKind != "this_would_zone_change" || len(cond.Args) == 0 {
			continue
		}
		if when, _ := cond.Args[0].(string); when != "die_anywhere" {
			continue
		}
		tail, _ := st.Modification.Args[1].(string)
		if strings.Contains(strings.ToLower(tail), "shuffle it into its owner's library instead") {
			return true
		}
	}
	return false
}
