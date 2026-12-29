package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// prior_action_tail.go — "At the beginning of your upkeep, sacrifice a
// creature other than this one. If you can't, it deals 7 damage to you"
// (Lord of the Pit), "Whenever you cast a spell, sacrifice a creature. If
// you can't, sacrifice this artifact" (Eldrazi Monument), "Each player
// sacrifices a creature. If the player can't, sacrifice this creature"
// (Woebringer Demon), Ravenous Demon, Rust Elemental, Skullknocker Ogre,
// Patient Naturalist, Cocoon ...
//
// The exporter writes the "if you do / don't / can't" sentence as its own
// if_intervening_tail static after the ability, with a prev_action_response
// condition. continuationEffects now reads it as a later sentence of that
// ability, and this resolver decides it from the did_prior_action channel
// (prior_action_r179.go): the body runs when the action happened ("if
// you do") or did not ("if you can't / don't"). An action whose outcome
// the engine cannot determine is Unknown and the body does not run (fail
// closed), as for every other "if you do" gate.

const priorActionTailKind = "prior_action_tail"

func resolvePriorActionTail(gs *GameState, src *Permanent, e *gameast.ModificationEffect) {
	if gs == nil || e == nil || len(e.Args) < 2 {
		return
	}
	affirm, _ := e.Args[0].(bool)
	body, _ := e.Args[1].(string)
	outcome := priorActionOutcome(gs)
	run := outcome != PriorActionUnknown && (outcome == PriorActionSucceeded) == affirm
	resolved := false
	if run && body != "" {
		resolved = resolveResidualByText(gs, src, body)
	}
	gs.LogEvent(Event{
		Kind:   priorActionTailKind,
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Details: map[string]interface{}{
			"affirm":   affirm,
			"outcome":  int(outcome),
			"ran":      run,
			"resolved": resolved,
			"body":     body,
		},
	})
}
