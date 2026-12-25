package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// dread_summons.go — Dread Summons ({X}{B}{B} sorcery).
//
// Oracle text (prod ast_dataset.jsonl):
//
//	Each player mills X cards. For each creature card put into a graveyard
//	this way, you create a tapped 2/2 black Zombie creature token.
//
// The exporter wrote the spell as two "<per-card:...>" placeholders, but no
// per_card handler existed, so the spell did nothing (#1399).

func init() {
	registerDreadSummons(Global())
	AddResetHook(registerDreadSummons)
}

func registerDreadSummons(r *Registry) {
	if r == nil {
		return
	}
	r.OnResolve("Dread Summons", dreadSummonsResolve)
}

func dreadSummonsResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "dread_summons"
	if gs == nil || item == nil {
		return
	}
	seat := item.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}
	x := item.ChosenX
	if x <= 0 {
		x = gs.Flags["x"]
	}
	var seats []int
	for i, s := range gs.Seats {
		if s != nil && !s.Lost && !s.LeftGame {
			seats = append(seats, i)
		}
	}
	creatures := 0
	for _, res := range gameengine.MillBatch(gs, seats, x, nil) {
		for _, c := range res.Graveyard {
			if cardHasType(c, "creature") {
				creatures++
			}
		}
	}
	for i := 0; i < creatures; i++ {
		tok := gameengine.CreateCreatureToken(gs, seat, "Zombie", []string{"creature", "zombie"}, 2, 2)
		if tok != nil {
			tok.Tapped = true
			if tok.Card != nil {
				tok.Card.Colors = []string{"B"}
			}
		}
	}
	emit(gs, slug, "Dread Summons", map[string]interface{}{
		"seat":    seat,
		"x":       x,
		"zombies": creatures,
	})
}
