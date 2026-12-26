package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerChainerNightmareAdept wires Chainer, Nightmare Adept.
//
// Oracle text:
//
//	Discard a card: You may cast a creature spell from your graveyard
//	this turn. Activate only once each turn.
//	Whenever a nontoken creature you control enters, if you didn't cast
//	it from your hand, it gains haste until your next turn.
//
// The activated ability grants a one-cast, until-end-of-turn permission
// on the creature cards in the graveyard. Per-permanent
// haste grant on ETB is handled here.
func registerChainerNightmareAdept(r *Registry) {
	r.OnTrigger("Chainer, Nightmare Adept", "permanent_etb", chainerNightmareGrantHaste)
	r.OnActivated("Chainer, Nightmare Adept", chainerNightmareActivate)
	r.OwnsActivatedEffect("Chainer, Nightmare Adept")
}

func chainerNightmareGrantHaste(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "chainer_nightmare_haste"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	controllerSeat, _ := ctx["controller_seat"].(int)
	if controllerSeat != perm.Controller {
		return
	}
	entered, _ := ctx["perm"].(*gameengine.Permanent)
	if entered == nil || !entered.IsCreature() || entered.Card == nil {
		return
	}
	if cardHasType(entered.Card, "token") {
		return
	}
	// "If you didn't cast it from your hand" (#1318: the old read of
	// ctx["from_zone"], which permanent_etb never set, gave haste to
	// creatures cast from hand).
	source, _ := ctx["cast_from_zone"].(string)
	if source == gameengine.ZoneHand {
		return
	}
	if entered.Flags == nil {
		entered.Flags = map[string]int{}
	}
	gameengine.SetKeywordFlags(gs, entered, "haste")
	entered.SummoningSick = false
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":     perm.Controller,
		"creature": entered.Card.DisplayName(),
	})
}

func chainerNightmareActivate(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "chainer_nightmare_discard_to_cast"
	if gs == nil || src == nil {
		return
	}
	// "You may cast a creature spell from your graveyard this turn": one
	// creature card from the controller's graveyard, for its mana cost,
	// until end of turn. The discarded card (the cost) is already in the
	// graveyard and is eligible. Tape r11 #613-#621: the ability logged
	// per_card_partial and the discard bought nothing.
	seatIdx := src.Controller
	if seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return
	}
	granted := 0
	for _, c := range gs.Seats[seatIdx].Graveyard {
		if c == nil || !cardHasType(c, "creature") || gameengine.GetZoneCastGrant(gs, c) != nil {
			continue
		}
		gameengine.RegisterZoneCastGrant(gs, c, &gameengine.ZoneCastPermission{
			Zone:                 gameengine.ZoneGraveyard,
			Keyword:              "chainer_cast_creature_from_graveyard",
			ManaCost:             -1,
			RequireController:    seatIdx,
			SourceName:           src.Card.DisplayName(),
			SourceTimestamp:      src.Timestamp,
			Duration:             "until_end_of_turn",
			GrantTurn:            gs.Turn,
			OncePerTurnPerSource: true,
		})
		granted++
	}
	emit(gs, slug, src.Card.DisplayName(), map[string]interface{}{
		"seat":    seatIdx,
		"granted": granted,
	})
}
