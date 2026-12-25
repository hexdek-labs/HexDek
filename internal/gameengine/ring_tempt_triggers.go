package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// ring_tempt_triggers.go — "Whenever the Ring tempts you, ..." (Nazgûl,
// Gandalf, Friend of the Shire; Galadriel of Lothlórien; Faramir, Field
// Commander; Aragorn, Company Leader; Sauron, the Dark Lord; Sméagol,
// Helpful Guide).
//
// TheRingTemptsYou fired only the per_card "ring_tempt" hook; no code
// pushed the AST triggers on the ring_tempts_you event, so they never
// happened (tape r4 g306: the Ring tempted its Nazgûl player at least
// seven times and no Wraith ever got a counter).

// fireRingTemptASTTriggers pushes the "whenever the Ring tempts you"
// triggers of the permanents seat controls.
func fireRingTemptASTTriggers(gs *GameState, seat int) {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	for _, p := range append([]*Permanent(nil), gs.Seats[seat].Battlefield...) {
		if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut || p.Controller != seat {
			continue
		}
		if gs.HasLostAllAbilities(p) || PerCardOwnsTrigger(p.Card.DisplayName(), "ring_tempt") {
			continue
		}
		for _, ab := range p.Card.AST.Abilities {
			t, ok := ab.(*gameast.Triggered)
			if !ok || t.Effect == nil || !EventEquals(t.Trigger.Event, "ring_tempt") {
				continue
			}
			PushTriggeredAbilityNode(gs, p, t)
		}
	}
}
