package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// residual_library_search.go — "Search your library for up to two Forest
// cards, put them onto the battlefield, then shuffle" (Skyshroud Claim)
// and its kin, exported as parsed_effect_residual text that nothing
// matched: the spell resolved doing nothing.
//
// The shape is a count, a card kind from a fixed list, and one
// destination. Anything else (a second destination, "different names", an
// X, "attach it") is left alone.

var reResidualLibrarySearch = regexp.MustCompile(`^search your library for (a|an|one|two|three|four|up to one|up to two|up to three|up to four|any number of) (basic land|land|basic forest|basic plains|basic island|basic swamp|basic mountain|forest|plains|island|swamp|mountain|creature|artifact|enchantment|planeswalker|instant|sorcery) cards?, (?:reveal (?:it|them|those cards|that card), )?put (?:it|them|that card|those cards) (onto the battlefield tapped|onto the battlefield|into your hand), then shuffle$`)

var residualSearchCounts = map[string]int{"a": 1, "an": 1, "one": 1, "two": 2, "three": 3, "four": 4}

func resolveResidualLibrarySearch(gs *GameState, src *Permanent, raw string) bool {
	m := reResidualLibrarySearch.FindStringSubmatch(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), "."))
	if m == nil || gs == nil {
		return false
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	q := gameast.Filter{Quantifier: "one"}
	n := 1
	switch {
	case m[1] == "any number of":
		q.Quantifier, n = "all", 0
	case strings.HasPrefix(m[1], "up to "):
		n = residualSearchCounts[strings.TrimPrefix(m[1], "up to ")]
		q.Quantifier = "up_to_" + strings.TrimPrefix(m[1], "up to ")
	default:
		n = residualSearchCounts[m[1]]
	}
	switch kind := m[2]; kind {
	case "basic land":
		q.Base = "basic_land"
	default:
		q.Base = kind // "basic forest" reads both words as types
	}
	dest := "battlefield"
	switch m[3] {
	case "onto the battlefield tapped":
		dest = "battlefield_tapped"
	case "into your hand":
		dest = "hand"
	}
	t := &gameast.Tutor{Query: q, Destination: dest, ShuffleAfter: true}
	if n > 0 {
		t.Count = *gameast.NumInt(n)
	}
	ResolveTutorGeneric(gs, seat, t)
	return true
}
