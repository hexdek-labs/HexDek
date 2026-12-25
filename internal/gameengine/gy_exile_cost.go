package gameengine

import (
	"regexp"
	"sort"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// gy_exile_cost.go — #1291: "Exile N cards from your graveyard" as an
// activation cost.
//
// The parser leaves these in Cost.Extra ("exile two cards from your
// graveyard", "exile a creature card from your graveyard") and
// ActivateAbility only knew "discard your hand" there, so every such cost
// was free: Varina, Lich Queen made a Zombie for {2} alone, Grim
// Lavamancer shot for {R} with an empty graveyard. CR 602.2b / 601.2h: a
// cost has to be paid in full, and an activation whose cost can't be paid
// can't be activated.
//
// The recognised shapes: "exile N [another] [<type> [or <type>]] card(s)
// from your graveyard" and "exile the top [<type>] card of your
// graveyard". Any other Extra text is left as it was.

var (
	gyExileCostRE = regexp.MustCompile(`^exile (a|an|one|two|three|four|five|six|seven|eight|nine|ten|\d+) (?:(another|other) )?((?:[a-z]+)(?: or [a-z]+)? )?cards? from your graveyard$`)
	gyExileTopRE  = regexp.MustCompile(`^exile the top ((?:[a-z]+ )?)card of your graveyard$`)
	gyCountWords  = map[string]int{"a": 1, "an": 1, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
		"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10}
)

type gyExileCost struct {
	n     int
	types []string // card must have one of these types (empty: any card)
	top   bool     // "the top card": the most recently put one
}

// parseGraveyardExileCost recognises one Cost.Extra entry.
func parseGraveyardExileCost(extra string) (gyExileCost, bool) {
	s := strings.ToLower(strings.TrimSpace(extra))
	if m := gyExileTopRE.FindStringSubmatch(s); m != nil {
		return gyExileCost{n: 1, types: typeWords(m[1]), top: true}, true
	}
	m := gyExileCostRE.FindStringSubmatch(s)
	if m == nil {
		return gyExileCost{}, false
	}
	n, ok := gyCountWords[m[1]]
	if !ok {
		n, ok = atoiSafe(m[1])
		if !ok || n <= 0 {
			return gyExileCost{}, false
		}
	}
	return gyExileCost{n: n, types: typeWords(m[3])}, true
}

func typeWords(s string) []string {
	var out []string
	for _, w := range strings.Fields(s) {
		if w != "or" {
			out = append(out, w)
		}
	}
	return out
}

func (c gyExileCost) matches(card *Card) bool {
	if card == nil {
		return false
	}
	if len(c.types) == 0 {
		return true
	}
	for _, t := range c.types {
		if cardHasType(card, t) || strings.Contains(strings.ToLower(card.TypeLine), t) {
			return true
		}
	}
	return false
}

// candidates are the graveyard cards that can pay the cost, cheapest to
// lose first (lands, then lowest mana value), or the top one for "the top
// card".
func (c gyExileCost) candidates(seat *Seat) []*Card {
	if seat == nil {
		return nil
	}
	if c.top {
		for i := len(seat.Graveyard) - 1; i >= 0; i-- {
			if seat.Graveyard[i] != nil {
				if c.matches(seat.Graveyard[i]) {
					return []*Card{seat.Graveyard[i]}
				}
				return nil
			}
		}
		return nil
	}
	var out []*Card
	for _, card := range seat.Graveyard {
		if c.matches(card) {
			out = append(out, card)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		li, lj := cardHasType(out[i], "land"), cardHasType(out[j], "land")
		if li != lj {
			return li
		}
		return out[i].CMC < out[j].CMC
	})
	return out
}

// graveyardExileCosts collects the recognised graveyard-exile costs of an
// activated ability.
func graveyardExileCosts(act *gameast.Activated) []gyExileCost {
	if act == nil {
		return nil
	}
	var out []gyExileCost
	for _, ex := range act.Cost.Extra {
		if c, ok := parseGraveyardExileCost(ex); ok {
			out = append(out, c)
		}
	}
	return out
}

// GraveyardExileCostsPayable: every recognised "exile N … from your
// graveyard" cost of act can be paid from seat's graveyard (distinct
// cards across costs).
func GraveyardExileCostsPayable(gs *GameState, seatIdx int, act *gameast.Activated) bool {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return true
	}
	picks, ok := pickGraveyardExileCost(gs.Seats[seatIdx], graveyardExileCosts(act))
	if !ok {
		return false
	}
	// "Exile X cards from your graveyard": X >= 1 needs at least one card.
	if gx, isX := graveyardExileXCost(act); isX && graveyardExileXCap(gs.Seats[seatIdx], gx, picks) == 0 {
		return false
	}
	return true
}

func pickGraveyardExileCost(seat *Seat, costs []gyExileCost) ([]*Card, bool) {
	used := map[*Card]bool{}
	var picks []*Card
	for _, c := range costs {
		got := 0
		for _, card := range c.candidates(seat) {
			if got == c.n {
				break
			}
			if used[card] {
				continue
			}
			used[card] = true
			picks = append(picks, card)
			got++
		}
		if got < c.n {
			return nil, false
		}
	}
	return picks, true
}

// payGraveyardExileCost exiles the chosen cards and returns them.
func payGraveyardExileCost(gs *GameState, seatIdx int, perm *Permanent, picks []*Card) {
	for _, card := range picks {
		MoveCard(gs, card, seatIdx, "graveyard", "exile", "activation_cost")
		gs.LogEvent(Event{
			Kind:   "exile",
			Seat:   seatIdx,
			Source: sourceName(perm),
			Details: map[string]interface{}{
				"card":   card.DisplayName(),
				"zone":   "graveyard",
				"reason": "activation_cost",
				"rule":   "602.2b",
			},
		})
	}
}
