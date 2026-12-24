package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerSwordOfFeastAndFamine wires up Sword of Feast and Famine.
//
// Oracle text:
//
//	Equipped creature gets +2/+2 and has protection from black and
//	from green.
//	Whenever equipped creature deals combat damage to a player,
//	that player discards a card and you untap all lands you control.
//
// For the engine, the critical clause is the combat-damage trigger:
// it untaps all lands the equipped creature's controller controls.
// This enables infinite combats with Aggravated Assault or similar
// "extra combat if you have mana" cards -- attack, deal damage, untap
// lands, use lands to pay for extra combat, repeat.
//
// Implementation:
//   - OnTrigger "combat_damage_dealt": untap all lands controlled by
//     the equipment holder, and force one opponent to discard.
func registerSwordOfFeastAndFamine(r *Registry) {
	r.OnTrigger("Sword of Feast and Famine", "combat_damage_player", swordFeastFamineTrigger)
}

func swordFeastFamineTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "sword_feast_famine_untap"
	if gs == nil || perm == nil {
		return
	}
	sourceSeat, _ := ctx["source_seat"].(int)
	sourceName, _ := ctx["source_card"].(string)
	if sourceSeat != perm.Controller {
		return
	}
	if perm.AttachedTo == nil || perm.AttachedTo.Card == nil ||
		perm.AttachedTo.Card.DisplayName() != sourceName {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}

	// Untap all lands controlled by the seat.
	untapped := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || !p.IsLand() || !p.Tapped {
			continue
		}
		p.Tapped = false
		untapped++
	}

	// "That player discards a card" — the player who was dealt the
	// damage, not the first opponent holding cards (tape g7 #616-#621:
	// Yuriko hit S2, whose hand was empty, and S1 discarded).
	if defender, ok := ctx["defender_seat"].(int); ok && defender >= 0 && defender < len(gs.Seats) &&
		gs.Seats[defender] != nil && len(gs.Seats[defender].Hand) > 0 {
		gameengine.DiscardN(gs, defender, 1, "")
	}

	emit(gs, slug, "Sword of Feast and Famine", map[string]interface{}{
		"seat":          seat,
		"lands_untapped": untapped,
	})
}
