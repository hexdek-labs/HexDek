package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// filter_land.go — #1280: filter lands.
//
// Shadowmoor / Eventide filters ("{T}: Add {C}. {B/R}, {T}: Add {B}{B},
// {B}{R}, or {R}{R}.") and Odyssey filters ("{1}, {T}: Add {R}{G}.") turn
// one mana plus the land into two coloured mana. The land tapper (#1319)
// models only free mana abilities, so a Shadowmoor filter only ever made
// {C} and an Odyssey filter (no free ability) never tapped at all. Graven
// Cairns, Cascade Bluffs, Twilight Mire, Rugged Prairie, Fetid Heath,
// Flooded Grove, Mossfire Valley, Darkwater Catacombs, Skycloud Expanse,
// ... are in ~900 lines of the server's deck lists.
//
// A filter ability here is a land's activated mana ability whose cost is
// {T} plus exactly one mana symbol (one generic, or one two-colour hybrid)
// and whose effect adds two mana: a fixed pair (Odyssey) or "{X}{X}, {X}{Y},
// or {Y}{Y}" (Shadowmoor). TapFilterLand pays that symbol from the floating
// pool and adds the two mana, choosing colours the seat's hand needs.

type landFilter struct {
	costColors []string // the hybrid symbol's colours; empty for a generic {1}
	out        []string // the colours the two mana may be
	fixed      bool     // out is exactly the two mana added (Odyssey)
}

var filterChoiceRE = regexp.MustCompile(`^add \{([wubrg])\}\{([wubrg])\}, \{([wubrg])\}\{([wubrg])\},? or \{([wubrg])\}\{([wubrg])\}\.?$`)

func landFilterOf(c *Card) (landFilter, bool) {
	if c == nil || c.AST == nil {
		return landFilter{}, false
	}
	for _, ab := range c.AST.Abilities {
		act, ok := ab.(*gameast.Activated)
		if !ok {
			continue
		}
		k := act.Cost
		if !k.Tap || k.Untap || k.Mana == nil || len(k.Mana.Symbols) != 1 || k.Sacrifice != nil || k.Discard != nil ||
			k.PayLife != nil || k.ExileSelf || k.ReturnSelfToHand || k.RemoveCountersN != nil || len(k.Extra) > 0 {
			continue
		}
		sym := k.Mana.Symbols[0]
		var f landFilter
		switch {
		case len(sym.Color) == 2 && sym.Generic == 0:
			f.costColors = []string{strings.ToUpper(sym.Color[0]), strings.ToUpper(sym.Color[1])}
		case len(sym.Color) == 0 && sym.Generic == 1:
		default:
			continue
		}
		switch e := act.Effect.(type) {
		case *gameast.AddMana:
			if e.AnyColorCount != 0 || len(e.Pool) != 2 {
				continue
			}
			for _, s := range e.Pool {
				if len(s.Color) != 1 || strings.EqualFold(s.Color[0], "C") {
					f.out = nil
					break
				}
				f.out = append(f.out, strings.ToUpper(s.Color[0]))
			}
			if len(f.out) != 2 {
				continue
			}
			f.fixed = true
		case *gameast.ModificationEffect:
			if e.ModKind != "add_mana_effect" || len(e.Args) == 0 {
				continue
			}
			text, _ := e.Args[0].(string)
			m := filterChoiceRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(text)))
			if m == nil {
				continue
			}
			x, y := strings.ToUpper(m[1]), strings.ToUpper(m[6])
			if x == y {
				continue
			}
			f.out = []string{x, y}
		default:
			continue
		}
		return f, true
	}
	return landFilter{}, false
}

// IsFilterLand: the land has a filter mana ability.
func IsFilterLand(c *Card) bool {
	_, ok := landFilterOf(c)
	return ok
}

// seatManaWant: the coloured pips (W U B R G C) of the cards in the seat's
// hand and command zone, as TapLandForMana reads them.
func seatManaWant(seat *Seat) [6]int {
	var want [6]int
	for _, card := range append(append([]*Card(nil), seat.Hand...), seat.CommandZone...) {
		if card == nil {
			continue
		}
		req := ParseCostRequirements(card.ManaCostString)
		for slot, n := range req.Pure {
			want[slot] = max(want[slot], n)
		}
	}
	return want
}

var filterSlot = map[string]int{"W": 0, "U": 1, "B": 2, "R": 3, "G": 4}

func filterFloating(p *ColoredManaPool) [6]int {
	return [6]int{p.W, p.U, p.B, p.R, p.G, p.C}
}

// FilterLandHelps: filtering now gives a colour the hand needs that the
// pool doesn't already hold.
func FilterLandHelps(seat *Seat, land *Permanent) bool {
	f, ok := landFilterOf(land.Card)
	if !ok {
		return false
	}
	want := seatManaWant(seat)
	have := filterFloating(EnsureTypedPool(seat))
	for _, c := range f.out {
		if s := filterSlot[c]; want[s] > have[s] {
			return true
		}
	}
	return false
}

// TapFilterLand pays the land's filter cost from the floating pool, taps
// it and adds its two mana. Returns false (and changes nothing) when the
// land can't filter now.
func TapFilterLand(gs *GameState, seat *Seat, land *Permanent) bool {
	if gs == nil || seat == nil || land == nil || land.Card == nil || land.Tapped || land.PhasedOut ||
		land.Controller != seat.Idx || !land.IsLand() {
		return false
	}
	f, ok := landFilterOf(land.Card)
	if !ok {
		return false
	}
	p := EnsureTypedPool(seat)
	want := seatManaWant(seat)
	have := filterFloating(p)
	paid := ""
	if len(f.costColors) == 0 {
		// Pay the {1} with the colour that costs the seat least (tape
		// r18 g1701: both of Coram's filters ate its {B}).
		paid = debitAbilityGenericPip(seat, p, f.out)
	} else {
		// Spend the hybrid colour the hand needs least; fall back to Any.
		best, bestSurplus := "", -1<<30
		for _, c := range f.costColors {
			s := filterSlot[c]
			if have[s] > 0 && have[s]-want[s] > bestSurplus {
				best, bestSurplus = c, have[s]-want[s]
			}
		}
		if best != "" {
			paid = PayColoredPip(p, best, "")
		} else if p.Any > 0 {
			p.Any--
			paid = "any"
		}
	}
	if paid == "" {
		return false
	}
	seat.ManaPool = p.Total()
	land.Tapped = true
	var added []string
	if f.fixed {
		added = f.out
	} else {
		floating := filterFloating(p)
		for i := 0; i < 2; i++ {
			pick, gap := f.out[0], -1<<30
			for _, c := range f.out {
				if g := want[filterSlot[c]] - floating[filterSlot[c]]; g > gap {
					pick, gap = c, g
				}
			}
			added = append(added, pick)
			floating[filterSlot[pick]]++
		}
	}
	for _, c := range added {
		AddMana(gs, seat, c, 1, land.Card.DisplayName())
	}
	recordFilterTap(land, paid, added)
	gs.LogEvent(Event{
		Kind:   "filter_land",
		Seat:   seat.Idx,
		Target: -1,
		Source: land.Card.DisplayName(),
		Amount: 2,
		Details: map[string]interface{}{
			"paid":  paid,
			"added": strings.Join(added, ""),
			"rule":  "605.1a",
		},
	})
	return true
}
