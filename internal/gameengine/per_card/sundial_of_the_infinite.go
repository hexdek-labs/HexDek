package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerSundialOfTheInfinite wires up Sundial of the Infinite.
//
// Oracle text:
//
//	{1}, {T}: End the turn. Activate only during your turn.
//
// Niche but powerful: ends the turn immediately after main phase,
// sidestepping end-of-turn triggers (for better AND worse). Iconic
// interactions:
//
//   - Final Fortune / Last Chance: "Take an extra turn. At the
//     beginning of that turn's end step, you lose the game." —
//     Sundial cuts the end step, skipping the lose trigger.
//   - Nexus of Fate / Beacon of Tomorrows: stop opponents' end-of-
//     turn effects from firing during the extra-turn window.
//   - Tergrid 3-land line: Sundial skips sacrifice-at-end triggers.
//
// Batch #2 scope:
//   - OnActivated(0, ...): set gs.Flags["turn_ending_now"] = 1 and
//     clear pending delayed triggers for the current turn. The phase
//     loop (phases.go) consumes the flag and short-circuits to the
//     cleanup step.
//
// We can't directly fast-forward the phase loop from here — phases.go
// controls that — but setting the flag gives the phase loop a hook.
// Downstream work in phases.go will implement the actual short-circuit.
// For tests, we log per_card_handler and the flag so callers can
// observe the activation.
func registerSundialOfTheInfinite(r *Registry) {
	r.OnActivated("Sundial of the Infinite", sundialActivate)
	// The handler runs the whole "end the turn" (via gameengine.EndTheTurn).
	r.OwnsActivatedEffect("Sundial of the Infinite")
}

func sundialActivate(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "sundial_end_turn"
	if gs == nil || src == nil || src.Card == nil {
		return
	}
	// #1140 — the live dispatcher pays {1},{T} before this hook; the old
	// "if src.Tapped { return }" made every real activation a silent
	// no-op (only the unhandled AST end_the_turn node ran: a parser gap).
	if src.Tapped && !dispatcherHandledActivationCosts(src, abilityIdx) {
		return
	}
	src.Tapped = true
	seat := src.Controller

	// "Activate only during your turn" — CR restriction on Sundial.
	if gs.Active != seat {
		emitFail(gs, slug, src.Card.DisplayName(), "not_your_turn", map[string]interface{}{
			"active_seat":     gs.Active,
			"controller_seat": seat,
		})
		return
	}
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["sundial_end_turn_seat_"+intToStr(seat)] = 1
	gameengine.EndTheTurn(gs, seat, src)
	emit(gs, slug, src.Card.DisplayName(), map[string]interface{}{
		"seat": seat,
	})
}
