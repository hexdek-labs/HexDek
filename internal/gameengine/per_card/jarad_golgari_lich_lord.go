package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerJaradGolgariLichLord wires Jarad, Golgari Lich Lord.
//
// Oracle text (Scryfall, verified 2026-05-04):
//
//	{B}{B}{G}{G}
//	Legendary Creature — Zombie Elf
//	2/2
//	Jarad gets +1/+1 for each creature card in your graveyard.
//	{1}{B}{G}, Sacrifice another creature: Each opponent loses life
//	  equal to the sacrificed creature's power.
//	Sacrifice a Swamp and a Forest: Return this card from your graveyard
//	  to your hand.
//
// Implementation:
//   - ETB / static: recompute Jarad's temp power/toughness from current
//     graveyard creature count. The static buff would normally come from
//     the layers system, but the per-card path lets us refresh on every
//     ETB. emitPartial flags that the buff isn't continuously updated as
//     creatures die mid-turn (next ETB / next eval pass refreshes).
//   - Activated drain: each opponent loses life equal to the power of the
//     creature sacrificed as the cost (the parsed effect takes 1).
//   - The return from the graveyard is run by the tournament turn driver.
func registerJaradGolgariLichLord(r *Registry) {
	r.OnETB("Jarad, Golgari Lich Lord", jaradGolgariLichLordETB)
	r.OnActivated("Jarad, Golgari Lich Lord", jaradGolgariLichLordDrain)
	r.OwnsActivatedEffect("Jarad, Golgari Lich Lord", 1)
}

func jaradGolgariLichLordETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "jarad_golgari_lich_lord_etb_yard_buff"
	if gs == nil || perm == nil {
		return
	}
	seat := gs.Seats[perm.Controller]
	if seat == nil {
		return
	}
	count := 0
	for _, c := range seat.Graveyard {
		if c == nil {
			continue
		}
		if cardHasType(c, "creature") {
			count++
		}
	}
	// Static buff: each refresh RESTATES the total rather than adding to
	// it, so a second ETB (flicker) must not stack a second copy.
	setStaticPT(gs, perm, count, count)
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":             perm.Controller,
		"creatures_in_yard": count,
	})
	emitPartial(gs, slug, perm.Card.DisplayName(),
		"static_buff_not_continuously_layered_only_refreshed_on_etb")
}

func jaradGolgariLichLordDrain(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	if gs == nil || src == nil || abilityIdx != 1 {
		return
	}
	power, _ := ctx["sacrificed_power"].(int)
	if power <= 0 {
		return
	}
	for _, o := range gs.LivingOpponents(src.Controller) {
		gameengine.LoseLife(gs, o, power, src.Card.DisplayName())
	}
	emit(gs, "jarad_golgari_lich_lord_drain", src.Card.DisplayName(), map[string]interface{}{"seat": src.Controller, "power": power})
	_ = gs.CheckEnd()
}
