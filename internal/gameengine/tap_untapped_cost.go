package gameengine

import (
	"regexp"
	"sort"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// tap_untapped_cost.go — "Tap N untapped <permanents> you control" and
// "Exile X cards from your graveyard" as activation costs.
//
// The parser leaves both in Cost.Extra and ActivateAbility never paid
// them, so the abilities were free. Tape r4: Cryptbreaker's "Tap three
// untapped Zombies you control: You draw a card and you lose 1 life" ran
// 39 times in one game with one or two Zombies and nothing tapped, and
// its controller drew and drained itself out of the game; Clock of Omens
// ("Tap two untapped artifacts you control: Untap target artifact") ran
// 78 times with nothing tapped; Necropolis Fiend paid X=9 from an empty
// graveyard. A cost has to be paid in full, and an ability whose cost
// can't be paid can't be activated.
//
// Recognised: "tap N [other] untapped <noun phrase> you control" and
// "tap another untapped <noun phrase> you control", where the noun phrase
// is one count_phrase.go understands, optionally "X or Y" / "X and/or Y".
// Any other Extra text is left as it was. Tapping an untapped permanent
// for such a cost is not the {T} symbol, so a summoning-sick creature
// (the source included) can pay it.

var tapUntappedCostRE = regexp.MustCompile(`^tap (a|an|one|two|three|four|five|six|seven|eight|nine|ten|\d+|another) (?:(other|another) )?untapped (.+?) you control$`)

type tapUntappedCost struct {
	n      int
	other  bool
	phrase string
}

func parseTapUntappedCost(extra string) (tapUntappedCost, bool) {
	m := tapUntappedCostRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(extra)))
	if m == nil {
		return tapUntappedCost{}, false
	}
	c := tapUntappedCost{other: m[2] != "", phrase: m[3]}
	if m[1] == "another" {
		c.n, c.other = 1, true
	} else if n, ok := gyCountWords[m[1]]; ok {
		c.n = n
	} else if n, ok := atoiSafe(m[1]); ok && n > 0 {
		c.n = n
	} else {
		return tapUntappedCost{}, false
	}
	return c, true
}

// predicate builds the matcher for the cost's noun phrase, or ok=false
// when any alternative is not understood.
func (c tapUntappedCost) predicate(gs *GameState, src *Permanent) (func(*Permanent) bool, bool) {
	alts := strings.Split(strings.ReplaceAll(c.phrase, " and/or ", " or "), " or ")
	var preds []func(*Permanent) bool
	for _, alt := range alts {
		p, ok := cpPermanentPredicate(gs, src, strings.TrimSpace(alt))
		if !ok {
			return nil, false
		}
		preds = append(preds, p)
	}
	return func(q *Permanent) bool {
		for _, p := range preds {
			if p(q) {
				return true
			}
		}
		return false
	}, true
}

// tapUntappedCosts collects the recognised tap-N costs of an ability.
func tapUntappedCosts(act *gameast.Activated) []tapUntappedCost {
	if act == nil {
		return nil
	}
	var out []tapUntappedCost
	for _, ex := range act.Cost.Extra {
		if c, ok := parseTapUntappedCost(ex); ok {
			out = append(out, c)
		}
	}
	return out
}

// pickTapUntappedCost chooses distinct untapped permanents of seatIdx to
// pay every tap-N cost of act. The source is excluded when the ability
// also has {T} (it is tapped by that) or the cost says "other"/"another".
// The weakest permanents are chosen first and the source last. ok=false
// when the costs cannot all be paid. Unrecognised noun phrases are
// skipped (left unpaid, as before).
func pickTapUntappedCost(gs *GameState, seatIdx int, src *Permanent, act *gameast.Activated) ([]*Permanent, bool) {
	costs := tapUntappedCosts(act)
	if len(costs) == 0 || gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return nil, true
	}
	used := map[*Permanent]bool{}
	var picks []*Permanent
	for _, c := range costs {
		pred, ok := c.predicate(gs, src)
		if !ok {
			continue
		}
		var cands []*Permanent
		for _, p := range gs.Seats[seatIdx].Battlefield {
			if p == nil || p.Tapped || used[p] || p.PhasedOut {
				continue
			}
			if p == src && (c.other || act.Cost.Tap) {
				continue
			}
			if pred(p) {
				cands = append(cands, p)
			}
		}
		sort.SliceStable(cands, func(i, j int) bool {
			if (cands[i] == src) != (cands[j] == src) {
				return cands[j] == src
			}
			return gs.PowerOf(cands[i]) < gs.PowerOf(cands[j])
		})
		if len(cands) < c.n {
			return nil, false
		}
		for _, p := range cands[:c.n] {
			used[p] = true
			picks = append(picks, p)
		}
	}
	return picks, true
}

// TapUntappedCostsPayable: every recognised "tap N untapped ... you
// control" cost of act can be paid by seatIdx's permanents.
func TapUntappedCostsPayable(gs *GameState, seatIdx int, src *Permanent, act *gameast.Activated) bool {
	_, ok := pickTapUntappedCost(gs, seatIdx, src, act)
	return ok
}

// payTapUntappedCost taps the chosen permanents.
func payTapUntappedCost(gs *GameState, seatIdx int, src *Permanent, picks []*Permanent) {
	for _, p := range picks {
		if p.Tapped {
			continue
		}
		p.Tapped = true
		gs.LogEvent(Event{
			Kind:   "tap",
			Seat:   seatIdx,
			Source: p.Card.DisplayName(),
			Details: map[string]interface{}{
				"reason":     "activation_cost",
				"for_source": sourceName(src),
				"rule":       "602.1",
			},
		})
		FireCardTrigger(gs, "tap_event", map[string]interface{}{
			"seat": seatIdx,
			"perm": p,
		})
		FireTapEventASTTriggers(gs, p)
	}
}

var gyExileXCostRE = regexp.MustCompile(`^exile x (?:([a-z]+) )?cards from your graveyard$`)

// graveyardExileXCost reports an "exile X [<type>] cards from your
// graveyard" cost on act, as a gyExileCost with n unset.
func graveyardExileXCost(act *gameast.Activated) (gyExileCost, bool) {
	if act == nil {
		return gyExileCost{}, false
	}
	for _, ex := range act.Cost.Extra {
		if m := gyExileXCostRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(ex))); m != nil {
			return gyExileCost{types: typeWords(m[1])}, true
		}
	}
	return gyExileCost{}, false
}

// graveyardExileXCap: how many cards seat could exile for the X cost,
// not counting cards already chosen for other costs.
func graveyardExileXCap(seat *Seat, c gyExileCost, taken []*Card) int {
	used := map[*Card]bool{}
	for _, t := range taken {
		used[t] = true
	}
	n := 0
	for _, card := range c.candidates(seat) {
		if !used[card] {
			n++
		}
	}
	return n
}

// pickGraveyardExileX chooses x cards for the X cost.
func pickGraveyardExileX(seat *Seat, c gyExileCost, taken []*Card, x int) []*Card {
	used := map[*Card]bool{}
	for _, t := range taken {
		used[t] = true
	}
	var out []*Card
	for _, card := range c.candidates(seat) {
		if len(out) == x {
			break
		}
		if !used[card] {
			out = append(out, card)
		}
	}
	return out
}
