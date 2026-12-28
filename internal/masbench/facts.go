package masbench

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// String renders a fact the way the issue table shows it.
func (f Fact) String() string {
	if len(f.AnyOf) > 0 {
		var alts []string
		for _, l := range f.AnyOf {
			var parts []string
			for _, g := range l {
				parts = append(parts, g.String())
			}
			alts = append(alts, "("+strings.Join(parts, " & ")+")")
		}
		return "any_of[" + strings.Join(alts, " | ") + "]"
	}
	var b strings.Builder
	b.WriteString(f.Fact)
	if f.Seat != nil {
		fmt.Fprintf(&b, " s%d", *f.Seat)
	}
	if len(f.Seats) > 0 {
		fmt.Fprintf(&b, " seats%v", f.Seats)
	}
	if f.Card != "" {
		fmt.Fprintf(&b, " %q", f.Card)
	}
	if f.Kind != "" {
		fmt.Fprintf(&b, " %s", f.Kind)
	}
	switch {
	case len(f.Is) > 0:
		fmt.Fprintf(&b, " = %s", string(f.Is))
	case f.AtLeast != nil:
		fmt.Fprintf(&b, " >= %d", *f.AtLeast)
	case f.AtMost != nil:
		fmt.Fprintf(&b, " <= %d", *f.AtMost)
	}
	return b.String()
}

// evalFact reports whether f holds and what the engine shows.
func (r *runner) evalFact(f Fact) (bool, string) {
	if len(f.AnyOf) > 0 {
		var gots []string
		for _, l := range f.AnyOf {
			all := true
			var g []string
			for _, ff := range l {
				ok, got := r.evalFact(ff)
				g = append(g, got)
				if !ok {
					all = false
				}
			}
			if all {
				return true, strings.Join(g, " & ")
			}
			gots = append(gots, strings.Join(g, " & "))
		}
		return false, strings.Join(gots, " | ")
	}
	val, err := r.factValue(f)
	if err != nil {
		return false, "?" + err.Error()
	}
	return compare(f, val), fmt.Sprintf("%v", val)
}

func compare(f Fact, val interface{}) bool {
	switch v := val.(type) {
	case int:
		if len(f.Is) > 0 {
			var want int
			if json.Unmarshal(f.Is, &want) != nil {
				return false
			}
			return v == want
		}
		if f.AtLeast != nil && v < *f.AtLeast {
			return false
		}
		if f.AtMost != nil && v > *f.AtMost {
			return false
		}
		return f.AtLeast != nil || f.AtMost != nil
	case bool:
		var want bool
		if json.Unmarshal(f.Is, &want) != nil {
			return false
		}
		return v == want
	case [2]int:
		var want [2]int
		if json.Unmarshal(f.Is, &want) != nil {
			return false
		}
		return v == want
	}
	return false
}

func (r *runner) factValue(f Fact) (interface{}, error) {
	gs := r.gs
	seatN := -1
	if f.Seat != nil {
		seatN = *f.Seat
		if seatN < 0 || seatN >= len(gs.Seats) {
			return nil, fmt.Errorf("seat %d", seatN)
		}
	}
	var seat *gameengine.Seat
	if seatN >= 0 {
		seat = gs.Seats[seatN]
	}
	count := func(cards []*gameengine.Card) int {
		n := 0
		for _, c := range cards {
			if c != nil && cardIs(c, f.Card) {
				n++
			}
		}
		return n
	}
	// battlefield permanents of the seat named f.Card (layer names).
	named := func() []*gameengine.Permanent {
		var out []*gameengine.Permanent
		for _, p := range seat.Battlefield {
			if p == nil || p.Card == nil || p.PhasedOut {
				continue
			}
			ch := gameengine.GetEffectiveCharacteristics(gs, p)
			name := ch.Name
			if name == "" {
				name = p.Card.DisplayName()
			}
			// The name the layers give it (a copy, a transformed face);
			// CR 111.4: an unnamed token is named for its subtypes plus
			// "Token", and the boards name it by its subtypes alone.
			if nameMatches(name, f.Card) && !ch.FaceDown {
				out = append(out, p)
			}
		}
		return out
	}
	switch f.Fact {
	case "life":
		return seat.Life, nil
	case "in_game":
		return !seat.Lost && !seat.LeftGame, nil
	case "won":
		if seat.Won {
			return true, nil
		}
		if seat.Lost || seat.LeftGame {
			return false, nil
		}
		for i, s := range gs.Seats {
			if i != seatN && !s.Lost && !s.LeftGame {
				return false, nil
			}
		}
		return true, nil
	case "hand_size":
		return len(seat.Hand), nil
	case "library_size":
		return len(seat.Library), nil
	case "graveyard_size":
		return len(seat.Graveyard), nil
	case "exile_size":
		return len(seat.Exile), nil
	case "creature_count":
		n := 0
		for _, p := range seat.Battlefield {
			if p != nil && !p.PhasedOut && gs.IsCreatureOf(p) {
				n++
			}
		}
		return n, nil
	case "total_power":
		n := 0
		for _, p := range seat.Battlefield {
			if p != nil && !p.PhasedOut && gs.IsCreatureOf(p) {
				n += gs.PowerOf(p)
			}
		}
		return n, nil
	case "active_player":
		return gs.Active, nil
	case "total_life_lost":
		n := 0
		for _, s := range f.Seats {
			if s >= 0 && s < len(gs.Seats) && s < len(r.board.Players) {
				if d := r.board.Players[s].Life - gs.Seats[s].Life; d > 0 {
					n += d
				}
			}
		}
		return n, nil
	case "hand_count":
		return count(seat.Hand), nil
	case "library_count":
		return count(seat.Library), nil
	case "graveyard_count":
		return count(seat.Graveyard), nil
	case "exile_count":
		return count(seat.Exile), nil
	case "command_count":
		return count(seat.CommandZone), nil
	case "battlefield_count":
		return len(named()), nil
	case "tapped_count":
		n := 0
		for _, p := range named() {
			if p.Tapped {
				n++
			}
		}
		return n, nil
	case "tokens_made":
		return r.tokens[seatN][f.Card] + r.tokens[seatN][f.Card+" Token"], nil
	case "power_toughness":
		ps := named()
		if len(ps) == 0 {
			return nil, fmt.Errorf("no %s on seat %d's battlefield", f.Card, seatN)
		}
		ch := gameengine.GetEffectiveCharacteristics(gs, ps[0])
		return [2]int{ch.Power, ch.Toughness}, nil
	case "counters":
		ps := named()
		if len(ps) == 0 {
			return 0, nil
		}
		return ps[0].Counters[f.Kind], nil
	case "can_cast":
		return r.canCast(seatN, f.Card), nil
	}
	return nil, fmt.Errorf("unknown fact %s", f.Fact)
}

// canCast tries to cast the card in a clone of the game, with all of the
// seat's mana sources tapped for it.
func (r *runner) canCast(seatIdx int, name string) bool {
	seat := r.gs.Seats[seatIdx]
	card := findIn(seat.Hand, name)
	zone := "hand"
	if card == nil {
		card = findIn(seat.CommandZone, name)
		zone = "command"
	}
	if card == nil {
		return false
	}
	saveCur := r.cur
	r.cur = nil
	defer func() { r.cur = saveCur }()
	_, ok := r.probeAt(-1, seatIdx, card, func(g *gameengine.GameState) error {
		s := g.Seats[seatIdx]
		if zone == "command" {
			c := findIn(s.CommandZone, name)
			return gameengine.CastCommanderFromCommandZone(g, seatIdx, c.DisplayName(), gameengine.ManaCostOf(c))
		}
		c := findIn(s.Hand, name)
		if err := gameengine.CastSpell(g, seatIdx, c, nil); err != nil {
			return err
		}
		if findPtr(s.Hand, c) {
			return fmt.Errorf("not cast")
		}
		return nil
	}, func(*gameengine.Event) bool { return false })
	return ok
}

// nameMatches compares a permanent's current name with a board's name: the
// whole name, a face of a "Front // Back" name, or a token's name without
// " Token".
func nameMatches(have, want string) bool {
	if strings.EqualFold(have, want) || strings.EqualFold(strings.TrimSuffix(have, " Token"), want) {
		return true
	}
	if strings.Contains(have, " // ") {
		for _, f := range strings.Split(have, " // ") {
			if strings.EqualFold(strings.TrimSpace(f), want) {
				return true
			}
		}
	}
	return false
}
