package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerAmaliaBenavidesCustom upgrades the auto-generated Amalia stub
// (which only stuck a +1/+1 counter on every life-gain trigger) with a
// proper Explore + power-20 board-wipe trigger.
//
// Oracle text:
//
//	Ward—Pay 3 life.
//	Whenever you gain life, Amalia Benavides Aguirre explores. Then
//	destroy all other creatures if its power is exactly 20. (To have
//	this creature explore, reveal the top card of your library. Put
//	that card into your hand if it's a land. Otherwise, put a +1/+1
//	counter on this creature, then put the card back or put it into
//	your graveyard.)
//
// Explore is modeled deterministically: peek the top card; if it's a
// land, put it in hand. Otherwise, +1/+1 counter on Amalia and put the
// card on top (we never mill — keeping the card on top is the
// EV-optimal choice when the next draw is the same card revealed).
// After the explore, if Amalia's power == 20, destroy all OTHER
// creatures across all seats.
//
// Ward—Pay 3 life is engine-side (covered by ward layer) — we surface
// it as an emitPartial breadcrumb only when the auto-gen registered as
// "amalia_ward".
func registerAmaliaBenavidesCustom(r *Registry) {
	r.OnTrigger("Amalia Benavides Aguirre", "life_gained", amaliaExploreOnLifeGain)
}

func amaliaExploreOnLifeGain(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "amalia_explore_on_lifegain"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	gainSeat, _ := ctx["seat"].(int)
	if gainSeat != perm.Controller {
		return
	}
	seat := gs.Seats[perm.Controller]
	if seat == nil {
		return
	}
	// Explore: peek top card.
	wasLand := false
	if len(seat.Library) > 0 {
		top := seat.Library[0]
		if top != nil && cardHasType(top, "land") {
			gameengine.MoveCard(gs, top, perm.Controller, "library", "hand", "amalia_explore_land")
			wasLand = true
		} else {
			perm.AddCounter("+1/+1", 1)
			// Card stays on top — modeled as no-op.
		}
	} else {
		// Empty library — still grants the counter per CR 701.40.
		perm.AddCounter("+1/+1", 1)
	}
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":     perm.Controller,
		"was_land": wasLand,
		"power":    perm.Power(),
	})
	// Power == 20 → destroy all OTHER creatures.
	if perm.Power() == 20 {
		// Collect first, then destroy through the canonical path. The old
		// loop filtered each Battlefield slice in place while MoveCard
		// removed from that same slice, shifting the shared backing array
		// under the filter: surviving permanents (lands, artifacts) were
		// written into the slice twice — the live "appears in both seat N
		// battlefield and seat N battlefield" CardIdentity violation. It
		// also skipped indestructible, regeneration and dies triggers.
		var victims []*gameengine.Permanent
		for _, s := range gs.Seats {
			if s == nil {
				continue
			}
			for _, p := range s.Battlefield {
				if p != nil && p != perm && p.IsCreature() {
					victims = append(victims, p)
				}
			}
		}
		killed := gameengine.DestroyPermanents(gs, victims, perm, true)
		emit(gs, "amalia_power20_wipe", perm.Card.DisplayName(), map[string]interface{}{
			"seat":            perm.Controller,
			"creatures_wiped": killed,
		})
	}
}
