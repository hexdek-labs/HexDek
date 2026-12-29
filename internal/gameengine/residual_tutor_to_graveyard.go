package gameengine

import (
	"regexp"

	"github.com/hexdek/hexdek/internal/gameast"
)

// residual_tutor_to_graveyard.go — "search your library for a card, put
// that card into your graveyard, then shuffle" (Entomb, Vile Entomber,
// Gravebreaker Lamia, Oriq Loremage; "a nonlegendary card": Unmarked
// Grave).
//
// The exporter leaves the sentence as parsed_effect_residual text. It is
// an ordinary tutor whose destination is the graveyard, so it runs
// through the shared tutor path (filter, Opposition Agent, the player's
// choice via TutorTargetChooser, shuffle) instead of a per-card handler.

var residualTutorToGraveyardRE = regexp.MustCompile(`^search your library for an? (nonlegendary )?card, put (?:it|that card) into your graveyard, then shuffle\.?$`)

func resolveResidualTutorToGraveyard(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || src == nil {
		return false
	}
	m := residualTutorToGraveyardRE.FindStringSubmatch(raw)
	if m == nil {
		return false
	}
	q := gameast.Filter{Base: "card", Quantifier: "one"}
	if m[1] != "" {
		q.Extra = []string{"nonlegendary"}
	}
	resolveTutor(gs, src, &gameast.Tutor{
		Query:        q,
		Destination:  "graveyard",
		Count:        gameast.NumberOrRef{IsInt: true, Int: 1},
		ShuffleAfter: true,
	})
	return true
}
