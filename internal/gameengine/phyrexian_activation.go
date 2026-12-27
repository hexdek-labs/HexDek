package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// phyrexian_activation.go — Phyrexian mana in an activation cost.
//
// A Phyrexian symbol ({R/P}) is paid with one mana of its colour or with
// 2 life (CR 107.4f). The activation payer counted it as a "soft" pip that
// any mana could pay: Solphim, Mayhem Dominus's {1}{R/P}{R/P} was paid with
// red, blue and green mana and no life, five times in one game (tape r20
// g1903 #223-#237). planPhyrexianPips decides each pip before anything is
// paid: mana of its colour when the floating pool can spare it after the
// cost's ordinary coloured pips, otherwise 2 life, and the activation is
// refused when neither is possible (a payer never pays itself to 0 life).

func manaCostHasPhyrexian(m *gameast.ManaCost) bool {
	if m == nil {
		return false
	}
	for _, s := range m.Symbols {
		if s.IsPhyrexian {
			return true
		}
	}
	return false
}

// planPhyrexianPips returns the cost string the mana payer should charge
// (Phyrexian pips paid with mana written as their plain colour, the ones
// paid with life left out), how many pips are paid with life, and whether
// the cost can be paid at all.
func planPhyrexianPips(seat *Seat, m *gameast.ManaCost) (payStr string, lifePips int, ok bool) {
	if seat == nil || m == nil {
		return "", 0, false
	}
	p := EnsureTypedPool(seat)
	avail := map[string]int{"W": p.W, "U": p.U, "B": p.B, "R": p.R, "G": p.G, "C": p.C}
	anyLeft := p.Any
	take := func(c string) bool {
		if avail[c] > 0 {
			avail[c]--
			return true
		}
		if anyLeft > 0 {
			anyLeft--
			return true
		}
		return false
	}
	// Ordinary single-colour pips claim their mana first.
	for _, s := range m.Symbols {
		if s.IsPhyrexian || s.IsX || len(s.Color) != 1 {
			continue
		}
		take(strings.ToUpper(s.Color[0]))
	}
	var b strings.Builder
	for _, s := range m.Symbols {
		if !s.IsPhyrexian {
			b.WriteString(s.Raw)
			continue
		}
		paid := false
		for _, c := range s.Color {
			if take(strings.ToUpper(c)) {
				b.WriteString("{" + strings.ToLower(c) + "}")
				paid = true
				break
			}
		}
		if !paid {
			lifePips++
		}
	}
	if lifePips > 0 && seat.Life <= 2*lifePips {
		return "", 0, false
	}
	return b.String(), lifePips, true
}

// manaCostFromString parses a printed mana cost ("{1}{B/P}{B/P}") into
// symbols for planPhyrexianPips: a Phyrexian symbol carries its colours,
// a single-colour symbol its colour, every other symbol only its text.
func manaCostFromString(cost string) *gameast.ManaCost {
	mc := &gameast.ManaCost{}
	for {
		start := strings.IndexByte(cost, '{')
		if start < 0 {
			break
		}
		end := strings.IndexByte(cost[start:], '}')
		if end < 0 {
			break
		}
		raw := cost[start : start+end+1]
		cost = cost[start+end+1:]
		sym := gameast.ManaSymbol{Raw: raw}
		inner := strings.ToUpper(raw[1 : len(raw)-1])
		parts := strings.Split(inner, "/")
		if len(parts) > 1 && parts[len(parts)-1] == "P" {
			sym.IsPhyrexian = true
			for _, part := range parts[:len(parts)-1] {
				if len(part) == 1 && strings.Contains("WUBRGC", part) {
					sym.Color = append(sym.Color, strings.ToLower(part))
				}
			}
		} else if len(inner) == 1 && strings.Contains("WUBRG", inner) {
			sym.Color = []string{strings.ToLower(inner)}
		}
		mc.Symbols = append(mc.Symbols, sym)
	}
	return mc
}
