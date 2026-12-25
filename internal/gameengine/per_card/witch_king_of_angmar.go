package per_card

import (
	"strconv"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// witch_king_of_angmar.go — Witch-king of Angmar.
//
// Oracle text (prod ast_dataset.jsonl):
//
//	Flying
//	Whenever one or more creatures deal combat damage to you, each
//	opponent sacrifices a creature of their choice that dealt combat
//	damage to you this turn. The Ring tempts you.
//	Discard a card: Witch-king of Angmar gains indestructible until end
//	of turn. Tap him.
//
// The trigger parses to an untyped residual, and its event aliased to
// Witch-king's OWN combat damage, so it never fired when creatures hit
// his controller (#1399). It is wired here off the combat damage step's
// player hits: once per step in which his controller is dealt combat
// damage. The creatures that hit his controller are remembered for the
// rest of the turn ("dealt combat damage to you this turn" covers an
// earlier first-strike step too).

func init() {
	registerWitchKingOfAngmar(Global())
	AddResetHook(registerWitchKingOfAngmar)
}

func registerWitchKingOfAngmar(r *Registry) {
	if r == nil {
		return
	}
	r.OnTriggerCollector("Witch-king of Angmar", "combat_damage_players_step", witchKingCollect)
}

func witchKingDamagedKey(seat int) string {
	return "witch_king_hit_seat_" + strconv.Itoa(seat)
}

func witchKingCollect(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	hit := false
	for _, g := range groupCombatDamageHits(gs, ctx, func(h gameengine.CombatPlayerHit) bool {
		return h.DefenderSeat == perm.Controller
	}) {
		hit = true
		for _, src := range g.sources {
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			src.Flags[witchKingDamagedKey(perm.Controller)] = gs.Turn + 1
		}
	}
	if hit {
		gameengine.QueuePerCardTrigger(gs, perm, witchKingResolve, map[string]interface{}{})
	}
}

func witchKingResolve(gs *gameengine.GameState, perm *gameengine.Permanent, _ map[string]interface{}) {
	const slug = "witch_king_of_angmar_sacrifice_ring"
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	key := witchKingDamagedKey(perm.Controller)
	var sacrificed []string
	for _, opp := range gameengine.APNAPOrder(gs) {
		if opp == perm.Controller {
			continue
		}
		seat := gs.Seats[opp]
		if seat == nil || seat.Lost {
			continue
		}
		var candidates []*gameengine.Permanent
		for _, p := range seat.Battlefield {
			if p != nil && !p.PhasedOut && gs.IsCreatureOf(p) && p.Flags[key] == gs.Turn+1 {
				candidates = append(candidates, p)
			}
		}
		if len(candidates) == 0 {
			continue
		}
		victim := candidates[0]
		if chooser, ok := seat.Hat.(gameengine.SacrificeChooser); ok && len(candidates) > 1 {
			if pick := chooser.ChooseSacrifice(gs, opp, perm, "effect", candidates); pick != nil {
				for _, c := range candidates {
					if c == pick {
						victim = pick
						break
					}
				}
			}
		}
		name := victim.Card.DisplayName()
		gameengine.SacrificePermanent(gs, victim, "witch_king_of_angmar")
		sacrificed = append(sacrificed, name)
	}
	gameengine.TheRingTemptsYou(gs, perm.Controller)
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":       perm.Controller,
		"sacrificed": sacrificed,
	})
}
