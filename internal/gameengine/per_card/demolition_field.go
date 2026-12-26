package per_card

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerDemolitionField wires Demolition Field.
//
// Oracle text:
//
//	{T}: Add {C}.
//	{2}, {T}, Sacrifice this land: Destroy target nonbasic land an opponent
//	controls. That land's controller may search their library for a basic
//	land card, put it onto the battlefield, then shuffle. You may search
//	your library for a basic land card, put it onto the battlefield, then
//	shuffle.
//
// The second ability exported as an untyped_effect pointing at a per-card
// slug that had no handler, so it resolved doing nothing: no land
// destroyed, no basic fetched (tape r11 #424-#431). The handler owns that
// ability (index 1; the mana ability stays with the AST). The target is an
// opponent's nonbasic land, preferring the opponent with the most of them;
// both searches are taken (each is a free basic land).
func registerDemolitionField(r *Registry) {
	r.OnActivated("Demolition Field", demolitionFieldActivated)
	r.OwnsActivatedEffect("Demolition Field", 1)
}

func demolitionFieldActivated(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "demolition_field_destroy_fetch"
	if gs == nil || src == nil || abilityIdx != 1 {
		return
	}
	me := src.Controller
	if me < 0 || me >= len(gs.Seats) {
		return
	}
	var target *gameengine.Permanent
	best := 0
	for _, opp := range gs.LivingOpponents(me) {
		s := gs.Seats[opp]
		if s == nil {
			continue
		}
		var first *gameengine.Permanent
		n := 0
		for _, p := range s.Battlefield {
			if p == nil || p.Card == nil || p.PhasedOut || !p.IsLand() || cardHasType(p.Card, "basic") {
				continue
			}
			if !gameengine.CanBeTargetedBy(gs, p, me) {
				continue
			}
			if first == nil {
				first = p
			}
			n++
		}
		if first != nil && n > best {
			best, target = n, first
		}
	}
	basicFetch := &gameast.Tutor{
		Query:        gameast.Filter{Base: "basic_land", Quantifier: "one"},
		Destination:  "battlefield",
		Count:        *gameast.NumInt(1),
		ShuffleAfter: true,
	}
	destroyed := ""
	if target != nil {
		victim := target.Controller
		destroyed = target.Card.DisplayName()
		gameengine.DestroyPermanent(gs, target, src)
		gameengine.ResolveTutorGeneric(gs, victim, basicFetch)
	}
	gameengine.ResolveTutorGeneric(gs, me, basicFetch)
	emit(gs, slug, "Demolition Field", map[string]interface{}{
		"seat":      me,
		"destroyed": destroyed,
	})
}
