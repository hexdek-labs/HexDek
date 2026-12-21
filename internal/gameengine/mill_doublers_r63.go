package gameengine

import (
	"fmt"
	"strings"
)

// Mill doublers — CR §614 replacement effects that change how many cards a mill
// puts into a graveyard (e.g. Bruvac the Grandiloquent: "If an opponent would
// mill one or more cards, they mill twice that many cards instead.").
//
// The parser emits Bruvac's clause as a generic `if_intervening_tail` node the
// engine never consumed, so mill doublers were UNWIRED — an opponent milled by
// a Bruvac controller milled the base amount, not double. This applies the
// doubler at the mill AMOUNT (CR: it replaces the NUMBER milled, so a mill of N
// becomes a mill of 2N — do 2N single-card mills, not N mills of 2 cards).

// isMillDoubler reports whether a card is a mill-amount doubler affecting its
// controller's opponents. Detected by name (a unique legendary; mirrors the
// engine's other name-keyed statics) since the parsed AST shape is only a
// generic if_intervening_tail.
func isMillDoubler(c *Card) bool {
	if c == nil {
		return false
	}
	return strings.EqualFold(c.Name, "Bruvac the Grandiloquent")
}

// millDoubleFactor returns the multiplier applied to a mill of `targetSeat`,
// accounting for every mill doubler on the battlefield. Bruvac doubles mills of
// its controller's OPPONENTS only (not the controller's own mills). Multiple
// doublers compound (each is a separate replacement: two Bruvacs → ×4).
func millDoubleFactor(gs *GameState, targetSeat int) int {
	if gs == nil || targetSeat < 0 || targetSeat >= len(gs.Seats) {
		return 1
	}
	factor := 1
	for _, s := range gs.Seats {
		if s == nil || s.Lost || s.LeftGame {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.Card == nil || p.PhasedOut || IsFaceDown(p) || !isMillDoubler(p.Card) || gs.HasLostAllAbilities(p) {
				continue
			}
			// Bruvac: doubles only the controller's opponents' mills.
			if targetSeat != p.Controller {
				factor *= 2
			}
		}
	}
	return factor
}

// FireMillEvent applies count replacements once per affected player and mill
// instruction, not once per card. Discover the live statics at event creation
// so effects cannot survive a permanent leaving play or phasing out. Use the
// existing replacement dispatcher for the affected player's order choice.
func FireMillEvent(gs *GameState, seat, count int, src *Permanent) *ReplEvent {
	ev := NewReplEvent("would_mill")
	ev.Source, ev.TargetSeat = src, seat
	ev.SetCount(count)
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil || gs.Seats[seat].Lost || gs.Seats[seat].LeftGame || count <= 0 {
		ev.Cancelled = true
		return ev
	}
	for i, s := range gs.Seats {
		if s == nil || s.Lost || s.LeftGame {
			continue
		}
		for j, p := range s.Battlefield {
			if p == nil || p.Card == nil || p.Controller == seat || p.PhasedOut || IsFaceDown(p) {
				continue
			}
			name := p.Card.DisplayName()
			double := strings.EqualFold(name, "Bruvac the Grandiloquent")
			add := strings.EqualFold(name, "The Water Crystal")
			if (!double && !add) || gs.HasLostAllAbilities(p) {
				continue
			}
			ev.LocalEffects = append(ev.LocalEffects, &ReplacementEffect{
				EventType: "would_mill", HandlerID: fmt.Sprintf("mill_amount:%d:%d", i, j),
				SourcePerm: p, ControllerSeat: p.Controller, Timestamp: p.Timestamp, Category: CategoryOther,
				Applies: func(_ *GameState, event *ReplEvent) bool { return event.Count() > 0 },
				ApplyFn: func(_ *GameState, event *ReplEvent) {
					// Saturate at max int to keep large copied replacement chains safe.
					n, max := event.Count(), int(^uint(0)>>1)
					if double {
						if n > max/2 {
							n = max
						} else {
							n *= 2
						}
					} else {
						if n > max-4 {
							n = max
						} else {
							n += 4
						}
					}
					event.SetCount(n)
				},
			})
		}
	}
	return FireEvent(gs, ev)
}

// MillCards resolves one player's mill instruction through the shared count
// replacement pipeline. Return the cards moved, including cards redirected to
// exile, for effects that refer to cards milled this way. Zone changes use the
// existing engine path. Multi-player simultaneous triggers and bespoke mill
// handlers not yet migrated to this helper remain separate follow-up work.
func MillCards(gs *GameState, seat, count int, src *Permanent, reason string) []*Card {
	ev := FireMillEvent(gs, seat, count, src)
	if ev.Cancelled || ev.Count() <= 0 {
		return nil
	}
	s := gs.Seats[seat]
	n := ev.Count()
	if n > len(s.Library) {
		n = len(s.Library)
	}
	milled := make([]*Card, 0, n)
	for i := 0; i < n && len(s.Library) > 0; i++ {
		c := s.Library[0]
		if c == nil {
			break
		}
		result := MoveCard(gs, c, seat, "library", "graveyard", reason)
		if result.FinalZone != "" && result.FinalZone != "library" {
			milled = append(milled, c)
			s.Turn.Milled++
		}
	}
	return milled
}
