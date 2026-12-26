package gameengine

import (
	"slices"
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
	clause := enchantClauseText(card)
	// "Enchant creature with another Aura attached to it" (Daybreak
	// Coronet) and multi-type clauses ("enchant artifact or creature you
	// control": Moonlit Meditation) are not single-base filters; check
	// every permanent against the same clause the attachment SBA uses
	// (tape r12 g1102 #392, g1106 #176: both were cast with nothing legal
	// to enchant).
	if cardHasType(card, "aura") && (strings.Contains(clause, " with another aura attached") || len(parseEnchantKinds(card)) > 1) {
		return auraClauseTargetExists(gs, seatIdx, card, clause)
	}
	f, ok := auraEnchantFilter(card)
	if !ok {
		return true
	}
	return hasLegalCastTarget(gs, seatIdx, card, f)
}

func auraClauseTargetExists(gs *GameState, seatIdx int, card *Card, clause string) bool {
	if gs == nil {
		return true
	}
	if slices.Contains(parseEnchantKinds(card), "player") {
		return true
	}
	probe := &Permanent{Card: card, Controller: seatIdx, Owner: seatIdx}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.Card == nil || p.PhasedOut || !CanBeTargetedBy(gs, p, seatIdx) {
				continue
			}
			if !auraTargetMatchesEnchantClause(gs, probe, p) {
				continue
			}
			return true
		}
	}
	return false
}
