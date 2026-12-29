package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerNellyBorcaImpulsiveAccuser wires Nelly Borca, Impulsive Accuser.
//
// Oracle text:
//
//	Vigilance
//	Whenever Nelly Borca attacks, suspect target creature. Then goad
//	all suspected creatures.
//	Whenever one or more creatures an opponent controls deal combat
//	damage to one or more of your opponents, you and the controller of
//	those creatures each draw a card.
//
// Suspect/goad continuous flags are stamped on a target creature; the
// shared-draw clause is wired through the combat damage step event.
func registerNellyBorcaImpulsiveAccuser(r *Registry) {
	r.OnTrigger("Nelly Borca, Impulsive Accuser", "attacks", nellySuspect)
	r.OnTriggerCollector("Nelly Borca, Impulsive Accuser", "combat_damage_players_step", nellySharedDrawCollect)
}

func nellySuspect(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "nelly_suspect_then_goad_all"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	// CR §603.2 self-gate: "Whenever Nelly Borca attacks" fires only when Nelly
	// itself attacks. creature_attacks is dispatched once per declared attacker,
	// so without this the suspect + goad-all ran once per attacker. See the Aang
	// and Katara fix (5254f9cf).
	if atk, _ := ctx["attacker_perm"].(*gameengine.Permanent); atk != perm {
		return
	}
	var best *gameengine.Permanent
	var candidates []*gameengine.Permanent
	for _, opp := range gs.Opponents(perm.Controller) {
		s := gs.Seats[opp]
		if s == nil || s.Lost {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || !p.IsCreature() || !canBeTargetedBy(gs, p, perm.Controller) {
				continue
			}
			candidates = append(candidates, p)
			if best == nil || p.Power() > best.Power() {
				best = p
			}
		}
	}
	best = gameengine.ChooseAbilityTarget(gs, perm.Controller, perm, candidates, best)
	if best == nil {
		emitFail(gs, slug, perm.Card.DisplayName(), "no_target_creature", nil)
		return
	}
	gameengine.SuspectCreature(gs, best)
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if gameengine.IsSuspected(p) {
				gameengine.GoadCreature(gs, perm.Controller, p)
			}
		}
	}
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":   perm.Controller,
		"target": best.Card.DisplayName(),
	})
}

// nellySharedDrawCollect: "Whenever one or more creatures an opponent
// controls deal combat damage to one or more of your opponents, you and the
// controller of those creatures each draw a card." Runs on the combat
// damage step event, once per opponent whose creatures dealt such damage,
// per step (#1442; it used to run per creature that connected and
// de-duplicate once per turn).
func nellySharedDrawCollect(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	hits, _ := ctx["hits"].([]gameengine.CombatPlayerHit)
	bySource := map[int]bool{}
	for _, h := range hits {
		if h.Amount <= 0 || h.SourceSeat == perm.Controller || h.DefenderSeat == perm.Controller {
			continue
		}
		bySource[h.SourceSeat] = true
	}
	for _, s := range gameengine.APNAPOrder(gs) {
		if bySource[s] {
			gameengine.QueuePerCardTrigger(gs, perm, nellySharedDraw, map[string]interface{}{"source_seat": s})
		}
	}
}

func nellySharedDraw(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "nelly_shared_draw"
	if gs == nil || perm == nil {
		return
	}
	sourceSeat, _ := ctx["source_seat"].(int)
	gameengine.DrawCards(gs, perm.Controller, 1, perm)
	if sourceSeat >= 0 && sourceSeat < len(gs.Seats) && gs.Seats[sourceSeat] != nil && !gs.Seats[sourceSeat].Lost {
		gameengine.DrawCards(gs, sourceSeat, 1, perm)
	}
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":     perm.Controller,
		"src_seat": sourceSeat,
	})
}
