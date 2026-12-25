package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerTemmetNaktamunsWill wires Temmet, Naktamun's Will.
//
// Oracle text (Scryfall, verified 2026-05-04):
//
//	Vigilance, menace
//	Whenever you attack, draw a card, then discard a card.
//	Whenever you draw a card, Zombies you control get +1/+1 until end
//	  of turn.
//
// Implementation:
//   - "attack_declared": draw + discard (loot via highest-CMC heuristic).
//   - "card_drawn" (every draw, draw step included): gate on drawer_seat
//     == perm.Controller and give each Zombie creature we control a +1/+1
//     Modification with Duration until_end_of_turn, which the cleanup
//     step removes. It used to listen on player_would_draw (effect draws
//     only) and stamp permanent +1/+1 counters, so the pump never wore
//     off and stacked turn over turn (tape r5 g404). Owning card_drawn
//     also keeps the AST draw trigger from firing a second copy.
//   - Vigilance/menace handled by AST keyword pipeline.
func registerTemmetNaktamunsWill(r *Registry) {
	r.OnTrigger("Temmet, Naktamun's Will", "attack_declared", temmetOnAttack)
	r.OnTrigger("Temmet, Naktamun's Will", "card_drawn", temmetOnDraw)
}

func temmetOnAttack(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "temmet_attack_loot"
	if gs == nil || perm == nil {
		return
	}
	// "Whenever you attack" fires once per declare-attackers step, but the
	// engine fires "attack_declared" once per declared attacker. Gate to the
	// first hit per turn so the loot resolves once per combat, not once per
	// attacker (Caesar/Raffine once-per-turn dedup pattern).
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	if perm.Flags["temmet_attack_fired"] >= gs.Turn {
		return
	}
	perm.Flags["temmet_attack_fired"] = gs.Turn
	seat := gs.Seats[perm.Controller]
	if seat == nil {
		return
	}
	drawn := drawOne(gs, perm.Controller, perm.Card.DisplayName())
	discardName := ""
	if len(seat.Hand) > 0 {
		idx := 0
		bestCMC := -1
		for i, c := range seat.Hand {
			if c == nil {
				continue
			}
			if cm := gameengine.ManaCostOf(c); cm > bestCMC {
				bestCMC = cm
				idx = i
			}
		}
		card := seat.Hand[idx]
		discardName = card.DisplayName()
		gameengine.MoveCard(gs, card, perm.Controller, "hand", "graveyard", "temmet_loot_discard")
	}
	drawnName := ""
	if drawn != nil {
		drawnName = drawn.DisplayName()
	}
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":    perm.Controller,
		"drawn":   drawnName,
		"discard": discardName,
	})
}

func temmetOnDraw(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "temmet_zombie_pump"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	drawSeat, ok := ctx["drawer_seat"].(int)
	if !ok || drawSeat != perm.Controller {
		return
	}
	seat := gs.Seats[perm.Controller]
	if seat == nil {
		return
	}
	pumped := 0
	for _, p := range seat.Battlefield {
		if p == nil || p.Card == nil || p.PhasedOut || !gs.HasTypeOf(p, "creature") || !gs.HasTypeOf(p, "zombie") {
			continue
		}
		p.Modifications = append(p.Modifications, gameengine.Modification{
			Power:     1,
			Toughness: 1,
			Duration:  "until_end_of_turn",
			Timestamp: gs.NextTimestamp(),
		})
		pumped++
	}
	if pumped > 0 {
		gs.InvalidateCharacteristicsCache()
	}
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":   perm.Controller,
		"pumped": pumped,
	})
}
