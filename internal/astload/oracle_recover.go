package astload

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// oracle_recover.go — Distortion Strike (tape r9 g802, r10 g902): the
// exporter wrote the whole card as one "<long-tail:distortion_strike>"
// placeholder, so the spell did nothing and, lacking a rebound keyword
// node, went to the graveyard instead of rebounding. Recover from the
// row's Oracle text:
//
//   - a "Rebound (" keyword line adds a rebound Keyword node when none is
//     present;
//   - a card that is only a long-tail placeholder and whose first line is
//     "Target creature gets +N/+M until end of turn and can't be blocked
//     this turn." gets the same typed spell effect the exporter writes for
//     Taigam's Strike (a Buff then the can't-be-blocked restriction).

var (
	reboundLineRE     = regexp.MustCompile(`(?m)^Rebound \(`)
	pumpUnblockableRE = regexp.MustCompile(`^target creature gets \+(\d+)/\+(\d+) until end of turn and can't be blocked this turn\.?$`)
)

func postProcessOracleRecover(card *gameast.CardAST, oracle string) {
	if card == nil || oracle == "" {
		return
	}
	if reboundLineRE.MatchString(oracle) && !hasKeywordNode(card, "rebound") {
		card.Abilities = append(card.Abilities, &gameast.Keyword{Name: "rebound", Raw: "rebound"})
	}
	if len(card.Abilities) == 0 || !isLongTailPlaceholder(card.Abilities[0]) {
		return
	}
	if recoverCurseAttackedUntap(card, oracle) {
		return
	}
	first := strings.ToLower(strings.TrimSpace(strings.SplitN(oracle, "\n", 2)[0]))
	first = strings.ReplaceAll(first, "’", "'")
	if m := pumpUnblockableRE.FindStringSubmatch(first); m != nil {
		p, _ := strconv.Atoi(m[1])
		t, _ := strconv.Atoi(m[2])
		raw := strings.TrimSuffix(first, ".")
		card.Abilities[0] = &gameast.Static{
			Modification: &gameast.Modification{
				ModKind: "typed_spell_effect",
				Args: []interface{}{&gameast.Sequence{Items: []gameast.Effect{
					&gameast.Buff{
						Power: p, Toughness: t,
						Target:   gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true},
						Duration: "until_end_of_turn",
					},
					&gameast.ModificationEffect{ModKind: "restriction", Args: []interface{}{"target creature can't be blocked this turn"}},
				}}},
			},
			Raw: raw,
		}
	}
}

func hasKeywordNode(card *gameast.CardAST, name string) bool {
	for _, ab := range card.Abilities {
		if k, ok := ab.(*gameast.Keyword); ok && strings.EqualFold(k.Name, name) {
			return true
		}
	}
	return false
}

func isLongTailPlaceholder(ab gameast.Ability) bool {
	st, ok := ab.(*gameast.Static)
	return ok && st.Modification != nil && st.Modification.ModKind == "custom" && strings.HasPrefix(st.Raw, "<long-tail:")
}
