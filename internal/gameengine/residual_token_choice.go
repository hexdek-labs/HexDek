package gameengine

import (
	"regexp"
	"strings"
)

// residual_token_choice.go — "create your choice of a Blood token, a Clue
// token, or a Food token" (Transmutation Font). The text reached the
// residual resolver unmatched, so the ability made nothing (#1399).
//
// The choice is the predefined token you control the fewest of (Transmutation
// Font's second ability wants three artifact tokens with different names),
// ties broken by printed order.

var (
	reTokenChoice     = regexp.MustCompile(`^create your choice of (.+)$`)
	reTokenChoiceItem = regexp.MustCompile(`^(?:or )?an? (blood|clue|food|treasure|gold|map|powerstone) token$`)
)

// makePredefinedToken creates the named predefined token, reporting
// whether the name is one it knows.
func makePredefinedToken(gs *GameState, seat int, name string) bool {
	switch name {
	case "blood":
		CreateBloodToken(gs, seat)
	case "clue":
		CreateClueToken(gs, seat)
	case "food":
		CreateFoodToken(gs, seat)
	case "treasure":
		CreateTreasureToken(gs, seat)
	default:
		return false
	}
	return true
}

var predefinedTokenNames = map[string]bool{"blood": true, "clue": true, "food": true, "treasure": true}

func resolveTokenChoiceResidual(gs *GameState, src *Permanent, raw string) bool {
	m := reTokenChoice.FindStringSubmatch(strings.TrimRight(strings.ToLower(strings.TrimSpace(raw)), "."))
	if m == nil || src == nil {
		return false
	}
	var options []string
	for _, part := range strings.Split(m[1], ",") {
		im := reTokenChoiceItem.FindStringSubmatch(strings.TrimSpace(part))
		if im == nil {
			return false
		}
		if !predefinedTokenNames[im[1]] {
			return false
		}
		options = append(options, im[1])
	}
	if len(options) < 2 {
		return false
	}
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	count := func(name string) int {
		n := 0
		for _, p := range gs.Seats[seat].Battlefield {
			if p != nil && p.Card != nil && p.IsToken() && cardHasSubtype(p.Card, name) {
				n++
			}
		}
		return n
	}
	pick := options[0]
	for _, o := range options[1:] {
		if count(o) < count(pick) {
			pick = o
		}
	}
	makePredefinedToken(gs, seat, pick)
	gs.LogEvent(Event{
		Kind:    "token_choice",
		Seat:    seat,
		Source:  sourceName(src),
		Details: map[string]interface{}{"choice": pick, "options": options},
	})
	return true
}
