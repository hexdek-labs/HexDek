package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// graveyard_enter_triggers.go — triggered abilities that work from a
// graveyard because they return the card itself from there:
//
//	Bloodghast           "Landfall — Whenever a land you control enters,
//	                      you may return this card from your graveyard to
//	                      the battlefield."
//	Zombie Infestation's kin, Lotleth Giant's kin: "Whenever a Swamp / an
//	artifact / a nontoken Snake you control enters, you may return this
//	card from your graveyard to your hand."
//
// An ability that says "return this card from your graveyard" can only do
// anything while the card is in a graveyard, so it functions there (CR
// 113.6m). The enter observers walked battlefields only, so these
// never triggered. They are matched exactly like a battlefield observer's
// (landfall, or the raw subject) with the card's owner as its controller.

func fireGraveyardEnterTriggers(gs *GameState, entering *Permanent) {
	if gs == nil || entering == nil || entering.Card == nil {
		return
	}
	for _, seatIdx := range APNAPOrder(gs) {
		seat := gs.Seats[seatIdx]
		if seat == nil || seat.Lost || len(seat.Graveyard) == 0 {
			continue
		}
		gy := append([]*Card(nil), seat.Graveyard...)
		for _, c := range gy {
			if c == nil || c.AST == nil {
				continue
			}
			for _, ab := range c.AST.Abilities {
				trig, landfall := observerTriggeredFromAbility(ab)
				if trig == nil || trig.Effect == nil ||
					!strings.Contains(strings.ToLower(trig.Raw), "return this card from your graveyard") {
					continue
				}
				src := &Permanent{Card: c, Controller: seatIdx, Owner: c.Owner, Flags: map[string]int{}, Counters: map[string]int{}}
				if landfall {
					if !(entering.IsLand() && entering.Controller == seatIdx) {
						continue
					}
				} else {
					if !isObserverETBEvent(trig) || trig.Trigger.Actor != nil {
						continue
					}
					if !graveyardObserverETBMatches(trig, src, entering) {
						continue
					}
				}
				gs.LogEvent(Event{
					Kind: "trigger_fires", Seat: seatIdx, Source: c.DisplayName(),
					Details: map[string]interface{}{
						"event":    "graveyard_enter_observer",
						"entering": entering.Card.DisplayName(),
						"rule":     "603.6a",
					},
				})
				withTriggerEventObject(gs, entering, func() {
					PushTriggeredAbilityNode(gs, src, trig)
				})
				if gs.CheckEnd() {
					return
				}
			}
		}
	}
}

// graveyardObserverETBMatches is observerETBMatchesBySubject for a card in
// a graveyard: the same subject reading of the raw text, without the guard
// that keeps "this card from your graveyard" abilities off the battlefield.
func graveyardObserverETBMatches(trig *gameast.Triggered, src, entering *Permanent) bool {
	spec := etbSubjectFromRaw(trig.Raw, src.Card.DisplayName())
	if spec.kind != etbSubjObserver || !spec.controllerOK(src, entering) {
		return false
	}
	m, ok := spec.matches(entering)
	return ok && m
}
