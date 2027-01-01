package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// attack_tax_printed.go — "Creatures can't attack you (or planeswalkers you
// control) unless their controller pays {N} for each creature they control
// that's attacking you" read off the printed static (Propaganda, Ghostly
// Prison, Windborn Muse, Koskun Falls {2}; Baird, Archon of Absolution {1};
// Sphere of Safety {X} = enchantments; Collective Restraint {X} = basic land
// types; Archangel of Tithes {1} while untapped; Norn's Annex {W/P}).
//
// The tax was a table of card names with one amount each (Baird and Archon
// were charged {2}, Archangel of Tithes nothing). The per-attacker amount
// now comes from the card's own sentence; an unknown condition or X
// charges nothing, as a card missing from the table did.

var reAttackTaxStatic = regexp.MustCompile(`^(?:domain - |(as long as this creature is untapped), )?creatures can't attack you(?: or planeswalkers you control)? unless their controller pays \{(\d+|x|w/p)\} for each (?:creature they control that's attacking you|of those creatures)(?:, where x is (.+))?$`)

// printedAttackTax is the per-attacker tax p's printed statics impose on
// creatures attacking its controller.
func printedAttackTax(gs *GameState, p *Permanent) int {
	if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut || gs.HasLostAllAbilities(p) {
		return 0
	}
	tax := 0
	for _, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok {
			continue
		}
		m := reAttackTaxStatic.FindStringSubmatch(strings.ToLower(strings.TrimSpace(st.Raw)))
		if m == nil {
			continue
		}
		if m[1] != "" && p.Tapped {
			continue // "as long as this creature is untapped"
		}
		switch m[2] {
		case "x":
			switch m[3] {
			case "the number of enchantments you control":
				for _, q := range gs.Seats[p.Controller].Battlefield {
					if q != nil && !q.PhasedOut && q.Card != nil && cardHasType(q.Card, "enchantment") {
						tax++
					}
				}
			case "the number of basic land types among lands you control":
				tax += domainCount(gs, p.Controller)
			}
		case "w/p":
			// A Phyrexian white pip: one mana (or 2 life, which the
			// attack-cost payer does not offer).
			tax++
		default:
			n, _ := strconv.Atoi(m[2])
			tax += n
		}
	}
	return tax
}
