package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerTifaMartialArtist wires Tifa, Martial Artist.
//
// Oracle text (Scryfall, verified 2026-05-01):
//
//	{1}{R}{G}{W}
//	Legendary Creature — Human Monk
//
//	Melee (Whenever this creature attacks, it gets +1/+1 until end of
//	turn for each opponent you attacked this combat.)
//	Whenever one or more creatures you control with power 7 or greater
//	deal combat damage to a player, untap all creatures you control. If
//	it's the first combat phase of your turn, there is an additional
//	combat phase after this phase.
//
// Implementation:
//   - Melee — AST keyword, intrinsic to combat resolution.
//   - The trigger runs on the combat damage step event: once per player
//     dealt damage by creatures Tifa's controller controls with power 7
//     or greater, per step (#1442). It used to run per creature that
//     connected, de-duplicate per combat, and gate on Tifa's controller
//     merely controlling some 7-power creature rather than on the
//     creatures that dealt the damage.
//   - On resolution: untap every creature Tifa's controller controls; if
//     this is the first combat phase of the turn and it is Tifa's
//     controller's turn, add an extra combat phase.
func registerTifaMartialArtist(r *Registry) {
	onMatchingCreaturesYouControlDealCombatDamageToAPlayer(r, "Tifa, Martial Artist", tifaPower7, tifaCombatDamage)
}

func tifaPower7(gs *gameengine.GameState, src *gameengine.Permanent) bool {
	return src != nil && gs.PowerOf(src) >= 7
}

func tifaCombatDamage(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "tifa_martial_artist_untap_extra_combat"
	if gs == nil || perm == nil {
		return
	}
	seat := gs.Seats[perm.Controller]
	untapped := 0
	if seat != nil {
		for _, p := range seat.Battlefield {
			if p == nil || !p.IsCreature() || !p.Tapped {
				continue
			}
			p.Tapped = false
			untapped++
		}
	}

	extraGranted := false
	firstCombat := gs.Flags == nil || gs.Flags["combat_phases_this_turn"] <= 1
	if firstCombat && gs.Active == perm.Controller {
		gs.AddExtraCombat(gameengine.PendingExtraCombat{
			SourceCard: perm.Card.DisplayName(),
		})
		extraGranted = true
	}

	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":            perm.Controller,
		"untapped":        untapped,
		"extra_combat":    extraGranted,
		"pending_combats": len(gs.PendingExtraCombats),
	})
}
