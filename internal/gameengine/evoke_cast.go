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
