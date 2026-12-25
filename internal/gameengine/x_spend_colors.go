package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// x_spend_colors.go — #1291: "Spend only black mana on X."
//
// Drain Life, Consume Spirit and Soul Burn (spells) and Crypt Rats,
// Crimson Hellkite and Atalya (abilities) restrict the mana that may pay
// for X. Nothing read the restriction, so X was paid with any mana. X is
// now capped by, and paid from, mana of the allowed colours.

var reXSpendOnly = regexp.MustCompile(`spend only ([a-z/ ]+?) mana on x`)

var xSpendColorWords = map[string]string{
	"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G",
}

// xSpendColors returns the colours that may pay for X on card, or nil
// when X is unrestricted.
func xSpendColors(card *Card) []string {
	if card == nil || card.AST == nil {
		return nil
	}
	for _, ab := range card.AST.Abilities {
		raw := ""
		switch a := ab.(type) {
		case *gameast.Static:
			raw = a.Raw
		case *gameast.Activated:
			raw = a.Raw
		}
		m := reXSpendOnly.FindStringSubmatch(strings.ToLower(raw))
		if m == nil {
			continue
		}
		if strings.TrimSpace(m[1]) == "colored" {
			return []string{"W", "U", "B", "R", "G"}
		}
		var out []string
		for _, w := range strings.FieldsFunc(m[1], func(r rune) bool { return r == ' ' || r == '/' }) {
			if c, ok := xSpendColorWords[w]; ok {
				out = append(out, c)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return nil
}

// payXFromColors debits x pips of the allowed colours from p.
func payXFromColors(p *ColoredManaPool, colors []string, x int, spendType string) bool {
	for i := 0; i < x; i++ {
		paid := false
		for _, c := range colors {
			if PayColoredPip(p, c, spendType) != "" {
				paid = true
				break
			}
		}
		if !paid {
			return false
		}
	}
	return true
}

// payPrintedSpellManaRestrictedX pays a spell's printed cost plus x, with
// x paid only from the allowed colours. It tries the chosen x first and
// lower values after, returning the x actually paid, or ok=false when not
// even x = 0 is payable.
func payPrintedSpellManaRestrictedX(seat *Seat, card *Card, baseCost, x int, colors []string) (int, bool) {
	spellType := "noncreature"
	if cardHasType(card, "creature") {
		spellType = "creature"
	}
	pool := EnsureTypedPool(seat)
	for ; x >= 0; x-- {
		p := *pool
		p.Restricted = append([]RestrictedMana(nil), pool.Restricted...)
		if !payXFromColors(&p, colors, x, spellType) {
			continue
		}
		paid, ok := printedManaPayment(p, card.ManaCostString, baseCost, spellType)
		if !ok {
			continue
		}
		*pool = paid
		seat.ManaPool = pool.Total()
		return x, true
	}
	return 0, false
}

// restrictedXCap is how many pips of the allowed colours the pool holds —
// the most X can be for an ability whose X is colour-restricted.
func restrictedXCap(seat *Seat, colors []string) int {
	p := *EnsureTypedPool(seat)
	n := 0
	for payXFromColors(&p, colors, 1, "activation") {
		n++
	}
	return n
}
