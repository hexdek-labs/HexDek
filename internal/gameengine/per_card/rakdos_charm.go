package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// rakdos_charm.go — per_card handler for Rakdos Charm.
//
// Oracle text (Instant, {B}{R}):
//
//	Choose one —
//	• Exile all cards from target player's graveyard.
//	• Destroy target artifact.
//	• Each creature deals 1 damage to its controller.
//
// Why a per_card handler: the modal body parsed to an inert `parsed_tail`
// scaffold, so this flexible interaction spell (57 decks) did NOTHING.
// Verified inert: no registered handler.
//
// Mode policy (AI): destroying an artifact is the most reliably useful line →
// prefer the best opponent artifact; else exile the fullest opponent graveyard
// (graveyard hate). The symmetric "each creature pings its controller" mode is
// self-harming and intentionally not auto-chosen (logged not-modeled) — the
// handler fizzles rather than damage its own board.
func init() {
	registerRakdosCharm(Global())
	AddResetHook(registerRakdosCharm)
}

func registerRakdosCharm(r *Registry) {
	if r == nil {
		return
	}
	r.OnResolve("Rakdos Charm", rakdosCharmResolve)
}

func rakdosCharmResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "rakdos_charm"
	if gs == nil || item == nil {
		return
	}
	seat := item.Controller

	// The announced target decides the mode (#1584 sweep): an artifact is
	// destroyed, a player's graveyard exiled. The picks below are only for
	// a lazy resolution with nothing announced.
	if p, ok := announcedPermanentTarget(gs, item); ok {
		if p == nil || !cardHasType(p.Card, "artifact") {
			emitFail(gs, slug, "Rakdos Charm", "announced_artifact_gone", nil)
			return
		}
		name := p.Card.DisplayName()
		gameengine.DestroyPermanent(gs, p, nil)
		emit(gs, slug, "Rakdos Charm", map[string]interface{}{
			"seat": seat, "mode": "destroy_artifact", "target": name,
		})
		_ = gs.CheckEnd()
		return
	}
	if ps, ok := announcedSeatTarget(item); ok {
		rakdosCharmExileGraveyard(gs, seat, ps)
		return
	}

	// Mode 2: destroy best opponent artifact (reuses Abrade's picker).
	if art := bestOpponentArtifact(gs, seat); art != nil {
		name := art.Card.DisplayName()
		gameengine.DestroyPermanent(gs, art, nil)
		emit(gs, slug, "Rakdos Charm", map[string]interface{}{
			"seat": seat, "mode": "destroy_artifact", "target": name,
		})
		_ = gs.CheckEnd()
		return
	}

	// Mode 1: exile the fullest opponent graveyard.
	target := -1
	for _, opp := range gs.Opponents(seat) {
		s := gs.Seats[opp]
		if s == nil || s.Lost || len(s.Graveyard) == 0 {
			continue
		}
		if target < 0 || len(s.Graveyard) > len(gs.Seats[target].Graveyard) {
			target = opp
		}
	}
	if target >= 0 {
		rakdosCharmExileGraveyard(gs, seat, target)
		return
	}

	emitPartial(gs, slug, "Rakdos Charm", "each_creature_pings_controller_mode_not_modeled_symmetric")
	emitFail(gs, slug, "Rakdos Charm", "no_artifact_or_graveyard_target", nil)
}

// rakdosCharmExileGraveyard — "Exile all cards from target player's
// graveyard."
func rakdosCharmExileGraveyard(gs *gameengine.GameState, seat, target int) {
	const slug = "rakdos_charm"
	if target < 0 || target >= len(gs.Seats) || gs.Seats[target] == nil {
		return
	}
	snapshot := append([]*gameengine.Card(nil), gs.Seats[target].Graveyard...)
	exiled := 0
	gameengine.RunExileInstruction(gs, func(instruction *gameengine.ExileInstruction) {
		for _, c := range snapshot {
			if c == nil {
				continue
			}
			if instruction.ExileCard(c, target, "graveyard", "Rakdos Charm").FinalZone == "exile" {
				exiled++
			}
		}
	})
	emit(gs, slug, "Rakdos Charm", map[string]interface{}{
		"seat": seat, "mode": "exile_graveyard", "target": target, "exiled": exiled,
	})
}
