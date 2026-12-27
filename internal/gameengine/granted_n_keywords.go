package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// granted_n_keywords.go — granting a keyword that carries a number
// ("annihilator 2", "afflict 3").
//
// "Enchanted creature gets +10/+10 and has trample and annihilator 2"
// (Eldrazi Conscription) and "Other Zombies you control have afflict 3"
// (Lost Monarch of Ifnir) granted only the plain keywords around the
// numbered one: the grant vocabularies are bare words, so "annihilator 2"
// was dropped, and GetAnnihilatorN / GetAfflictN read N from the card's
// printed AST only. Tape r17 g1605 #1939-#1962: the enchanted Hollowhenge
// Overlord attacked and annihilator never triggered; g1604 #1849: Varina
// was blocked with Lost Monarch out and no 3-life loss followed.
//
// A numbered keyword is granted as a Keyword ability (name + N) in layer
// 6, so the layer-aware keyword query sees it and the N is readable from
// the effective abilities. Each instance triggers separately (CR
// 702.86b, 702.130b), so the N values add up.

var grantedNKeywordRE = regexp.MustCompile(`^(annihilator|afflict) (\d+)$`)

// grantedNKeyword splits "annihilator 2" into ("annihilator", 2).
func grantedNKeyword(kw string) (string, int, bool) {
	m := grantedNKeywordRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(kw)))
	if m == nil {
		return "", 0, false
	}
	n, err := strconv.Atoi(m[2])
	if err != nil || n <= 0 {
		return "", 0, false
	}
	return m[1], n, true
}

// keywordNTotal sums N over every instance of the numbered keyword p has
// now: printed and granted, through the layer system. Without a game
// state it reads the printed AST.
func keywordNTotal(gs *GameState, p *Permanent, name string) int {
	if gs == nil {
		return keywordNFromAST(p, name)
	}
	total := 0
	for _, ab := range GetEffectiveCharacteristics(gs, p).Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if !ok || !strings.EqualFold(strings.TrimSpace(kw.Name), name) || len(kw.Args) == 0 {
			continue
		}
		switch v := kw.Args[0].(type) {
		case float64:
			total += int(v)
		case int:
			total += v
		}
	}
	return total
}
