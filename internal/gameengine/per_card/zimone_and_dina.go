package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerZimoneAndDina wires Zimone and Dina.
//
// Oracle text:
//
//	Whenever you draw your second card each turn, target opponent loses
//	2 life and you gain 2 life.
//	{T}, Sacrifice another creature: Draw a card. You may put a land
//	card from your hand onto the battlefield tapped. If you control
//	eight or more lands, repeat this process once.
//
// Implementation:
//   - "card_drawn" gated on drawer_seat == perm.Controller. Track
//     draws-this-turn on perm.Flags. On the second draw of the turn,
//     target lowest-life living opponent: drain 2, gain 2.
//   - Activated ability: tap + sac another creature (cost) → draw 1 and
//     optionally put a land from hand tapped; if 8+ lands, repeat the
//     draw + land drop once (the sacrifice is a cost, not repeated).
func registerZimoneAndDina(r *Registry) {
	r.OnTrigger("Zimone and Dina", "card_drawn", zimoneDinaCardDrawn)
	r.OnActivated("Zimone and Dina", zimoneDinaActivate)
	// #1140 — the handler owns the effect of the activated ability (AST
	// index 1); the AST continuation would put a land from the GRAVEYARD.
	r.OwnsActivatedEffect("Zimone and Dina", 1)
}

func zimoneDinaCardDrawn(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "zimone_and_dina_second_draw_drain"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	drawerSeat, ok := ctx["drawer_seat"].(int)
	if !ok || drawerSeat != perm.Controller {
		return
	}
	// #1193: "your second card each turn" is the seat's draw ordinal
	// (Turn.CardsDrawn, reset for every seat each game turn), so draws
	// before Zimone and Dina entered count.
	if nth, _ := ctx["nth_this_turn"].(int); nth != 2 {
		return
	}
	target := -1
	bestLife := 1 << 30
	for _, opp := range gs.Opponents(perm.Controller) {
		s := gs.Seats[opp]
		if s == nil || s.Lost {
			continue
		}
		if s.Life < bestLife {
			bestLife = s.Life
			target = opp
		}
	}
	if target < 0 {
		return
	}
	gameengine.LoseLife(gs, target, 2, perm.Card.DisplayName())
	_ = gs.CheckEnd()
	gameengine.GainLife(gs, perm.Controller, 2, perm.Card.DisplayName())
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":     perm.Controller,
		"opponent": target,
	})
}

func zimoneDinaActivate(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "zimone_and_dina_sac_draw"
	if gs == nil || src == nil {
		return
	}
	seat := gs.Seats[src.Controller]
	if seat == nil || seat.Lost {
		return
	}
	// #1140 — on the live path the dispatcher has already paid {T} and
	// sacrificed another creature (the cost), so the handler only runs the
	// effect. A direct call (no AST Activated at abilityIdx) pays here.
	if src.Tapped && dispatcherHandledActivationCosts(src, abilityIdx) {
		zimoneDinaResolve(gs, src, slug)
		return
	}
	if src.Tapped {
		emitFail(gs, slug, src.Card.DisplayName(), "already_tapped", nil)
		return
	}
	// Need another creature to sacrifice.
	var sacFodder *gameengine.Permanent
	bestPow := 1 << 30
	for _, p := range seat.Battlefield {
		if p == nil || p.Card == nil || p == src || !p.IsCreature() {
			continue
		}
		if pp := p.Power(); pp < bestPow {
			bestPow = pp
			sacFodder = p
		}
	}
	if sacFodder == nil {
		emitFail(gs, slug, src.Card.DisplayName(), "no_sac_target", nil)
		return
	}
	src.Tapped = true
	gameengine.SacrificePermanent(gs, sacFodder, "zimone_dina_sac")
	zimoneDinaResolve(gs, src, slug)
}

// zimoneDinaResolve is the effect: "Draw a card. You may put a land card
// from your hand onto the battlefield tapped. If you control eight or more
// lands, repeat this process once." The process is the draw and the land
// drop; the sacrifice is the cost and is not repeated.
func zimoneDinaResolve(gs *gameengine.GameState, src *gameengine.Permanent, slug string) {
	seat := gs.Seats[src.Controller]
	zimoneDinaProcess(gs, src)
	landCount := 0
	for _, p := range seat.Battlefield {
		if p != nil && p.IsLand() {
			landCount++
		}
	}
	repeated := false
	if landCount >= 8 && !gs.CheckEnd() {
		zimoneDinaProcess(gs, src)
		repeated = true
	}
	emit(gs, slug, src.Card.DisplayName(), map[string]interface{}{
		"seat":     src.Controller,
		"lands":    landCount,
		"repeated": repeated,
	})
}

func zimoneDinaDoOnce(gs *gameengine.GameState, src, fodder *gameengine.Permanent) {
	// SacrificePermanent (CR §701.21a) handles §614 "would die"
	// replacements, §903.9b commander redirect (Zimone-and-Dina decks
	// often sacrifice legendary commanders for value — Yawgmoth /
	// Ashnod's Altar style), detachAll for auras/equipment, replacement
	// unregister, dies/LTB triggers, descend tracking, and the proper
	// sacrifice event log. The pre-fix moveCardBetweenZones direct call
	// bypassed all of these.
	gameengine.SacrificePermanent(gs, fodder, "zimone_dina_sac")
	zimoneDinaProcess(gs, src)
}

// zimoneDinaProcess: draw a card, then put a land card from hand onto the
// battlefield tapped if there is one.
func zimoneDinaProcess(gs *gameengine.GameState, src *gameengine.Permanent) {
	drawOne(gs, src.Controller, src.Card.DisplayName())
	// Drop a land from hand tapped if possible.
	seat := gs.Seats[src.Controller]
	if seat == nil {
		return
	}
	for _, c := range seat.Hand {
		if c == nil || !cardHasType(c, "land") {
			continue
		}
		moveCardBetweenZones(gs, src.Controller, c, "hand", "battlefield", "zimone_dina_land_drop")
		// Find the new permanent and tap it.
		for _, p := range seat.Battlefield {
			if p != nil && p.Card == c {
				p.Tapped = true
				break
			}
		}
		break
	}
}
