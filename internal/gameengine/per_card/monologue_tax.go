package per_card

import (

	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerMonologueTax wires Monologue Tax.
//
// Oracle text (Scryfall, verified 2026-06-13):
//
//	Whenever an opponent casts their second spell each turn, you create a
//	Treasure token.
//
// Why a per-card handler: the gameast parser collapses the trigger to an
// inert `untyped_effect` node whose only arg is the mangled raw string
// "each turn, you create a treasure token" — the "opponent's second spell"
// condition is lost entirely, so the generic dispatch produces NOTHING.
// (Confirmed: every Modification node on this card is a scaffold kind and no
// prior handler referenced it.) Monologue Tax is a popular Smothering-Tithe-
// adjacent treasure/stax payoff, so leaving it inert silently neuters the
// deck's mana engine.
//
// Self-registers via init() + AddResetHook so it survives test-driven
// Reset() without touching the shared registry.go default table.
//
// Implementation (CR §603 triggered ability):
//   - Listen on "spell_cast_by_opponent". It triggers only when an
//     opponent casts their second spell this turn (nthSpellThisTurnTrigger,
//     checked at cast against every spell they cast this turn), and mints
//     one Treasure for Monologue Tax's controller.
func init() {
	registerMonologueTax(Global())
	AddResetHook(registerMonologueTax)
}

func registerMonologueTax(r *Registry) {
	// "An opponent casts their second spell each turn" is the trigger
	// condition, checked at cast against every spell they cast this turn
	// (counting this handler's own resolutions missed spells cast before
	// Monologue Tax entered and put a trigger on the stack for every spell).
	r.OnTriggerIf("Monologue Tax", "spell_cast_by_opponent", monologueTaxOnOpponentCast,
		nthSpellThisTurnTrigger(2, true, nil))
}

func monologueTaxOnOpponentCast(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "monologue_tax_second_spell_treasure"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	casterSeat, ok := ctx["caster_seat"].(int)
	if !ok || casterSeat < 0 || casterSeat >= len(gs.Seats) {
		return
	}
	// Only an opponent's spell counts.
	if casterSeat == perm.Controller {
		return
	}

	gameengine.CreateTreasureToken(gs, perm.Controller)

	spellName, _ := ctx["spell_name"].(string)
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":        perm.Controller,
		"opponent":    casterSeat,
		"spell_name":  spellName,
		"token":       "Treasure",
		"second_cast": true,
	})
}
