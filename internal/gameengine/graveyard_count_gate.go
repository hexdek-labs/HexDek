package gameengine

import (
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// graveyard_count_gate.go — "if / as long as there are N or more
// [<type>] cards in your graveyard" and "N or more mana values among cards
// in your graveyard".
//
//	Locked in the Cemetery  "if there are five or more cards in your graveyard"
//	Crypt Feaster           "… seven or more cards in your graveyard" (threshold)
//	Gixian Skullflayer      "… three or more creature cards in your graveyard"
//	Sanguine Spy            "… five or more mana values among cards in your graveyard"
//	Magmatic Channeler      "… four or more instant and/or sorcery cards …"
//
// The parser regexes matched the number words ("five", "seven") without
// capturing them, so the threshold read as 0 and every one of these gates
// held with an empty graveyard; the card-type and "mana values among"
// qualifiers were dropped, so "three or more creature cards" counted any
// card. The count and qualifier now travel on the card_count_zone
// condition and are evaluated here.

// graveyardCountCondition parses the gate, or returns nil when cond is not
// one (or its count is not a number).
func graveyardCountCondition(cond string) *gameast.Condition {
	m := reGraveyardGE.FindStringSubmatch(cond)
	if m == nil {
		return nil
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		var ok bool
		if n, ok = wordToInt(m[1]); !ok {
			return nil
		}
	}
	args := []interface{}{"graveyard", ">=", n}
	switch {
	case m[3] != "":
		args = append(args, m[3])
	case strings.HasPrefix(m[2], "mana value"):
		args = append(args, "distinct_mana_values")
	}
	return &gameast.Condition{Kind: "card_count_zone", Args: args}
}

// countQualifiedGraveyard counts the controller's graveyard by qualifier: a
// card type ("creature", "instant and/or sorcery", "permanent") or
// "distinct_mana_values". An unknown qualifier counts nothing.
func countQualifiedGraveyard(gs *GameState, src *Permanent, qualifier string) int {
	if gs == nil || src == nil || src.Controller < 0 || src.Controller >= len(gs.Seats) || gs.Seats[src.Controller] == nil {
		return 0
	}
	gy := gs.Seats[src.Controller].Graveyard
	if qualifier == "distinct_mana_values" {
		seen := map[int]bool{}
		for _, c := range gy {
			if c != nil {
				seen[c.EffectiveCMC()] = true
			}
		}
		return len(seen)
	}
	var types []string
	switch qualifier {
	case "instant and/or sorcery":
		types = []string{"instant", "sorcery"}
	case "permanent":
		types = []string{"artifact", "battle", "creature", "enchantment", "land", "planeswalker"}
	case "creature", "instant", "sorcery", "land", "artifact", "enchantment":
		types = []string{qualifier}
	default:
		return 0
	}
	n := 0
	for _, c := range gy {
		for _, t := range types {
			if CardHasTypeInZone(c, "graveyard", t) {
				n++
				break
			}
		}
	}
	return n
}
