package per_card

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerSetzerWanderingGambler wires Setzer, Wandering Gambler:
//
//	When Setzer enters, create The Blackjack, a legendary 3/3 colorless
//	Vehicle artifact token with flying and crew 2.
//	Whenever a Vehicle you control deals combat damage to a player, flip a
//	coin.
//	Whenever you win a coin flip, create two tapped Treasure tokens.
//
// Not shared: the token is this card's own; 5 cards trigger on Vehicle
// damage, each with another effect.
func registerSetzerWanderingGambler(r *Registry) {
	ownETB(r, "Setzer, Wandering Gambler", func(gs *gameengine.GameState, p *gameengine.Permanent) {
		mintTokens(gs, p.Controller, 1, p, false, func() *gameengine.Card {
			return &gameengine.Card{Name: "The Blackjack", BasePower: 3, BaseToughness: 3,
				Types: []string{"token", "legendary", "artifact", "vehicle"},
				AST: &gameast.CardAST{Name: "The Blackjack", Abilities: []gameast.Ability{
					&gameast.Keyword{Name: "flying"}, &gameast.Keyword{Name: "crew", Args: []interface{}{2}}}}}
		})
	})
	r.OnTriggerIf("Setzer, Wandering Gambler", "combat_damage_player", func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		win := rngIntn(gs, 2) == 1
		gs.LogEvent(gameengine.Event{Kind: "coin_flip", Seat: p.Controller, Source: p.Card.DisplayName(), Details: map[string]interface{}{"won": win}})
		if win {
			before := len(gs.Seats[p.Controller].Battlefield)
			gameengine.CreateTreasureToken(gs, p.Controller)
			gameengine.CreateTreasureToken(gs, p.Controller)
			for _, t := range gs.Seats[p.Controller].Battlefield[before:] {
				t.Tapped = true
			}
		}
	}, func(gs *gameengine.GameState, p *gameengine.Permanent, ctx map[string]interface{}) bool {
		s, _ := ctx["source_perm"].(*gameengine.Permanent)
		return s != nil && s.Controller == p.Controller && gameengine.IsVehicle(s)
	})
}
