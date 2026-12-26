package judge

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"strings"
)

// LegendaryCreatureOutsideBattlefield handles legendary cards whose own
// additive type ability makes them creatures in the command zone (903.3).
// It is shared with the Oracle-only CLI; neither check mutates printed types.
func LegendaryCreatureOutsideBattlefield(name, typeLine, oracle string) bool {
	head, _, _ := strings.Cut(strings.ToLower(typeLine), "\u2014")
	legendary := false
	for _, word := range strings.Fields(head) {
		if word == "legendary" {
			legendary = true
			break
		}
	}
	if !legendary {
		return false
	}
	_, ok := gameast.OutsideBattlefieldCreatureFromOracle(name, oracle)
	return ok
}
