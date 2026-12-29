package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// quoted_mana_grant.go — "Lands you control have '{T}: Add one mana of any
// color.'" (Chromatic Lantern, Cryptolith Rite, Tyvar Kell's elves ...).
//
// The prod export cut these lines at the ':' inside the quote, giving an
// Activated node whose Cost.Extra is `<subject> have "{t}` with the quoted
// add_mana as its effect; the engine reads that node as a mana grant
// (gameengine/granted_mana.go). The 2026-12-29 re-export keeps the whole
// line as one Static{parsed_tail} string instead, so the grant was lost:
// Chromatic Lantern's lands stopped making any colour and Cryptolith Rite's
// creatures stopped tapping for mana. The loader rewrites the plain shape
// (exact cost {T}, unrestricted "one mana of any color" or fixed symbols)
// back into the node the grant reader takes. Restricted mana ("spend this
// mana only ...") and other wordings stay as they are.

var quotedManaGrantRE = regexp.MustCompile(`^(.+? (?:has|have)) "\{t\}: add (one mana of any color|(?:\{[wubrgc]\})+)\.?"\.?$`)
var manaSymbolRE = regexp.MustCompile(`\{([wubrgc])\}`)

func postProcessQuotedManaGrant(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for i, ab := range card.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "parsed_tail" || len(st.Modification.Args) == 0 {
			continue
		}
		text, _ := st.Modification.Args[0].(string)
		text = strings.ToLower(strings.TrimSpace(text))
		m := quotedManaGrantRE.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		eff := &gameast.AddMana{}
		if m[2] == "one mana of any color" {
			eff.AnyColorCount = 1
		} else {
			for _, s := range manaSymbolRE.FindAllStringSubmatch(m[2], -1) {
				eff.Pool = append(eff.Pool, gameast.ManaSymbol{Raw: s[0], Color: []string{strings.ToUpper(s[1])}})
			}
		}
		card.Abilities[i] = &gameast.Activated{
			Cost:   gameast.Cost{Extra: []string{m[1] + ` "{t}`}},
			Effect: eff,
			Raw:    text,
		}
	}
	for _, f := range card.Faces {
		postProcessQuotedManaGrant(f)
	}
}
