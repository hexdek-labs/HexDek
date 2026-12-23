package per_card

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// sieges_khans_dragons.go — the Fate Reforged Sieges (69,357 live
// parser-gap observations across the five).
//
// "As this enchantment enters, choose Khans or Dragons." followed by two
// bulleted abilities, only one of which the permanent has. The parser
// emits the choice as Modification{choose, ["faction","khans_or_dragons"]}
// (no resolve case → parser_gap on every entry) and the two modes as
// Static typed_spell_effect "modal-option: ..." residuals, which a
// permanent never resolves — so every Siege was a blank enchantment.
//
// Each Siege now chooses as it enters (OwnsETBTrigger suppresses the
// unhandled AST node) and implements the chosen mode:
//
//	Outpost   Khans:   upkeep — exile the top card of your library; you may
//	                   play it this turn.
//	          Dragons: whenever a creature you control leaves the
//	                   battlefield, 1 damage to any target.
//	Citadel   Khans:   beginning of combat on your turn — two +1/+1
//	                   counters on target creature you control.
//	          Dragons: beginning of combat on each opponent's turn — tap
//	                   target creature that player controls.
//	Frontier  Khans:   beginning of each of your main phases — add {G}{G}.
//	          Dragons: whenever a creature with flying you control enters,
//	                   you may have it fight target creature you don't
//	                   control.
//	Monastery Khans:   beginning of your draw step — draw an additional
//	                   card, then discard a card.
//	          Dragons: spells your opponents cast that target you or a
//	                   permanent you control cost {2} more (cost_modifiers.go).
//	Palace    Khans:   upkeep — return target creature card from your
//	                   graveyard to your hand.
//	          Dragons: upkeep — each opponent loses 2 life and you gain 2.
//
// The mode lives in perm.Flags[siegeDragonsFlag] (1 = Dragons, else Khans);
// gameengine reads the same key for Monastery Siege's cost increase.

const siegeDragonsFlag = gameengine.SiegeDragonsFlag

func registerSieges(r *Registry) {
	for _, name := range []string{"Outpost Siege", "Citadel Siege", "Frontier Siege", "Monastery Siege", "Palace Siege"} {
		r.OnETB(name, siegeChooseMode)
		r.OwnsETBTrigger(name)
	}
	r.OnTrigger("Outpost Siege", "upkeep_controller", outpostSiegeUpkeep)
	r.OnTrigger("Outpost Siege", "permanent_ltb", outpostSiegeCreatureLeaves)
	r.OnTrigger("Citadel Siege", "combat_begin", citadelSiegeCombat)
	r.OnTrigger("Frontier Siege", "precombat_main_controller", frontierSiegeMainPhase)
	r.OnTrigger("Frontier Siege", "postcombat_main_controller", frontierSiegeMainPhase)
	r.OnTrigger("Frontier Siege", "permanent_etb", frontierSiegeFlyerEnters)
	r.OnTrigger("Monastery Siege", "draw_step_controller", monasterySiegeDraw)
	r.OnTrigger("Palace Siege", "upkeep_controller", palaceSiegeUpkeep)
}

func siegeIsDragons(perm *gameengine.Permanent) bool {
	return perm != nil && perm.Flags != nil && perm.Flags[siegeDragonsFlag] == 1
}

// siegeChooseMode picks Khans or Dragons as the Siege enters. Khans is the
// card-advantage / tempo half for every Siege except Palace, which takes
// Dragons (drain) unless the graveyard already holds creatures to regrow.
func siegeChooseMode(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	dragons := false
	if perm.Card.DisplayName() == "Palace Siege" {
		dragons = countCreatureCardsInGraveyard(gs, perm.Controller) < 2
	}
	mode := "khans"
	if dragons {
		perm.Flags[siegeDragonsFlag] = 1
		mode = "dragons"
	} else {
		delete(perm.Flags, siegeDragonsFlag)
	}
	emit(gs, "siege_choose_mode", perm.Card.DisplayName(), map[string]interface{}{
		"seat": perm.Controller, "mode": mode,
	})
}

func countCreatureCardsInGraveyard(gs *gameengine.GameState, seat int) int {
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	n := 0
	for _, c := range gs.Seats[seat].Graveyard {
		if c != nil && cardHasType(c, "creature") {
			n++
		}
	}
	return n
}

func activeSeatIs(ctx map[string]interface{}, seat int) bool {
	a, ok := ctx["active_seat"].(int)
	return ok && a == seat
}

// --- Outpost Siege ----------------------------------------------------------

func outpostSiegeUpkeep(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || siegeIsDragons(perm) || !activeSeatIs(ctx, perm.Controller) {
		return
	}
	// The canonical impulse primitive: exile the top card, grant
	// play-this-turn to the controller.
	gameengine.ResolveEffect(gs, perm, &gameast.ModificationEffect{ModKind: "impulse_play", Args: []interface{}{"until end of turn, you may play that card"}})
}

func outpostSiegeCreatureLeaves(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || !siegeIsDragons(perm) {
		return
	}
	left, _ := ctx["perm"].(*gameengine.Permanent)
	if left == nil || left == perm || left.Controller != perm.Controller || !left.IsCreature() {
		return
	}
	if opp := lowestLifeOpponent(gs, perm.Controller); opp >= 0 {
		gameengine.DealDamage(gs, opp, 1, perm.Card.DisplayName())
		emit(gs, "outpost_siege_dragons_ping", perm.Card.DisplayName(), map[string]interface{}{
			"seat": perm.Controller, "target_seat": opp, "creature": left.Card.DisplayName(),
		})
	}
}

// --- Citadel Siege ----------------------------------------------------------

func citadelSiegeCombat(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	active, ok := ctx["active_seat"].(int)
	if !ok {
		return
	}
	if !siegeIsDragons(perm) {
		if active != perm.Controller {
			return
		}
		var best *gameengine.Permanent
		for _, p := range gs.Seats[perm.Controller].Battlefield {
			if p == nil || !gs.IsCreatureOf(p) || !gameengine.CanBeTargetedByCombat(gs, p, perm.Controller, perm.Card) {
				continue
			}
			if best == nil || gs.PowerOf(p) > gs.PowerOf(best) || (!p.SummoningSick && best.SummoningSick) {
				best = p
			}
		}
		if best != nil {
			gameengine.PutCountersTriggered(gs, best, "+1/+1", 2, perm)
			emit(gs, "citadel_siege_khans", perm.Card.DisplayName(), map[string]interface{}{
				"seat": perm.Controller, "target": best.Card.DisplayName(),
			})
		}
		return
	}
	// Dragons — only on an OPPONENT's turn; tap that player's best
	// untapped creature (pre-attack).
	if active == perm.Controller || active < 0 || active >= len(gs.Seats) {
		return
	}
	var best *gameengine.Permanent
	for _, p := range gs.Seats[active].Battlefield {
		if p == nil || p.Tapped || !gs.IsCreatureOf(p) || !gameengine.CanBeTargetedByCombat(gs, p, perm.Controller, perm.Card) {
			continue
		}
		if best == nil || gs.PowerOf(p) > gs.PowerOf(best) {
			best = p
		}
	}
	if best != nil {
		best.Tapped = true
		emit(gs, "citadel_siege_dragons_tap", perm.Card.DisplayName(), map[string]interface{}{
			"seat": perm.Controller, "target": best.Card.DisplayName(),
		})
	}
}

// --- Frontier Siege ---------------------------------------------------------

func frontierSiegeMainPhase(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || siegeIsDragons(perm) || !activeSeatIs(ctx, perm.Controller) {
		return
	}
	gameengine.AddMana(gs, gs.Seats[perm.Controller], "G", 2, perm.Card.DisplayName())
}

func frontierSiegeFlyerEnters(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || !siegeIsDragons(perm) {
		return
	}
	flyer, _ := ctx["perm"].(*gameengine.Permanent)
	if flyer == nil || flyer.Controller != perm.Controller || !gs.IsCreatureOf(flyer) || !gs.HasKeywordOf(flyer, "flying") {
		return
	}
	// "you may" — only fight something the flyer kills without dying.
	pow, tough := gs.PowerOf(flyer), gs.ToughnessOf(flyer)
	var best *gameengine.Permanent
	for _, opp := range gs.Opponents(perm.Controller) {
		for _, p := range gs.Seats[opp].Battlefield {
			if p == nil || !gs.IsCreatureOf(p) || !gameengine.CanBeTargetedByCombat(gs, p, perm.Controller, perm.Card) {
				continue
			}
			if gs.ToughnessOf(p) > pow || gs.PowerOf(p) >= tough {
				continue
			}
			if best == nil || gs.PowerOf(p) > gs.PowerOf(best) {
				best = p
			}
		}
	}
	if best != nil {
		gameengine.FightPermanents(gs, flyer, best, perm)
	}
}

// --- Monastery Siege --------------------------------------------------------

func monasterySiegeDraw(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || siegeIsDragons(perm) || !activeSeatIs(ctx, perm.Controller) {
		return
	}
	gameengine.DrawN(gs, perm.Controller, 1, perm)
	gameengine.DiscardN(gs, perm.Controller, 1, "")
	emit(gs, "monastery_siege_khans_loot", perm.Card.DisplayName(), map[string]interface{}{
		"seat": perm.Controller,
	})
}

// --- Palace Siege -----------------------------------------------------------

func palaceSiegeUpkeep(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || !activeSeatIs(ctx, perm.Controller) {
		return
	}
	seat := gs.Seats[perm.Controller]
	if seat == nil {
		return
	}
	if siegeIsDragons(perm) {
		drained := 0
		for _, opp := range gs.Opponents(perm.Controller) {
			if s := gs.Seats[opp]; s != nil && !s.Lost {
				gameengine.LoseLife(gs, opp, 2, perm.Card.DisplayName())
				drained++
			}
		}
		gameengine.GainLife(gs, perm.Controller, 2, perm.Card.DisplayName())
		emit(gs, "palace_siege_dragons_drain", perm.Card.DisplayName(), map[string]interface{}{
			"seat": perm.Controller, "opponents": drained,
		})
		return
	}
	var best *gameengine.Card
	for _, c := range seat.Graveyard {
		if c != nil && cardHasType(c, "creature") && (best == nil || cardCMC(c) > cardCMC(best)) {
			best = c
		}
	}
	if best != nil {
		gameengine.MoveCard(gs, best, perm.Controller, "graveyard", "hand", "palace_siege_khans")
		emit(gs, "palace_siege_khans_regrow", perm.Card.DisplayName(), map[string]interface{}{
			"seat": perm.Controller, "card": best.DisplayName(),
		})
	}
}
