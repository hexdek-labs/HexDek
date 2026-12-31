package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// pay_life_for_color.go — "For each {B} in a cost, you may pay 2 life
// rather than pay that mana." (K'rrik, Son of Yawgmoth). Every {B} the
// controller pays is then a Phyrexian {B/P} pip (CR 107.4f), which the
// printed-cost payment already settles with mana or 2 life. Nothing read
// the static, so a K'rrik deck with no Swamp couldn't cast Dark Ritual.

var rePayLifeForColor = regexp.MustCompile(`^for each \{([wubrg])\} in a cost, you may pay 2 life rather than pay that mana$`)

// lifePayableColors are the colours seat may pay with 2 life per pip.
func lifePayableColors(gs *GameState, seat int) map[string]bool {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return nil
	}
	var out map[string]bool
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut || gs.HasLostAllAbilities(p) {
			continue
		}
		for _, ab := range p.Card.AST.Abilities {
			st, ok := ab.(*gameast.Static)
			if !ok {
				continue
			}
			if m := rePayLifeForColor.FindStringSubmatch(strings.ToLower(strings.TrimSpace(st.Raw))); m != nil {
				if out == nil {
					out = map[string]bool{}
				}
				out[strings.ToUpper(m[1])] = true
			}
		}
	}
	return out
}

// spellCostWithLifePips is card's printed cost with each pip of a colour
// seat may pay with life written as its Phyrexian form.
func spellCostWithLifePips(gs *GameState, seat int, card *Card) string {
	if card == nil {
		return ""
	}
	cost := card.ManaCostString
	cols := lifePayableColors(gs, seat)
	if len(cols) == 0 || cost == "" {
		return cost
	}
	for c := range cols {
		cost = strings.NewReplacer("{"+c+"}", "{"+c+"/P}", "{"+strings.ToLower(c)+"}", "{"+c+"/P}").Replace(cost)
	}
	return cost
}
