package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerKefkaDancingMad wires Kefka, Dancing Mad:
//
//	During your turn, Kefka has indestructible.
//	At the beginning of your end step, exile a card at random from each
//	opponent's graveyard. You may cast any number of spells from among cards
//	exiled this way without paying their mana costs. Then each player who owns
//	a spell you cast this way loses life equal to its mana value.
//
// Not shared: the only card that casts random cards from all opposing
// graveyards.
func registerKefkaDancingMad(r *Registry) {
	r.OnTriggerIf("Kefka, Dancing Mad", "end_step", kefkaEndStep, isOwnTurn)
	kefkaShield := func(gs *gameengine.GameState, p *gameengine.Permanent) {
		if gs.Active == p.Controller {
			grantKeywordUntilEOT(gs, p, "indestructible")
		}
	}
	r.OnETB("Kefka, Dancing Mad", kefkaShield)
	r.OnStateHook("Kefka, Dancing Mad", "upkeep_controller", func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) { kefkaShield(gs, p) })

}

func kefkaEndStep(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
	var cards []*gameengine.Card
	for _, o := range gs.LivingOpponents(p.Controller) {
		if gy := gs.Seats[o].Graveyard; len(gy) > 0 {
			c := gy[rngIntn(gs, len(gy))]
			gameengine.MoveCard(gs, c, o, "graveyard", "exile", "kefka_dancing_mad")
			cards = append(cards, c)
		}
	}
	for _, c := range cards {
		if cardHasType(c, "land") {
			continue
		}
		mv := cardCMC(c)
		if castForFree(gs, p.Controller, c, "exile", "Kefka, Dancing Mad", false) {
			gameengine.LoseLife(gs, c.Owner, mv, "Kefka, Dancing Mad")
		}
	}
}
