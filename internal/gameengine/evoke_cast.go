package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// evoke_cast.go — evoke as a real cast option (CR 702.74a).
//
// "Evoke [cost]" means "You may cast this card by paying [cost] rather
// than paying its mana cost" and "When this permanent enters, if its
// evoke cost was paid, its controller sacrifices it." The sacrifice half
// existed (CostMeta["evoke"] at ETB) but CastSpell never offered the
// alternative, so Mulldrifter, Solitude, Endurance and every other evoke
// card could only be hard-cast. The cost is either mana ("Evoke {2}{U}")
// or a card ("Evoke—Exile a white card from your hand", the Modern
// Horizons elementals).

var evokeExileRE = regexp.MustCompile(`^exile an? (white|blue|black|red|green) card from your hand$`)

var evokeColorLetter = map[string]string{"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G"}

// evokeCost reads card's evoke keyword: a mana cost string, or the colour
// of the card it exiles from hand. ok=false when the card has no evoke
// cost the engine can pay.
func evokeCost(card *Card) (mana, exileColor string, ok bool) {
	if card == nil || card.AST == nil {
		return "", "", false
	}
	for _, ab := range card.AST.Abilities {
		kw, isKW := ab.(*gameast.Keyword)
		if !isKW || !strings.EqualFold(strings.TrimSpace(kw.Name), "evoke") || len(kw.Args) == 0 {
			continue
		}
		s, _ := kw.Args[0].(string)
		s = strings.ToLower(strings.TrimSpace(s))
		if strings.HasPrefix(s, "{") {
			return s, "", true
		}
		if m := evokeExileRE.FindStringSubmatch(s); m != nil {
			return "", evokeColorLetter[m[1]], true
		}
		return "", "", false
	}
	return "", "", false
}

// evokeCostFor is evokeCost plus a cheaper evoke cost another permanent grants:
// "Elemental permanent spells you cast from your hand gain evoke {4}"
// (Ashling, the Limitless; the exporter keeps it as a custom marker).
func evokeCostFor(gs *GameState, seatIdx int, card *Card) (mana, exileColor string, ok bool) {
	mana, exileColor, ok = evokeCost(card)
	if card == nil || exileColor != "" || ok && cmcFromManaCostString(mana) <= 4 ||
		!cardHasType(card, "elemental") || cardHasType(card, "instant") || cardHasType(card, "sorcery") {
		return
	}
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut || gs.HasLostAllAbilities(p) {
			continue
		}
		for _, ab := range p.Card.AST.Abilities {
			if st, isSt := ab.(*gameast.Static); isSt && st.Modification != nil && st.Modification.ModKind == "custom" &&
				modArgString(st.Modification.Args, 0) == "ashling_grant_evoke_4_to_elemental_spells" {
				return "{4}", "", true
			}
		}
	}
	return
}

// EvokeManaCost is what seatIdx would pay to evoke card now. ok=false when it
// has no evoke cost in mana.
func EvokeManaCost(gs *GameState, seatIdx int, card *Card) (cost int, ok bool) {
	mana, _, ok := evokeCostFor(gs, seatIdx, card)
	if !ok || mana == "" {
		return 0, false
	}
	return EffectiveAlternativeCost(gs, card, seatIdx, cmcFromManaCostString(mana), CastContext{}), true
}

// CanPayEvoke reports whether seatIdx's mana pool covers card's evoke cost.
func CanPayEvoke(gs *GameState, seatIdx int, card *Card) bool {
	cost, ok := EvokeManaCost(gs, seatIdx, card)
	if !ok {
		return false
	}
	mana, _, _ := evokeCostFor(gs, seatIdx, card)
	seat := gs.Seats[seatIdx]
	return EnsureTypedPool(seat).Total() >= cost && altCostColourOK(seat, mana)
}
