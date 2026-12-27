package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// could_produce_mana.go — tape r16 (Exotic Orchard g1504, Fellwar Stone
// g1505, Reflecting Pool g1503).
//
// "{T}: Add one mana of any color that a land an opponent controls could
// produce" (Exotic Orchard, Fellwar Stone, Quirion / Sylvok Explorer) and
// "... any type that a land you control could produce" (Reflecting Pool,
// Cactus Preserve, Incubation Druid, Naga Vitalist, Horizon of Progress,
// Harvester Druid, Star Compass's basic lands, Plaza of Harmony's Gates)
// parsed as plain "one mana of any color", so they made colours no
// qualifying land could produce: Orchard's blue paid for Worldwalker Helm
// with no opponent able to make blue. The colours are now the union of
// what the qualifying lands could produce right now; "any type" includes
// colorless. A land whose own mana is this kind of ability adds nothing to
// another's set (it could produce only what the others do).

var couldProduceRE = regexp.MustCompile(`add one mana of any (color|type) that an? (basic land|land|gate) (an opponent|you) controls? could produce`)

type couldProduceScope struct {
	opponents bool // "an opponent controls" (else "you control")
	basic     bool // "a basic land"
	gate      bool // "a gate"
	anyType   bool // "any type": colorless counts
}

// couldProduceScopeOf reports c's "any color/type that a land ... could
// produce" mana ability, if it has one.
func couldProduceScopeOf(c *Card) (couldProduceScope, bool) {
	if c == nil || c.AST == nil {
		return couldProduceScope{}, false
	}
	for _, ab := range c.AST.Abilities {
		act, ok := ab.(*gameast.Activated)
		if !ok {
			continue
		}
		m := couldProduceRE.FindStringSubmatch(strings.ToLower(act.Raw))
		if m == nil {
			continue
		}
		return couldProduceScope{
			opponents: m[3] == "an opponent",
			basic:     m[2] == "basic land",
			gate:      m[2] == "gate",
			anyType:   m[1] == "type",
		}, true
	}
	return couldProduceScope{}, false
}

// couldProduceMana: the colours (and colorless, for "any type") the lands
// in scope could produce for the permanent self, controlled by seat.
func couldProduceMana(gs *GameState, seat int, scope couldProduceScope, self *Permanent) (uint8, bool) {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) {
		return 0, false
	}
	seats := []int{seat}
	if scope.opponents {
		seats = gs.Opponents(seat)
	}
	var mask uint8
	colorless := false
	for _, si := range seats {
		s := gs.Seats[si]
		if s == nil || s.Lost {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p == self || p.Card == nil || p.PhasedOut || !p.IsLand() {
				continue
			}
			if scope.basic && !cardHasType(p.Card, "basic") {
				continue
			}
			if scope.gate && !gs.HasTypeOf(p, "gate") && !cardHasType(p.Card, "gate") {
				continue
			}
			if _, ok := couldProduceScopeOf(p.Card); ok {
				continue
			}
			m, c := landProducedProfileOn(gs, p)
			mask |= m
			colorless = colorless || c
		}
	}
	return mask, colorless && scope.anyType
}

// couldProduceColor picks the colour such a source adds: the one the
// seat's hand needs most that its pool doesn't hold, else the first it
// can make (W U B R G, then C). "" when it can make nothing.
func couldProduceColor(seat *Seat, mask uint8, colorless bool) string {
	if seat == nil {
		return ""
	}
	want := seatManaWant(seat)
	have := filterFloating(EnsureTypedPool(seat))
	best, gap := "", -1<<30
	for slot, col := range []string{"W", "U", "B", "R", "G"} {
		if mask&(1<<slot) == 0 {
			continue
		}
		if g := want[slot] - have[slot]; g > gap {
			best, gap = col, g
		}
	}
	if best == "" && colorless {
		return "C"
	}
	return best
}

// couldProduceAddMana resolves an "any color/type a land ... could
// produce" add for source src: one mana of a colour it can make, or
// nothing. ok=false when src has no such ability.
func couldProduceAddMana(gs *GameState, src *Permanent, n int) bool {
	if src == nil || src.Card == nil {
		return false
	}
	scope, ok := couldProduceScopeOf(src.Card)
	if !ok {
		return false
	}
	seat := gs.Seats[src.Controller]
	mask, colorless := couldProduceMana(gs, src.Controller, scope, src)
	color := couldProduceColor(seat, mask, colorless)
	if color == "" {
		gs.LogEvent(Event{Kind: "add_mana_none", Seat: src.Controller, Source: sourceName(src),
			Details: map[string]interface{}{"reason": "no qualifying land could produce mana"}})
		return true
	}
	AddMana(gs, seat, color, n, sourceName(src))
	return true
}
