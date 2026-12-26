package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// Negative-subtype greatest-power draw; shares the mass-removal filter.
// CR 608.2h: determine the number when the selected mode resolves.
func drawGreatestNonSubtypePower(gs *GameState, src *Permanent, e *gameast.ModificationEffect) {
	seat := controllerSeat(src)
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil || len(e.Args) != 1 {
		return
	}
	subtype, ok := e.Args[0].(string)
	if !ok || !isCreatureTypeWord(subtype) {
		return
	}
	max := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if IsCreatureWithoutSubtype(gs, p, subtype) && p.Controller == seat {
			if n := gs.PowerOf(p); n > max {
				max = n
			}
		}
	}
	DrawN(gs, seat, max, src)
}

// Limit the announcement change to the fully supported untargeted choice.
// Other modal cards may require mode-dependent targeting/cost work; do not
// silently change their selection timing as part of this card fix.
func nonSubtypeModalChoice(e gameast.Effect) (*gameast.Choice, bool) {
	c, ok := e.(*gameast.Choice)
	if !ok || c == nil || len(c.Options) != 2 {
		return nil, false
	}
	d, ok := c.Options[0].(*gameast.ModificationEffect)
	if !ok || d == nil || d.ModKind != "draw_greatest_non_subtype_power" || len(d.Args) != 1 {
		return nil, false
	}
	b, ok := c.Options[1].(*gameast.Buff)
	if !ok || b == nil || !b.Target.YouControl {
		return nil, false
	}
	filterSubtype, valid := nonSubtypeMassFilter(b.Target)
	subtype, ok := d.Args[0].(string)
	if !valid || !ok || filterSubtype != subtype {
		return nil, false
	}
	return c, true
}

// CR 601.2b, 700.2a: lock the chosen effect into the stack item rather
// than reconsulting the Hat after responses. The AST remains immutable.
// Existing spell-copy paths that copy Effect inherit the chosen leaf.
func announceNonSubtypeModal(gs *GameState, seat int, e gameast.Effect) gameast.Effect {
	c, ok := nonSubtypeModalChoice(e)
	if !ok || gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return e
	}
	n := 0
	if h := gs.Seats[seat].Hat; h != nil {
		n = h.ChooseMode(gs, seat, append([]gameast.Effect(nil), c.Options...))
	}
	if n < 0 || n >= len(c.Options) {
		n = 0
	}
	return c.Options[n]
}

func bindPreparedNonSubtypeModal(gs *GameState, item *StackItem) {
	if item == nil || item.Card == nil || item.Source != nil {
		return
	}
	if _, ok := nonSubtypeModalChoice(item.Effect); !ok {
		return
	}
	if item.IsCopy {
		// A copy must inherit the announced effect, never choose again.
		// If an unbound choice reaches here, retain an explicit gap rather
		// than executing a different mode after the fact.
		gs.LogEvent(Event{Kind: "parser_gap", Seat: item.Controller, Source: item.Card.DisplayName(), Details: map[string]interface{}{"reason": "copy_missing_announced_non_subtype_mode"}})
		item.Effect = nil
		return
	}
	item.Effect = announceNonSubtypeModal(gs, item.Controller, item.Effect)
}
