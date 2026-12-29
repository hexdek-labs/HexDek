package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerGreenwardenOfMurasa wires Greenwarden of Murasa:
//
//	When this creature enters, you may return target card from your graveyard
//	to your hand.
//	When this creature dies, you may exile it. If you do, return target card
//	from your graveyard to your hand.
//
// Not shared: its death half is shared with Cavalier of Thorns through
// exileSelfForGraveyardCard; the parser keeps it as text only.
func registerGreenwardenOfMurasa(r *Registry) {
	onDeath(r, "Greenwarden of Murasa", func(gs *gameengine.GameState, p *gameengine.Permanent, _ map[string]interface{}) {
		exileSelfForGraveyardCard(gs, p, "hand")
	})
}
