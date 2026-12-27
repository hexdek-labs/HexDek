package gameengine

import (
	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// reanimate_those.go — mass temporary reanimation.
//
//	Rally the Ancestors "Return each creature card with mana value X or
//	                     less from your graveyard to the battlefield. Exile
//	                     those creatures at the beginning of your next
//	                     upkeep. Exile Rally the Ancestors."
//	Wake the Dead       "Return X target creature cards from your graveyard
//	                     to the battlefield. Sacrifice those creatures at
//	                     the beginning of the next end step."
//
// astload placeholder_sentences.go rebuilds these spells; this file is the
// engine half: the "mana value X or less" bound is read at resolution, and
// every creature the Reanimate returned is recorded so the delayed "those
// creatures" rider (delayed_rider.go) acts on all of them, not just the
// last one.

// reanimateBindManaValueX returns e with its "mana_value<=x" marker
// replaced by the concrete bound for this resolution's X.
func reanimateBindManaValueX(gs *GameState, src *Permanent, e *gameast.Reanimate) *gameast.Reanimate {
	if e == nil || !filterHasExtra(e.Query, astload.ManaValueAtMostX) {
		return e
	}
	x, _ := evalNumber(gs, src, gameast.NumStr("x"))
	if x < 0 {
		x = 0
	}
	cp := *e
	cp.Query.Extra = nil
	for _, ex := range e.Query.Extra {
		if ex != astload.ManaValueAtMostX {
			cp.Query.Extra = append(cp.Query.Extra, ex)
		}
	}
	cp.Query.ManaValueOp, cp.Query.ManaValue = "<=", &x
	return &cp
}

// chainRecordReturned notes the permanent c became on seat's battlefield.
func chainRecordReturned(gs *GameState, seat int, c *Card) {
	ch := currentChain(gs)
	if ch == nil || c == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card == c {
			ch.returned = append(ch.returned, p)
			return
		}
	}
}
