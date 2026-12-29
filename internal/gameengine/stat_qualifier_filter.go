package gameengine

import (
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// stat_qualifier_filter.go — "creature with power 4 or greater",
// "creature with toughness 2 or less".
//
// astload (stat_qualifiers.go, temp_control_target.go) writes the printed
// rider the exporter dropped as a filter Extra: "power>=4", "power<=4",
// "toughness>=N", "toughness<=N". The comparison reads the permanent's
// current, layer-effective power or toughness (an anthem that makes a 3/3
// a 4/4 puts it under Retribution of the Meek).

// matchesPermanent is the state-free form, kept for callers and tests
// without a GameState in scope: stat riders then read Permanent.Power().
func matchesPermanent(f gameast.Filter, p *Permanent) bool {
	return matchesPermanentIn(nil, f, p)
}

// matchesPermanentIn is the universal permanent-side filter matcher with
// the game in scope, so power/toughness riders are layer-correct.
func matchesPermanentIn(gs *GameState, f gameast.Filter, p *Permanent) bool {
	return matchesPermanentBase(f, layerTypedPermanent(gs, p)) && statQualifiersAllowed(gs, f, p)
}

// parseStatExtra splits "power>=4" into ("power", ">=", 4).
func parseStatExtra(e string) (stat, op string, n int, ok bool) {
	for _, s := range [...]string{"power", "toughness"} {
		rest, found := strings.CutPrefix(e, s)
		if !found {
			continue
		}
		for _, o := range [...]string{">=", "<="} {
			num, found := strings.CutPrefix(rest, o)
			if !found {
				continue
			}
			v, err := strconv.Atoi(num)
			if err != nil {
				return "", "", 0, false
			}
			return s, o, v, true
		}
	}
	return "", "", 0, false
}

func statQualifiersAllowed(gs *GameState, f gameast.Filter, p *Permanent) bool {
	for _, e := range f.Extra {
		stat, op, n, ok := parseStatExtra(e)
		if !ok {
			continue
		}
		if p == nil {
			return false
		}
		v := 0
		if stat == "power" {
			v = gs.PowerOf(p)
		} else {
			v = gs.ToughnessOf(p)
		}
		if !compareIntTarget(v, op, n) {
			return false
		}
	}
	return true
}
