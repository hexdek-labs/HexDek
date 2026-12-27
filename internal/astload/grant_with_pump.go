package astload

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// grant_with_pump.go — "target creature gets +X/+0 and gains trample until
// end of turn" exported as a lone GrantAbility: the P/T half was dropped.
// Tape r15 g1403 #1804, #2080: Tovolar, the Midnight Scourge's {X}{R}{G}
// gave trample and no +X/+0 (Wolfir Silverheart dealt 8 instead of 12 and
// 13). Same shape on Kessig Wolf Run, Garruk Unleashed's +1, Rowan,
// Fearless Sparkmage's +1, Scrappy Bruiser and Glade of the Pump Spells.
//
// The effect becomes Sequence{Buff, GrantAbility} on the same target
// filter and duration. The Buff's X term ("+X/+0") is bound afterwards by
// postProcessBuffX. Both halves name the same "target creature", so they
// resolve against the one announced target.

var grantWithPumpRE = regexp.MustCompile(`\bgets ([+-])(\d+|x)/([+-])(\d+|x) and gains `)

func postProcessGrantWithPump(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			a.Effect = grantWithPump(a.Effect, a.Raw)
		case *gameast.Activated:
			a.Effect = grantWithPump(a.Effect, a.Raw)
		}
	}
	for _, f := range card.Faces {
		postProcessGrantWithPump(f)
	}
}

func grantWithPump(eff gameast.Effect, raw string) gameast.Effect {
	g, ok := eff.(*gameast.GrantAbility)
	if !ok {
		return eff
	}
	low := strings.ToLower(raw)
	// A quoted granted ability ("has \"[+1]: ...\"") belongs to another
	// object.
	if strings.Contains(low, "\"") {
		return eff
	}
	m := grantWithPumpRE.FindStringSubmatch(low)
	if m == nil {
		return eff
	}
	num := func(sign, v string) int {
		if v == "x" {
			return 0
		}
		n, _ := strconv.Atoi(v)
		if sign == "-" {
			return -n
		}
		return n
	}
	buff := &gameast.Buff{
		Power:     num(m[1], m[2]),
		Toughness: num(m[3], m[4]),
		Target:    g.Target,
		Duration:  g.Duration,
	}
	return &gameast.Sequence{Items: []gameast.Effect{buff, g}}
}
