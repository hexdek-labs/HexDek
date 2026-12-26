package gameengine

import (
	"regexp"
	"strings"
)

// reveal_pick_to_hand.go — "Reveal the top five cards of your library. You
// may put a creature or land card from among them into your hand. Put the
// rest into your graveyard." (Grisly Salvage, Vessel of Nascency, Gather
// the Pack, Commune with the Gods, Scout the Borders, Malevolent Rumble).
//
// The export splits it into a Reveal (which only records how many cards it
// revealed), a parsed_effect_residual for the pick, and Mill{count:
// "rest"}. The pick matched nothing and "rest" evaluated as unreadable, so
// the spell milled ONE card and gave nothing (tape r11 g1004 #646 / g1006
// #1614: one card to the graveyard instead of four or five, no pick).
//
// The pick now takes a matching card from the revealed cards (a nonland
// one first) into its controller's hand, and leaves the number still
// revealed for the "rest" amount that follows.

var reRevealPickToHand = regexp.MustCompile(`^you may put (?:a|an) ([a-z, ]+?) card from among them into your hand\.?$`)

var revealPickTypes = map[string]bool{
	"artifact": true, "creature": true, "enchantment": true, "land": true,
	"planeswalker": true, "instant": true, "sorcery": true, "battle": true,
}

// revealPickTypeList parses "creature or land" / "artifact, creature,
// enchantment, land, or planeswalker" / "permanent" into card types.
func revealPickTypeList(phrase string) ([]string, bool) {
	p := strings.ReplaceAll(phrase, ", or ", ", ")
	p = strings.ReplaceAll(p, " or ", ", ")
	var out []string
	for _, t := range strings.Split(p, ",") {
		t = strings.TrimSpace(t)
		if t == "permanent" {
			out = append(out, "artifact", "creature", "enchantment", "land", "planeswalker", "battle")
			continue
		}
		if !revealPickTypes[t] {
			return nil, false
		}
		out = append(out, t)
	}
	return out, len(out) > 0
}

func resolveRevealPickToHand(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || gs.lastRevealTop <= 0 {
		return false
	}
	m := reRevealPickToHand.FindStringSubmatch(strings.ToLower(strings.TrimSpace(raw)))
	if m == nil {
		return false
	}
	types, ok := revealPickTypeList(m[1])
	if !ok {
		return false
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	n := gs.lastRevealTop
	gs.lastRevealTop = 0
	lib := gs.Seats[seat].Library
	if n > len(lib) {
		n = len(lib)
	}
	matches := func(c *Card) bool {
		for _, t := range types {
			if cardHasType(c, t) {
				return true
			}
		}
		return false
	}
	var pick *Card
	for _, c := range lib[:n] {
		if c != nil && matches(c) && !cardHasType(c, "land") {
			pick = c
			break
		}
	}
	if pick == nil {
		for _, c := range lib[:n] {
			if c != nil && matches(c) {
				pick = c
				break
			}
		}
	}
	rest := n
	if pick != nil {
		MoveCard(gs, pick, seat, "library", "hand", "reveal_pick")
		rest--
	}
	gs.revealRest = rest
	gs.LogEvent(Event{
		Kind:   "reveal_pick",
		Seat:   seat,
		Source: sourceName(src),
		Details: map[string]interface{}{
			"revealed": n,
			"picked":   pick != nil,
		},
	})
	return true
}
