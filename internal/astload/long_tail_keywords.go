package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// long_tail_keywords.go — a row whose body the exporter replaced with a
// `<long-tail:slug>` placeholder loses its printed keyword lines too:
// King of the Oathbreakers' AST is a single custom static, so it had no
// Flying and a Puresteel Paladin blocked it (tape r14 g1302 #455). 110
// prod rows carry a long-tail placeholder plus a keyword-only oracle line
// ("Flying", "Flying, vigilance") that has no Keyword node.
//
// Each keyword-only line of the oracle text is re-added as Keyword nodes.
// Only evergreen keywords with no parameter are recovered, and only on
// single-faced rows (a DFC's oracle text interleaves both faces).

var longTailKeywords = map[string]bool{
	"flying": true, "reach": true, "vigilance": true, "trample": true, "haste": true,
	"deathtouch": true, "lifelink": true, "menace": true, "first strike": true,
	"double strike": true, "hexproof": true, "indestructible": true, "defender": true,
	"flash": true, "shroud": true, "prowess": true,
}

var reminderTextRE = regexp.MustCompile(`\([^)]*\)`)

func postProcessLongTailKeywords(card *gameast.CardAST, oracle string) {
	if card == nil || oracle == "" || len(card.Faces) > 0 || strings.Contains(card.Name, " // ") {
		return
	}
	longTail := false
	for _, ab := range card.Abilities {
		if st, ok := ab.(*gameast.Static); ok && strings.HasPrefix(strings.TrimSpace(st.Raw), "<long-tail") {
			longTail = true
			break
		}
	}
	if !longTail {
		return
	}
	for _, line := range strings.Split(oracle, "\n") {
		line = strings.ToLower(strings.TrimSpace(reminderTextRE.ReplaceAllString(line, "")))
		if line == "" {
			continue
		}
		var kws []string
		ok := true
		for _, p := range strings.Split(line, ",") {
			p = strings.TrimSpace(p)
			if !longTailKeywords[p] {
				ok = false
				break
			}
			kws = append(kws, p)
		}
		if !ok {
			continue
		}
		for _, kw := range kws {
			if !hasKeywordNode(card, kw) {
				card.Abilities = append(card.Abilities, &gameast.Keyword{Name: kw, Raw: kw})
			}
		}
	}
}
