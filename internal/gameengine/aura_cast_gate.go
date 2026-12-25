package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// aura_cast_gate.go — an Aura spell targets the object it will enchant
// (rule 303.4a), so it can't be cast with nothing legal to enchant. Tape r6
// g502/g506: Ethereal Armor, Super-Soldier Serum and All That Glitters were
// cast while their controller had no creature, entered, and went straight
// to the graveyard as a state-based action.

// auraEnchantFilter reads an Aura card's "Enchant <X>" keyword into the
// target filter its cast uses. ok=false for a card that isn't an Aura, an
// "enchant player" Aura, or a wording this doesn't read (never refused).
func auraEnchantFilter(card *Card) (gameast.Filter, bool) {
	if card == nil || card.AST == nil || !cardHasType(card, "aura") {
		return gameast.Filter{}, false
	}
	for _, ab := range card.AST.Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if !ok {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(kw.Name))
		rest, ok := strings.CutPrefix(name, "enchant ")
		if !ok {
			continue
		}
		f := gameast.Filter{Quantifier: "one", Targeted: true}
		if r, ok := strings.CutSuffix(rest, " you control"); ok {
			f.YouControl = true
			rest = r
		}
		switch rest {
		case "creature", "artifact", "enchantment", "land", "planeswalker", "permanent":
			f.Base = rest
			return f, true
		}
		return gameast.Filter{}, false
	}
	return gameast.Filter{}, false
}

// auraCastTargetExists: an Aura spell needs a legal object to enchant.
func auraCastTargetExists(gs *GameState, seatIdx int, card *Card) bool {
	f, ok := auraEnchantFilter(card)
	if !ok {
		return true
	}
	return hasLegalCastTarget(gs, seatIdx, card, f)
}
