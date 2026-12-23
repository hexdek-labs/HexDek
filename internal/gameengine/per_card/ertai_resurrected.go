package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerErtaiResurrected wires Ertai Resurrected (40,361 live
// parser-gap observations).
//
//	Flash
//	When Ertai Resurrected enters, choose up to one —
//	• Counter target spell, activated ability, or triggered ability. Its
//	  controller draws a card.
//	• Destroy another target creature or planeswalker. Its controller
//	  draws a card.
//
// The parser emits the ETB as modal_header_typed (no resolve case →
// parser_gap, nothing chosen) with the modes as two trailing Static
// typed_spell_effect + its_controller_draws pairs that never resolve. The
// handler owns the ETB: counter the topmost opposing stack object when
// there is one (Ertai is flashed in response), otherwise destroy the most
// threatening opposing creature or planeswalker it can target; the
// affected object's controller draws. "Up to one" — with neither, nothing.
func registerErtaiResurrected(r *Registry) {
	r.OnETB("Ertai Resurrected", ertaiResurrectedETB)
	r.OwnsETBTrigger("Ertai Resurrected")
}

func ertaiResurrectedETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "ertai_resurrected_etb"
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	seat := perm.Controller

	// Mode 1 — counter the topmost opposing spell or ability.
	for i := len(gs.Stack) - 1; i >= 0; i-- {
		it := gs.Stack[i]
		if it == nil || it.Countered || it.Controller == seat {
			continue
		}
		it.Countered = true
		victim := it.Controller
		gameengine.DrawN(gs, victim, 1, perm)
		name := ""
		if it.Card != nil {
			name = it.Card.DisplayName()
		}
		emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
			"seat": seat, "mode": "counter", "target": name, "drew": victim,
		})
		return
	}

	// Mode 2 — destroy another target creature or planeswalker.
	var best *gameengine.Permanent
	bestScore := -1
	for _, opp := range gs.Opponents(seat) {
		for _, p := range gs.Seats[opp].Battlefield {
			if p == nil || p.Card == nil || p == perm {
				continue
			}
			isPW := cardHasType(p.Card, "planeswalker")
			if !isPW && !gs.IsCreatureOf(p) {
				continue
			}
			if !gameengine.CanBeTargetedByCombat(gs, p, seat, perm.Card) {
				continue
			}
			score := gs.PowerOf(p) + gameengine.ManaCostOf(p.Card)
			if isPW {
				score += 4 + p.Counters["loyalty"]
			}
			if score > bestScore {
				best, bestScore = p, score
			}
		}
	}
	if best == nil {
		emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
			"seat": seat, "mode": "none",
		})
		return
	}
	victim := best.Controller
	name := best.Card.DisplayName()
	gameengine.DestroyPermanent(gs, best, perm)
	gameengine.DrawN(gs, victim, 1, perm)
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat": seat, "mode": "destroy", "target": name, "drew": victim,
	})
}
