package astload

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"regexp"
	"strconv"
	"strings"
)

// Recover the exact opponent-draw intervening-if / optional damage shape.
// A condition embedded in the resolution body cannot satisfy CR 603.4:
// the ability must not trigger at all when the condition is false.
var drawColorDamageRE = regexp.MustCompile(`^whenever an opponent draws a card, if you control a (white|blue|black|red|green) permanent, you may have (?:this creature|~) deal ([0-9]+) damage to that player\.?$`)

func postProcessDrawColorDamage(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		tr, ok := ab.(*gameast.Triggered)
		if !ok {
			continue
		}
		raw := strings.ToLower(strings.TrimSpace(tr.Raw))
		m := drawColorDamageRE.FindStringSubmatch(raw)
		if m == nil {
			continue
		}
		// Do not replace an already structured implementation.
		mod, ok := tr.Effect.(*gameast.ModificationEffect)
		if !ok || mod.ModKind != "conditional_effect" {
			continue
		}
		n, err := strconv.Atoi(m[2])
		if err != nil || n <= 0 {
			continue
		}
		tr.InterveningIf = &gameast.Condition{Kind: "you_control", Args: []interface{}{m[1] + " permanent"}}
		tr.Effect = &gameast.Optional_{Body: &gameast.Damage{Amount: *gameast.NumInt(n), Target: gameast.Filter{Base: "that_player", Quantifier: "one"}}}
	}
	for _, face := range card.Faces {
		postProcessDrawColorDamage(face)
	}
}
