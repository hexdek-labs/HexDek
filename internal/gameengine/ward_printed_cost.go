package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// ward_printed_cost.go — tape r18 g1702: Chaos Warp targeted Sunset
// Saboteur ("Ward—Discard a card"), the log said ward_paid, and nobody
// discarded anything.
//
// The ward keyword's cost is the keyword node's argument ("{2}", "pay 3
// life", "discard a card", "sacrifice a creature"), but the permanent-scope
// ward check read only Flags["ward_cost"] / Flags["ward_alt_kind"], which
// only a few per_card handlers and the face-down templates stamp. Every
// other warded permanent charged {1}: Ward {2}, {3} and {4} cost {1}, and
// Ward—Pay N life, Ward—Discard a card and Ward—Sacrifice a creature cost
// one mana. printedWardCost reads the printed cost; shapes the payments
// don't model ("{2}, pay 2 life", "collect evidence 4") keep the old
// behaviour.

var (
	reWardMana      = regexp.MustCompile(`^\{(\d+)\}$`)
	reWardLife      = regexp.MustCompile(`^pay (\d+) life$`)
	reWardDiscard   = regexp.MustCompile(`^discard a card$`)
	reWardSacrifice = regexp.MustCompile(`^sacrifice an? creature$`)
)

// printedWardCost returns the cost of the ward keyword printed on perm's
// card, when it is one of the shapes the ward payments model.
func printedWardCost(perm *Permanent) (WardCost, bool) {
	if perm == nil || perm.Card == nil || perm.Card.AST == nil {
		return WardCost{}, false
	}
	for _, ab := range perm.Card.AST.Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if !ok || !strings.EqualFold(kw.Name, "ward") || len(kw.Args) == 0 {
			continue
		}
		arg, _ := kw.Args[0].(string)
		if c, ok := parseWardCostText(arg); ok {
			return c, true
		}
	}
	return WardCost{}, false
}

// parseWardCostText reads a ward keyword's cost text.
func parseWardCostText(text string) (WardCost, bool) {
	t := strings.ToLower(strings.TrimSpace(text))
	if m := reWardMana.FindStringSubmatch(t); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
			return WardCost{Type: WardCostMana, Amount: n}, true
		}
	}
	if m := reWardLife.FindStringSubmatch(t); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
			return WardCost{Type: WardCostLife, Amount: n}, true
		}
	}
	if reWardDiscard.MatchString(t) {
		return WardCost{Type: WardCostDiscard, Amount: 1, Filter: wardFilterAnyCard}, true
	}
	if reWardSacrifice.MatchString(t) {
		return WardCost{Type: WardCostSacrifice, Amount: 1, Filter: "creature"}, true
	}
	return WardCost{}, false
}

// wardFilterAnyCard is the discard filter for "discard a card".
const wardFilterAnyCard = "any card"
