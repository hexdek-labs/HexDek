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
// (exact cost {T}, unrestricted "N mana of any (one) color" or fixed symbols;
// parsed_tail, aura_inline_ability, equip_inline_ability and
// group_quoted_ability_grant all carry it)
// back into the node the grant reader takes. Restricted mana ("spend this
// mana only ...") and other wordings stay as they are.

var quotedManaGrantRE = regexp.MustCompile(`^(.+? (?:has|have)(?: [a-z{}0-9 ,+/]+? and)?) "\{t\}: add ((one|two|three) mana of any (?:one )?color|(?:\{[wubrgc]\})+)\.?"\.?$`)

// quotedGrantKinds are the Static shapes the re-export gives a quoted
// grant line; the full line is the Static's Raw (parsed_tail also carries
// it as its argument).
var quotedGrantKinds = map[string]bool{
	"parsed_tail": true, "aura_inline_ability": true, "equip_inline_ability": true,
	"group_quoted_ability_grant": true,
	// The live re-export's other shapes for the same line: Rishkar's
	// "each creature you control with a counter on it has ..."
	// (pronoun_quoted_grant), Jiang Yanggu's (anthem_by_counter_presence),
	// Great Divide Guide / Brightcap Badger's (typed_spell_effect over
	// residual text), and the two that also carry a pump or a keyword,
	// Esika (group_kw_and_quoted_grant) and Summoning Materia
	// (equip_buff_grant), which keep their static (quotedGrantKeepsStatic).
	"pronoun_quoted_grant": true, "anthem_by_counter_presence": true, "typed_spell_effect": true,
	"group_kw_and_quoted_grant": true, "equip_buff_grant": true,
}

// quotedGrantKeepsStatic: the static also grants a keyword or a pump, so
// the grant node is added next to it instead of replacing it.
var quotedGrantKeepsStatic = map[string]bool{"group_kw_and_quoted_grant": true, "equip_buff_grant": true}

var anyColorCounts = map[string]int{"one": 1, "two": 2, "three": 3}
var manaSymbolRE = regexp.MustCompile(`\{([wubrgc])\}`)

func postProcessQuotedManaGrant(card *gameast.CardAST) {
	if card == nil {
		return
	}
	var added []gameast.Ability
	for i, ab := range card.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || !quotedGrantKinds[st.Modification.ModKind] {
			continue
		}
		text := st.Raw
		if st.Modification.ModKind == "parsed_tail" && len(st.Modification.Args) > 0 {
			if a, ok := st.Modification.Args[0].(string); ok {
				text = a
			}
		}
		text = strings.ToLower(strings.TrimSpace(text))
		m := quotedManaGrantRE.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		eff := &gameast.AddMana{}
		if m[3] != "" {
			eff.AnyColorCount = anyColorCounts[m[3]]
		} else {
			for _, s := range manaSymbolRE.FindAllStringSubmatch(m[2], -1) {
				eff.Pool = append(eff.Pool, gameast.ManaSymbol{Raw: s[0], Color: []string{strings.ToUpper(s[1])}})
			}
		}
		grant := &gameast.Activated{
			Cost:   gameast.Cost{Extra: []string{m[1] + ` "{t}`}},
			Effect: eff,
			Raw:    text,
		}
		if quotedGrantKeepsStatic[st.Modification.ModKind] {
			added = append(added, grant)
		} else {
			card.Abilities[i] = grant
		}
	}
	card.Abilities = append(card.Abilities, added...)
	for _, f := range card.Faces {
		postProcessQuotedManaGrant(f)
	}
}
