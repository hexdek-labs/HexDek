package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

var cyclingPrintedPips = regexp.MustCompile("^(\\{[^{}]+\\}\\s*)+")
var cyclingManaOnly = regexp.MustCompile("(?i)^(\\{([0-9]+|[WUBRGCX]|[WUBRG]/[WUBRG])\\})+$")

// cyclingKeyword identifies both ordinary cycling and typecycling even
// when a card's cost is absent or uses a different payment mechanism.
func cyclingKeyword(card *Card) *gameast.Keyword {
	if card == nil || card.AST == nil {
		return nil
	}
	for _, ab := range card.AST.Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if ok && kw != nil && strings.HasSuffix(strings.ToLower(strings.TrimSpace(kw.Name)), "cycling") {
			return kw
		}
	}
	return nil
}

func cyclingSubtype(kw *gameast.Keyword) string {
	return strings.TrimSpace(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(kw.Name)), "cycling"))
}

// cyclingPayment reads the cost from the keyword. Its raw text preserves
// colored pips even when an older corpus serialized only a numeric argument.
func cyclingPayment(card *Card) (string, int, string, bool) {
	kw := cyclingKeyword(card)
	if kw == nil {
		return "", 0, "", false
	}
	name := strings.ToLower(strings.TrimSpace(kw.Name))
	tail := strings.TrimSpace(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(kw.Raw)), name))
	mana := strings.Join(strings.Fields(cyclingPrintedPips.FindString(tail)), "")
	if mana == "" && tail != "" {
		return "", 0, "", false
	}
	if mana == "" && len(kw.Args) != 0 {
		switch value := kw.Args[0].(type) {
		case string:
			mana = strings.Join(strings.Fields(value), "")
		case int:
			mana = "{" + strconv.Itoa(value) + "}"
		case float64:
			if value >= 0 && float64(int(value)) == value {
				mana = "{" + strconv.Itoa(int(value)) + "}"
			}
		}
	}
	if !cyclingManaOnly.MatchString(mana) {
		return "", 0, "", false
	}
	// {X} is 0 here; the activator adds the chosen X (ActivateCyclingX).
	req := ParseCostRequirements(strings.NewReplacer("{x}", "", "{X}", "").Replace(mana))
	total := req.Generic + len(req.Hybrid)
	for _, count := range req.Pure {
		total += count
	}
	return mana, total, cyclingSubtype(kw), true
}

// PlanCyclingPayment offers the chosen card's mana cost to the land planner.
// Reservation considers the untapped lands alone, since the current pool
// will normally empty before the next end step.
func PlanCyclingPayment(seat *Seat, card *Card, reserveForLater bool) ([]SpellLandTap, bool) {
	mana, cost, _, ok := cyclingPayment(card)
	if seat == nil || !ok {
		return nil, false
	}
	payer := seat
	if reserveForLater {
		payer = &Seat{Idx: seat.Idx}
	} else if _, ok := printedManaPayment(*EnsureTypedPool(seat), mana, cost, "cycling"); ok {
		return nil, true
	}
	mana = strings.NewReplacer("{x}", "", "{X}", "").Replace(mana) // plan the X=0 part
	req := ParseCostRequirements(mana)
	if len(req.Hybrid) != 0 {
		return nil, false
	}
	return planFixedLandMana(nil, payer, mana, cost, "cycling", seat.Battlefield, nil)
}
