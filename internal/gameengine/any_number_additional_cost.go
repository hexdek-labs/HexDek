package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// any_number_additional_cost.go — "As an additional cost to cast this
// spell, [you may] sacrifice / exile any number of <things>[. This spell
// costs {N} less to cast for each <thing> <verb> this way.]"
//
//	Torgaar, Famine Incarnate   sacrifice creatures, {2} less each
//	Dargo, the Shipwrecker      sacrifice artifacts and/or creatures, {2} less
//	Rottenmouth Viper           sacrifice nonland permanents, {1} less
//	the March cycle             exile <color> cards from your hand, {2} less
//	Gorex, the Tombshell        exile creature cards from your graveyard, {2} less
//	Devouring Rage / Greed, Corpse Cobble, Vicious Betrayal
//	                            sacrifice any number; the spell counts them
//
// None of these was paid: the text fell outside the mandatory-cost reader
// ("you may", "any number") and the "costs less for each ... this way"
// reduction is skipped by the self cost reducer (it can't know the count).
// The caster now chooses the number (amount_choice.go) before paying mana;
// the reduction comes off the generic part of the cost, the things are
// sacrificed / exiled with the other additional costs (CR 601.2f-h), and
// the number rides on the stack item for "for each ... sacrificed this
// way" at resolution (chainChosenAmount).

var reAnyNumberAddCost = regexp.MustCompile(`^as an additional cost to cast this (?:spell|card), (you may )?(sacrifice|exile) any number of (.+?)( from your (?:hand|graveyard))?(?:\. this spell costs \{(\d+)\} less to cast for each [a-z ]+? this way)?\.?$`)

// costMetaAnyNumberPaid is the CostMeta key for the number chosen.
const (
	costMetaAnyNumberPaid  = "any_number_paid"
	costMetaAnyNumberSaved = "any_number_saved"
)

// anyNumberCost is a parsed "any number" additional cost.
type anyNumberCost struct {
	optional bool
	verb     string // "sacrifice" / "exile"
	noun     string
	zone     string // "" (battlefield), "hand", "graveyard"
	reduce   int    // generic mana less per thing
}

func anyNumberAdditionalCost(card *Card) (anyNumberCost, bool) {
	if card == nil || card.AST == nil {
		return anyNumberCost{}, false
	}
	for _, ab := range card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "additional_cost" {
			continue
		}
		raw := firstStringArg(st.Modification.Args)
		if raw == "" {
			raw = st.Raw
		}
		m := reAnyNumberAddCost.FindStringSubmatch(strings.ToLower(strings.TrimSpace(raw)))
		if m == nil {
			continue
		}
		c := anyNumberCost{optional: m[1] != "", verb: m[2], noun: m[3]}
		switch {
		case strings.Contains(m[4], "hand"):
			c.zone = "hand"
		case strings.Contains(m[4], "graveyard"):
			c.zone = "graveyard"
		}
		if m[5] != "" {
			c.reduce, _ = strconv.Atoi(m[5])
		}
		return c, true
	}
	return anyNumberCost{}, false
}

// anyNumberCandidates lists what the cost can take, least valuable first.
func (c anyNumberCost) candidates(gs *GameState, seatIdx int, spell *Card) ([]*Permanent, []*Card, bool) {
	seat := gs.Seats[seatIdx]
	if c.verb == "sacrifice" && c.zone == "" {
		match, ok := sacFilterFromPhrase(gs, anyNumberNoun(c.noun))
		if !ok {
			sub := strings.TrimSuffix(strings.TrimSpace(c.noun), "s")
			if strings.Contains(sub, " ") || sub == "" {
				return nil, nil, false
			}
			match = func(p *Permanent) bool { return p != nil && !p.PhasedOut && gs.HasSubtypeOf(p, sub) }
		}
		var ps []*Permanent
		for _, p := range seat.Battlefield {
			if p != nil && !p.PhasedOut && match(p) {
				ps = append(ps, p)
			}
		}
		sortSacrificeCandidates(gs, ps)
		return ps, nil, true
	}
	if c.verb == "exile" && c.zone != "" {
		want := strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(c.noun), "s"), " card")
		pool := seat.Hand
		if c.zone == "graveyard" {
			pool = seat.Graveyard
		}
		var cs []*Card
		for _, x := range pool {
			if x == nil || x == spell {
				continue
			}
			if code := colorWords[want]; code != "" {
				if !cardHasColor(x, code) {
					continue
				}
			} else if want != "" && !cardHasType(x, want) {
				continue
			}
			cs = append(cs, x)
		}
		sortDiscardCandidates(cs)
		return nil, cs, true
	}
	return nil, nil, false
}

// chooseAnyNumberCost asks the caster how many things to pay and returns
// the number and the generic mana it saves. genericLeft is the generic
// part of the cost still to pay; avail the mana available.
func chooseAnyNumberCost(gs *GameState, seatIdx int, card *Card, c anyNumberCost, genericLeft, cost, avail int) (int, int) {
	ps, cs, ok := c.candidates(gs, seatIdx, card)
	if !ok {
		return 0, 0
	}
	max := len(ps) + len(cs)
	req := AmountRequest{Card: card, Kind: c.verb, Max: max, Permanents: ps, Cards: cs}
	if c.zone == "graveyard" {
		req.Kind = "exile_graveyard"
	}
	if !c.optional {
		req.Min = 0 // "sacrifice any number" may still be zero (CR 107.1b)
	}
	if c.reduce > 0 {
		req.Per = "mana"
		useful := (genericLeft + c.reduce - 1) / c.reduce
		if useful < max {
			req.Max = useful
		}
		req.Useful = req.Max
		if short := cost - avail; short > 0 {
			req.Need = (short + c.reduce - 1) / c.reduce
		}
	} else {
		req.Per = anyNumberPer(&Permanent{Card: card, Owner: seatIdx, Controller: seatIdx}, "")
	}
	n := chooseAmount(gs, seatIdx, req)
	saved := n * c.reduce
	if saved > genericLeft {
		saved = genericLeft
	}
	return n, saved
}

// payAnyNumberCost sacrifices / exiles n of the cost's candidates.
func payAnyNumberCost(gs *GameState, seatIdx int, card *Card, c anyNumberCost, n int) {
	if n <= 0 {
		return
	}
	ps, cs, ok := c.candidates(gs, seatIdx, card)
	if !ok {
		return
	}
	paid := 0
	for _, p := range ps {
		if paid >= n {
			break
		}
		if sacrificePermanentImpl(gs, p, nil, "additional_cost") {
			paid++
		}
	}
	from := "hand"
	if c.zone == "graveyard" {
		from = "graveyard"
	}
	for _, x := range cs {
		if paid >= n {
			break
		}
		MoveCard(gs, x, seatIdx, from, "exile", "additional_cost")
		paid++
	}
	gs.LogEvent(Event{
		Kind:    "additional_cost_paid",
		Seat:    seatIdx,
		Source:  card.DisplayName(),
		Amount:  paid,
		Details: map[string]interface{}{"paid": c.verb + "_any_number", "rule": "601.2h"},
	})
}

// pipCount is the number of coloured / hybrid mana symbols in a mana cost
// (what a generic reduction can't pay).
func pipCount(manaCost string) int {
	req := ParseCostRequirements(manaCost)
	n := len(req.Hybrid)
	for _, c := range req.Pure {
		n += c
	}
	return n
}
