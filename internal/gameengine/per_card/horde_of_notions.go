package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerHordeOfNotions wires Horde of Notions:
//
//	Vigilance, trample, haste
//	{W}{U}{B}{R}{G}: You may play target Elemental card from your graveyard
//	without paying its mana cost.
//
// Not shared: the only card that plays a card of a type from the graveyard
// as an ability.
func registerHordeOfNotions(r *Registry) {
	elementalSpell := func(c *gameengine.Card) bool { return cardHasType(c, "elemental") }
	onActivation(r, "Horde of Notions", 3, func(gs *gameengine.GameState, p *gameengine.Permanent) bool {
		return bestCardBy(gs.Seats[p.Controller].Graveyard, func(c *gameengine.Card) bool { return elementalSpell(c) && !cardHasType(c, "land") }) != nil
	}, func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		castBestForFree(gs, p.Controller, gs.Seats[p.Controller].Graveyard, "graveyard", "Horde of Notions", false, elementalSpell)
	})
}
