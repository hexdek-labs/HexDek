package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerSolemnSimulacrum wires Solemn Simulacrum ("Sad Robot").
//
// Oracle text (verified via hexdek.dev/api/oracle/card/Solemn%20Simulacrum):
//
//	When this creature enters, you may search your library for a basic
//	land card, put that card onto the battlefield tapped, then shuffle.
//	When this creature dies, you may draw a card.
//
// {4} Artifact Creature — Golem 2/2. Classic ramp-into-replace.
//
// Implementation:
//   - OnETB: tutor for basic land → battlefield tapped. Reuses
//     pickFirstBasicLand + shuffleLibraryPerCard helpers.
//   - The dies draw is the parsed AST trigger ("When this creature
//     dies, you may draw a card"). An earlier would_die replacement
//     here drew as well, so the death drew twice.
//
// Hat policy on both "you may" riders: always opt in. Both clauses
// are monotone upside across every archetype the engine scores.
func registerSolemnSimulacrum(r *Registry) {
	r.OnETB("Solemn Simulacrum", solemnSimulacrumETB)
}

func solemnSimulacrumETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "solemn_simulacrum_etb"
	if gs == nil || perm == nil {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}
	s := gs.Seats[seat]
	if s == nil || s.Lost {
		return
	}

	// Tutor: first basic land in library → battlefield tapped.
	land := pickFirstBasicLand(s.Library)
	if land != nil {
		gameengine.MoveCard(gs, land, seat, "library", "battlefield_tapped", "solemn_simulacrum_search")
	}
	shuffleLibraryPerCard(gs, seat)

	// The dies draw is the parsed "when this creature dies, you may draw a
	// card" trigger. The old would_die replacement here drew as well, so
	// Solemn drew two cards on death (tape r3 g202 #970-#984).

	if land != nil {
		emit(gs, slug, "Solemn Simulacrum", map[string]interface{}{
			"seat": seat,
			"land": land.DisplayName(),
		})
	} else {
		emitFail(gs, slug, "Solemn Simulacrum", "no_basic_land_in_library", map[string]interface{}{
			"seat": seat,
		})
	}
}
