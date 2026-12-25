package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// tape_r5_effects.go — spells and abilities that resolved doing nothing in
// the round-5 tape review (#1465 pattern 3). Each card's text parsed to a
// residual / tail node no resolver reads; these handlers own the whole
// effect.
//
//	Midnight Tilling      Mill four cards, then you may return a permanent
//	                      card from among them to your hand.
//	Peer into the Abyss   Target player draws cards equal to half the number
//	                      of cards in their library and loses half their
//	                      life. Round up each time.
//	Extract from Darkness Each player mills two cards. Then you put a
//	                      creature card from a graveyard onto the
//	                      battlefield under your control.
//	Killing Wave          For each creature, its controller sacrifices it
//	                      unless they pay X life.
//	Lich Lord of Unx      {U}{U}{B}{B}: Target player loses X life and
//	                      mills X cards, where X is the number of Zombies
//	                      you control.
func init() {
	registerTapeR5Effects(Global())
	AddResetHook(registerTapeR5Effects)
}

func registerTapeR5Effects(r *Registry) {
	r.OnResolve("Midnight Tilling", midnightTillingResolve)
	r.OnResolve("Peer into the Abyss", peerIntoTheAbyssResolve)
	r.OnResolve("Extract from Darkness", extractFromDarknessResolve)
	r.OnResolve("Killing Wave", killingWaveResolve)
	r.OnActivated("Lich Lord of Unx", lichLordOfUnxActivated)
	r.OwnsActivatedEffect("Lich Lord of Unx", lichLordDrainAbilityIdx)
}

// bestCardBy returns the card with the highest mana value among cards that
// pass keep (nonland preferred over land).
func bestCardBy(cards []*gameengine.Card, keep func(*gameengine.Card) bool) *gameengine.Card {
	var best *gameengine.Card
	bestScore := -1
	for _, c := range cards {
		if c == nil || !keep(c) {
			continue
		}
		score := gameengine.ManaCostOf(c) + 1
		if cardHasType(c, "land") {
			score = 0
		}
		if score > bestScore {
			best, bestScore = c, score
		}
	}
	return best
}

func midnightTillingResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "midnight_tilling"
	if gs == nil || item == nil {
		return
	}
	seat := item.Controller
	var milled []*gameengine.Card
	for _, r := range gameengine.MillBatch(gs, []int{seat}, 4, nil) {
		milled = append(milled, r.Graveyard...)
	}
	pick := bestCardBy(milled, func(c *gameengine.Card) bool {
		return cardHasTypeAny(c, "creature", "artifact", "enchantment", "planeswalker", "land", "battle")
	})
	returned := ""
	if pick != nil {
		gameengine.MoveCard(gs, pick, seat, "graveyard", "hand", slug)
		returned = pick.DisplayName()
	}
	emit(gs, slug, "Midnight Tilling", map[string]interface{}{
		"seat": seat, "milled": len(milled), "returned": returned,
	})
}

func peerIntoTheAbyssResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "peer_into_the_abyss"
	if gs == nil || item == nil {
		return
	}
	// The AI casts it on itself (a draw spell); a seat target, if one was
	// announced, wins.
	target := item.Controller
	for _, t := range item.Targets {
		if t.Kind == gameengine.TargetKindSeat {
			target = t.Seat
		}
	}
	s := gs.Seats[target]
	if s == nil || s.Lost {
		return
	}
	draw := (len(s.Library) + 1) / 2
	gameengine.DrawN(gs, target, draw, nil)
	lose := (s.Life + 1) / 2
	if lose > 0 {
		gameengine.LoseLife(gs, target, lose, "Peer into the Abyss")
	}
	_ = gs.CheckEnd()
	emit(gs, slug, "Peer into the Abyss", map[string]interface{}{
		"seat": item.Controller, "target": target, "drew": draw, "lost": lose,
	})
}

func extractFromDarknessResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "extract_from_darkness"
	if gs == nil || item == nil {
		return
	}
	seat := item.Controller
	var seats []int
	for i, s := range gs.Seats {
		if s != nil && !s.Lost && !s.LeftGame {
			seats = append(seats, i)
		}
	}
	gameengine.MillBatch(gs, seats, 2, nil)
	var best *gameengine.Card
	bestOwner, bestScore := -1, -1
	for _, i := range seats {
		for _, c := range gs.Seats[i].Graveyard {
			if c == nil || !cardHasType(c, "creature") {
				continue
			}
			if score := gameengine.ManaCostOf(c); score > bestScore {
				best, bestOwner, bestScore = c, i, score
			}
		}
	}
	if best == nil {
		emitFail(gs, slug, "Extract from Darkness", "no_creature_card_in_graveyards", nil)
		return
	}
	gameengine.ReanimateCardUnderControl(gs, best, bestOwner, seat, false, "Extract from Darkness")
	emit(gs, slug, "Extract from Darkness", map[string]interface{}{
		"seat": seat, "returned": best.DisplayName(), "from_seat": bestOwner,
	})
}

// killingWavePays is a controller's choice for one creature: pay X life to
// keep it only when it's worth more than X and they stay out of danger.
func killingWavePays(gs *gameengine.GameState, seat int, p *gameengine.Permanent, x, life int) bool {
	if x <= 0 {
		return true
	}
	if life-x < 10 {
		return false
	}
	return gameengine.ManaCostOf(p.Card) >= x || gameengine.IsCommanderCard(gs, p.Owner, p.Card)
}

func killingWaveResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "killing_wave"
	if gs == nil || item == nil {
		return
	}
	x := item.ChosenX
	sacrificed, paid := 0, 0
	for _, seat := range gameengine.APNAPOrder(gs) {
		s := gs.Seats[seat]
		if s == nil || s.Lost {
			continue
		}
		var doomed []*gameengine.Permanent
		for _, p := range append([]*gameengine.Permanent(nil), s.Battlefield...) {
			if p == nil || p.Card == nil || !gs.HasTypeOf(p, "creature") {
				continue
			}
			if killingWavePays(gs, seat, p, x, s.Life) {
				if x > 0 {
					gameengine.LoseLife(gs, seat, x, "Killing Wave")
					paid++
				}
				continue
			}
			doomed = append(doomed, p)
		}
		for _, p := range doomed {
			gameengine.SacrificePermanent(gs, p, "killing_wave")
			sacrificed++
		}
	}
	_ = gs.CheckEnd()
	emit(gs, slug, "Killing Wave", map[string]interface{}{
		"seat": item.Controller, "x": x, "sacrificed": sacrificed, "paid": paid,
	})
}

// lichLordDrainAbilityIdx is the AST index of "{U}{U}{B}{B}: Target player
// loses X life and mills X cards" (index 0 is the token ability).
const lichLordDrainAbilityIdx = 1

func lichLordOfUnxActivated(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "lich_lord_of_unx_drain"
	if gs == nil || src == nil || abilityIdx != lichLordDrainAbilityIdx {
		return
	}
	x := 0
	for _, p := range gs.Seats[src.Controller].Battlefield {
		if p != nil && gs.HasTypeOf(p, "creature") && gs.HasTypeOf(p, "zombie") {
			x++
		}
	}
	target := -1
	if t, ok := ctx["target_seat"].(int); ok {
		target = t
	}
	if target < 0 {
		// Drain the opponent with the lowest life.
		for _, opp := range gs.Opponents(src.Controller) {
			if s := gs.Seats[opp]; s != nil && !s.Lost && (target < 0 || s.Life < gs.Seats[target].Life) {
				target = opp
			}
		}
	}
	if target < 0 || x <= 0 {
		return
	}
	gameengine.LoseLife(gs, target, x, "Lich Lord of Unx")
	gameengine.MillBatch(gs, []int{target}, x, src)
	_ = gs.CheckEnd()
	emit(gs, slug, src.Card.DisplayName(), map[string]interface{}{
		"seat": src.Controller, "target": target, "x": x,
	})
}
