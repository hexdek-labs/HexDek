package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// land_play_zones.go — "You may play lands from your graveyard." (Crucible
// of Worlds, Ramunap Excavator, Icetill Explorer, ...) and "You may play
// lands [and cast spells] from the top of your library." (Courser of
// Kruphix, Oracle of Mul Daya, Augur of Autumn, Bolas's Citadel, Future
// Sight, ...). A land played this way is the turn's land play (CR 305.2,
// 305.1). The land-play action only took lands from the hand.

var reLandPlayZone = regexp.MustCompile(`^you may play lands(?: and cast [a-z ,]*?spells)? from (your graveyard|the top of your library)$`)

// LandPlayZonePermission reports whether a permanent seat controls lets it
// play lands from zone ("graveyard" or "library").
func LandPlayZonePermission(gs *GameState, seatIdx int, zone string) bool {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return false
	}
	want := "your graveyard"
	if zone == "library" {
		want = "the top of your library"
	}
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p == nil || p.Card == nil || p.Card.AST == nil || IsFaceDown(p) || gs.HasLostAllAbilities(p) {
			continue
		}
		for _, ab := range p.Card.AST.Abilities {
			st, ok := ab.(*gameast.Static)
			if !ok || st.Condition != nil || !strings.Contains(st.Raw, "play lands") {
				continue
			}
			m := reLandPlayZone.FindStringSubmatch(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(st.Raw)), "."))
			if m != nil && m[1] == want {
				return true
			}
		}
	}
	return false
}

// LandPlayableFromZone reports whether card, in seatIdx's graveyard or on
// top of its library, may be played as a land under such a permission.
func LandPlayableFromZone(gs *GameState, seatIdx int, card *Card, zone string) bool {
	if gs == nil || card == nil || !cardHasType(card, "land") || !LandPlayZonePermission(gs, seatIdx, zone) {
		return false
	}
	seat := gs.Seats[seatIdx]
	switch zone {
	case "graveyard":
		return cardInGraveyard(seat, card)
	case "library":
		return len(seat.Library) > 0 && seat.Library[0] == card
	}
	return false
}
