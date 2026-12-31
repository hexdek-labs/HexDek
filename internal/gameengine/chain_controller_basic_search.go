package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// chain_controller_basic_search.go — "Its controller may search their
// library for a basic land card, put it onto the battlefield [tapped], then
// shuffle" after a destroy/exile (Ghost Quarter, Assassin's Trophy, Erode,
// Cleansing Wildfire, Geomancer's Gambit, Price of Freedom, Sandworm,
// White Orchid Phantom, 70,000 Light-Years from Home, Sundering Eruption).
//
// The sentence exported as its own chain_controller_may Static, which is
// neither a continuation of an activated/triggered ability nor a
// promotable spell-body kind, so it never ran (tape r12 g1102 #966: Ghost
// Quarter destroyed Ancient Den and its controller got no land). "Its
// controller" is the controller of the object the effect just acted on,
// by last-known information. The search is free value for that player, so
// they always take it.

//
// "That player may search their library for a land card with a basic land
// type, ..." (Boseiju, Who Endures) is the same shape: that player is the
// controller of the permanent just destroyed, and the land may be any land
// with a basic land type (a Tropical Island qualifies).
var reChainControllerBasicSearch = regexp.MustCompile(`^(?:its controller|that player) may search their library for (a basic land card|a land card with a basic land type), (?:reveal it, )?put (?:it|that card) (onto the battlefield tapped|onto the battlefield|into their hand), then shuffle$`)

// chainControllerBasicSearchArgs reports whether a chain_controller_may
// modification is the basic-land search shape.
func chainControllerBasicSearchArgs(kind string, args []interface{}) bool {
	if kind != "chain_controller_may" || len(args) == 0 {
		return false
	}
	s, _ := args[0].(string)
	return reChainControllerBasicSearch.MatchString(strings.ToLower(strings.TrimSpace(s)))
}

func resolveChainControllerBasicSearch(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	if len(e.Args) == 0 {
		return false
	}
	s, _ := e.Args[0].(string)
	m := reChainControllerBasicSearch.FindStringSubmatch(strings.ToLower(strings.TrimSpace(s)))
	if m == nil {
		return false
	}
	seat, ok := chainReferentController(gs)
	if !ok || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil || gs.Seats[seat].Lost {
		return false
	}
	dest := "battlefield"
	query := gameast.Filter{Base: "basic_land", Quantifier: "one"}
	if m[1] == "a land card with a basic land type" {
		query = gameast.Filter{Base: "land_with_basic_type", Quantifier: "one"}
	}
	switch m[2] {
	case "onto the battlefield tapped":
		dest = "battlefield_tapped"
	case "into their hand":
		dest = "hand"
	}
	ResolveTutorGeneric(gs, seat, &gameast.Tutor{
		Query:        query,
		Destination:  dest,
		Count:        *gameast.NumInt(1),
		ShuffleAfter: true,
	})
	return true
}

// resolveChainControllerBasicSearchText runs the search from a residual
// sentence's text (a continuation the parser left unstructured).
func resolveChainControllerBasicSearchText(gs *GameState, src *Permanent, raw string) bool {
	if !reChainControllerBasicSearch.MatchString(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")) {
		return false
	}
	return resolveChainControllerBasicSearch(gs, src, &gameast.ModificationEffect{ModKind: "chain_controller_may",
		Args: []interface{}{strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")}})
}
