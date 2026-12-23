package gameengine

import (
	"regexp"
	"strings"
)

// chosen_color.go — "As this enters, choose a color [other than X]" (the
// Baldur's Gate cycle: Manor Gate, Black Dragon Gate, Sea Gate, Citadel
// Gate, Cliffgate — 77,624 live gap observations).
//
// The parser emits Modification{kind:"choose", args:["color"]} on an
// etb_as trigger. It had no resolve case, so every Gate flagged a
// parser_gap on entry and the choice was never recorded. The Gates' own
// mana ability ("{T}: Add {G} or one mana of the chosen color") parses to
// a Choice whose second option is an any-color AddMana; resolution credits
// all AST mana to the wildcard bucket, so the colour is not consumed at
// spend time — recording the choice is the whole missing piece. It is
// stored on Permanent.ChosenColor for any reader that wants it.
//
// Only the "color" form of `choose` is handled here: the faction (Sieges),
// card-type (Serra's Emissary), number and direction forms need readers
// that do not exist yet and keep reporting the gap.

var reChooseColorOtherThan = regexp.MustCompile(`choose a colou?r other than (white|blue|black|red|green)`)

var colorLetter = map[string]string{"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G"}

// ChooseColorForSeat picks the colour the seat's cards demand most
// (coloured pips across battlefield, command zone, hand, library), never
// `exclude` (a WUBRG letter or ""). Ties break in WUBRG order; a seat with
// no coloured demand gets the first non-excluded colour.
func ChooseColorForSeat(gs *GameState, seatIdx int, exclude string) string {
	order := []string{"W", "U", "B", "R", "G"}
	counts := map[string]int{}
	if gs != nil && seatIdx >= 0 && seatIdx < len(gs.Seats) && gs.Seats[seatIdx] != nil {
		seat := gs.Seats[seatIdx]
		bump := func(c *Card) {
			if c == nil {
				return
			}
			cost := strings.ToUpper(c.ManaCostString)
			for _, l := range order {
				counts[l] += strings.Count(cost, l)
			}
		}
		for _, p := range seat.Battlefield {
			if p != nil {
				bump(p.Card)
			}
		}
		for _, c := range seat.CommandZone {
			bump(c)
		}
		for _, c := range seat.Hand {
			bump(c)
		}
		for _, c := range seat.Library {
			bump(c)
		}
	}
	best, bestN := "", -1
	for _, l := range order {
		if l == exclude {
			continue
		}
		if counts[l] > bestN {
			best, bestN = l, counts[l]
		}
	}
	return best
}

// resolveChooseColor records the colour choice on src. The excluded colour
// comes from the card's oracle text ("choose a color other than green").
func resolveChooseColor(gs *GameState, src *Permanent) {
	if src == nil || src.Card == nil {
		return
	}
	if src.ChosenColor != "" {
		return
	}
	exclude := ""
	if m := reChooseColorOtherThan.FindStringSubmatch(OracleTextLower(src.Card)); m != nil {
		exclude = colorLetter[m[1]]
	}
	src.ChosenColor = ChooseColorForSeat(gs, controllerSeat(src), exclude)
	gs.LogEvent(Event{
		Kind:   "choose_color",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Details: map[string]interface{}{
			"color":   src.ChosenColor,
			"exclude": exclude,
		},
	})
}
