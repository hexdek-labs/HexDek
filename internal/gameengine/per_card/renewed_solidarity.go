package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Renewed Solidarity — {3}{W} Enchantment.
//
//	As this enchantment enters, choose a creature type.
//	Creatures you control of the chosen type get +1/+0.
//	At the beginning of your end step, for each token you control of the
//	chosen type that entered this turn, create a token that's a copy of it.
//
// The end-step trigger's "for each ... create a token that's a copy of
// it" needs a per-element binding the generic for_each resolver doesn't
// have, so it hit condition_unrecognized and created nothing (tape r7 g603
// #988-992: two Zombie tokens had entered that turn). The choice and the
// anthem stay AST-driven.
func init() {
	registerRenewedSolidarity(Global())
	AddResetHook(registerRenewedSolidarity)
}

func registerRenewedSolidarity(r *Registry) {
	r.OnTriggerIf("Renewed Solidarity", "end_step", renewedSolidarityEndStep,
		func(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
			active, ok := ctx["active_seat"].(int)
			return ok && perm != nil && active == perm.Controller
		})
}

func renewedSolidarityEndStep(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "renewed_solidarity_copies"
	if gs == nil || perm == nil || perm.ChosenCreatureType == "" {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	var sources []*gameengine.Permanent
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && p.IsToken() && p.EnteredThisTurn && !p.PhasedOut &&
			gameengine.PermanentIsCreatureType(gs, p, perm.ChosenCreatureType) {
			sources = append(sources, p)
		}
	}
	made := 0
	for _, p := range sources {
		cp := gameengine.MintTokenAsCopyOf(gs, p.Card, seat, gameengine.CurrentMintEnablerID(gs))
		if cp == nil {
			continue
		}
		if enterBattlefieldWithETB(gs, seat, cp, false) != nil {
			made++
		}
	}
	emit(gs, slug, "Renewed Solidarity", map[string]interface{}{
		"seat":   seat,
		"type":   perm.ChosenCreatureType,
		"copies": made,
	})
}
