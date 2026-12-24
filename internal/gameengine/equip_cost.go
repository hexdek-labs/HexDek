package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/mana"
)

// EquipCostParts is the payable shape of an Equipment's plain (unrestricted)
// equip ability: generic-counted mana plus any life payment.
type EquipCostParts struct {
	Mana int
	Life int
}

// equipLeadingManaRE grabs the leading run of mana symbols in a cost string
// ("{3} or discard a card" → "{3}").
var equipLeadingManaRE = regexp.MustCompile(`^((?:\{[^}]+\})+)`)

// equipLifeRE matches a "pay N life" / "N life" cost fragment.
var equipLifeRE = regexp.MustCompile(`^(?:pay\s+)?(\d+)\s+life\.?$`)

// equipTextRE matches an equip ability kept as text ("equip {3}",
// "equip-{2}, pay 2 life", "equip—pay 3 life"). It only accepts the
// unrestricted form; "equip legendary creature {2}" / "equip commander {2}"
// restrict the target and are not parsed here.
var equipTextRE = regexp.MustCompile(`^equip\s*(?:[-—–:]\s*)?(.*)$`)

// ParseEquipCost reports the cost of card's plain equip ability. ok is
// false when the card has an equip ability whose cost could not be read
// (#1322: a per-card placeholder AST, or an unparsed "Equip—{2}, Pay 2
// life." line), and the activation must then be refused rather than made
// free. A card with no AST at all (test fixtures) keeps the legacy cost.
func ParseEquipCost(card *Card) (EquipCostParts, bool) {
	if card == nil {
		return EquipCostParts{}, false
	}
	if card.AST == nil {
		return EquipCostParts{Mana: keywordArgCost(card, "equip")}, true
	}
	for _, ab := range card.AST.Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if !ok || strings.ToLower(strings.TrimSpace(kw.Name)) != "equip" {
			continue
		}
		for _, arg := range kw.Args {
			if p, ok := equipCostFromArg(arg); ok {
				return p, true
			}
		}
	}
	// Equip abilities the parser kept as text: ability raws first, then
	// the lines it could not parse at all.
	var texts []string
	for _, ab := range card.AST.Abilities {
		switch a := ab.(type) {
		case *gameast.Static:
			texts = append(texts, a.Raw)
		case *gameast.Activated:
			texts = append(texts, a.Raw)
		case *gameast.Keyword:
			texts = append(texts, a.Raw)
		}
	}
	texts = append(texts, card.AST.ParseErrors...)
	for _, raw := range texts {
		if p, ok := equipCostFromText(raw); ok {
			return p, true
		}
	}
	return EquipCostParts{}, false
}

func equipCostFromArg(v interface{}) (EquipCostParts, bool) {
	switch a := v.(type) {
	case float64, int:
		n, _ := keywordCostFromArg(a)
		return EquipCostParts{Mana: n}, true
	case string:
		return equipCostFromCostString(a)
	}
	return EquipCostParts{}, false
}

// equipCostFromCostString parses "{2}", "{3} or discard a card" (the mana
// option), "3 life", "{2}, pay 2 life".
func equipCostFromCostString(s string) (EquipCostParts, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimSuffix(s, ".")
	if s == "" {
		return EquipCostParts{}, false
	}
	if n, err := strconv.Atoi(s); err == nil {
		return EquipCostParts{Mana: n}, true
	}
	var p EquipCostParts
	rest := s
	if strings.HasPrefix(rest, "pay {") {
		rest = strings.TrimPrefix(rest, "pay ")
	}
	if m := equipLeadingManaRE.FindString(rest); m != "" {
		cost, err := mana.Parse(m)
		if err != nil {
			return EquipCostParts{}, false
		}
		p.Mana = cost.CMC()
		rest = strings.TrimSpace(rest[len(m):])
		if rest == "" || strings.HasPrefix(rest, "or ") {
			return p, true
		}
		if !strings.HasPrefix(rest, ",") {
			return EquipCostParts{}, false
		}
		rest = strings.TrimSpace(strings.TrimPrefix(rest, ","))
	}
	if m := equipLifeRE.FindStringSubmatch(rest); m != nil {
		n, _ := strconv.Atoi(m[1])
		p.Life = n
		return p, true
	}
	return EquipCostParts{}, false
}

func equipCostFromText(raw string) (EquipCostParts, bool) {
	t := strings.ToLower(strings.TrimSpace(raw))
	if i := strings.Index(t, "("); i >= 0 { // reminder text
		t = strings.TrimSpace(t[:i])
	}
	if !strings.HasPrefix(t, "equip") || strings.HasPrefix(t, "equipped") {
		return EquipCostParts{}, false
	}
	m := equipTextRE.FindStringSubmatch(t)
	if m == nil {
		return EquipCostParts{}, false
	}
	return equipCostFromCostString(m[1])
}
