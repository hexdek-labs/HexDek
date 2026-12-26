package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerMarduSiegebreaker wires Mardu Siegebreaker.
//
// Oracle text:
//
//	Deathtouch, haste
//	When this creature enters, exile up to one other target creature you
//	control until this creature leaves the battlefield.
//	Whenever this creature attacks, for each opponent, create a tapped
//	token that's a copy of the exiled card attacking that opponent. At
//	the beginning of your next end step, sacrifice those tokens.
//
// The export lost the ETB exile's "until this creature leaves" (the
// creature was exiled for good) and left the attack trigger as an
// unrecognised for_each conditional around untyped text, so it made no
// tokens (tape r11 g1002 #2464, #2625; g1003 #653). The handler owns both:
//   - ETB: exiles the highest-power other NONTOKEN creature you control,
//     linked to the Siegebreaker (a token would cease to exist in exile and
//     leave nothing to copy); "up to one" means none when there is none.
//   - LTB: returns the linked card.
//   - Attack: one tapped token copy of the linked card per living opponent,
//     each attacking that opponent, sacrificed at your next end step.
func registerMarduSiegebreaker(r *Registry) {
	r.OnETB("Mardu Siegebreaker", marduSiegebreakerETB)
	r.OwnsETBTrigger("Mardu Siegebreaker")
	r.OnTrigger("Mardu Siegebreaker", "permanent_ltb", ltbReturnLinkedExile)
	r.OnTrigger("Mardu Siegebreaker", "creature_attacks", marduSiegebreakerAttack)
}

func marduSiegebreakerETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "mardu_siegebreaker_exile"
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	seat := gs.Seats[perm.Controller]
	if seat == nil {
		return
	}
	var pick *gameengine.Permanent
	for _, p := range seat.Battlefield {
		if p == nil || p == perm || p.Card == nil || p.PhasedOut || !p.IsCreature() || p.IsToken() {
			continue
		}
		if pick == nil || p.Power() > pick.Power() {
			pick = p
		}
	}
	if pick == nil {
		emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{"seat": perm.Controller, "exiled": ""})
		return
	}
	name := pick.Card.DisplayName()
	exileLinkedPermanent(gs, perm, pick)
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{"seat": perm.Controller, "exiled": name})
}

func marduSiegebreakerAttack(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "mardu_siegebreaker_attack_copies"
	if gs == nil || perm == nil || perm.Card == nil || ctx == nil {
		return
	}
	if atk, _ := ctx["attacker_perm"].(*gameengine.Permanent); atk != perm {
		return
	}
	var exiled *gameengine.Card
	for _, c := range perm.LinkedExile {
		if c != nil {
			exiled = c
			break
		}
	}
	seat := gs.Seats[perm.Controller]
	if exiled == nil || seat == nil || seat.Lost {
		emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{"seat": perm.Controller, "tokens": 0})
		return
	}
	var tokens []*gameengine.Permanent
	for _, opp := range gs.LivingOpponents(perm.Controller) {
		card := gameengine.MintTokenAsCopyOf(gs, exiled, perm.Controller, perm.Card.InstanceID)
		if card == nil {
			continue
		}
		tok := &gameengine.Permanent{
			Card:          card,
			Controller:    perm.Controller,
			Owner:         perm.Controller,
			Tapped:        true,
			SummoningSick: true,
			Timestamp:     gs.NextTimestamp(),
			Counters:      map[string]int{},
			Flags:         map[string]int{},
		}
		gameengine.MarkEnteredAttacking(tok)
		seat.Battlefield = append(seat.Battlefield, tok)
		gameengine.SetAttackerDefender(tok, opp)
		gameengine.RegisterReplacementsForPermanent(gs, tok)
		gameengine.FirePermanentETBTriggers(gs, tok)
		tokens = append(tokens, tok)
	}
	if len(tokens) > 0 {
		toSac := tokens
		gs.RegisterDelayedTrigger(&gameengine.DelayedTrigger{
			TriggerAt:      "next_end_step", // it attacks on its controller's turn: this turn's end step
			ControllerSeat: perm.Controller,
			SourceCardName: perm.Card.DisplayName(),
			OneShot:        true,
			EffectFn: func(gs *gameengine.GameState) {
				for _, tok := range toSac {
					if tok != nil && siegebreakerTokenInPlay(gs, tok) {
						gameengine.SacrificePermanent(gs, tok, "mardu_siegebreaker")
					}
				}
			},
		})
	}
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":    perm.Controller,
		"copy_of": exiled.DisplayName(),
		"tokens":  len(tokens),
	})
}

func siegebreakerTokenInPlay(gs *gameengine.GameState, tok *gameengine.Permanent) bool {
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p == tok {
				return true
			}
		}
	}
	return false
}
