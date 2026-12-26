package gameengine

import (
	"regexp"
	"strings"
)

// reveal_land_pick.go — two "reveal the top N" follow-ups that did
// nothing:
//
//	"You may put a land card from among them into your hand / onto the
//	battlefield tapped [. If you don't, put a +1/+1 counter on this
//	creature]" (Satyr Wayfinder, Town Greeter, Six, Elvish Rejuvenator,
//	Shigeki, Ainok Wayfarer, Ostrich-Horse, ...): a fetch_land_tail
//	Static that was not a continuation of the ability before it, so no
//	land was taken and the "put the rest into your graveyard" after it
//	milled one card instead of the rest.
//
//	"Put all land cards revealed this way into your hand and the rest
//	into your graveyard" (Mulch + the creature / artifact versions): an
//	unmatched parsed_effect_residual.
//
// Both read the top N cards the preceding reveal saw (gs.lastRevealTop).

const revealLandPickKind = "reveal_land_pick"

var reRevealLandPick = regexp.MustCompile(`^you may put a land card from among them (into your hand|onto the battlefield tapped)(?:\. if you don't, put a \+1/\+1 counter on this creature)?$`)

var reRevealAllTypeToHand = regexp.MustCompile(`^put all (land|creature|artifact) cards revealed this way into your hand and the rest into your graveyard$`)

// revealLandPickRaw reports whether a fetch_land_tail Static's text is a
// shape resolveRevealLandPick handles.
func revealLandPickRaw(raw string) bool {
	return reRevealLandPick.MatchString(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), "."))
}

func resolveRevealLandPick(gs *GameState, src *Permanent, raw string) bool {
	low := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	m := reRevealLandPick.FindStringSubmatch(low)
	if m == nil || gs == nil || gs.lastRevealTop <= 0 {
		return false
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	n := gs.lastRevealTop
	gs.lastRevealTop = 0
	lib := gs.Seats[seat].Library
	if n > len(lib) {
		n = len(lib)
	}
	var land *Card
	for _, c := range lib[:n] {
		if c != nil && cardHasType(c, "land") {
			land = c
			break
		}
	}
	rest := n
	switch {
	case land != nil && m[1] == "into your hand":
		MoveCard(gs, land, seat, "library", "hand", "reveal_land_pick")
		rest--
	case land != nil:
		removeFromZone(gs.Seats[seat], land, ZoneLibrary)
		placeTutoredCard(gs, seat, land, "battlefield_tapped")
		rest--
	case strings.Contains(low, "if you don't, put a +1/+1 counter on this creature") && src != nil && permanentOnBattlefield(gs, src):
		PutCountersTriggered(gs, src, "+1/+1", 1, src)
	}
	gs.revealRest = rest
	gs.LogEvent(Event{Kind: "reveal_pick", Seat: seat, Source: sourceName(src),
		Details: map[string]interface{}{"revealed": n, "picked": land != nil}})
	return true
}

func resolveRevealAllTypeToHand(gs *GameState, src *Permanent, raw string) bool {
	m := reRevealAllTypeToHand.FindStringSubmatch(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), "."))
	if m == nil || gs == nil || gs.lastRevealTop <= 0 {
		return false
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	n := gs.lastRevealTop
	gs.lastRevealTop = 0
	lib := gs.Seats[seat].Library
	if n > len(lib) {
		n = len(lib)
	}
	top := append([]*Card(nil), lib[:n]...)
	for _, c := range top {
		if c == nil {
			continue
		}
		if cardHasType(c, m[1]) {
			MoveCard(gs, c, seat, "library", "hand", "reveal_all_to_hand")
		} else {
			MoveCard(gs, c, seat, "library", "graveyard", "reveal_rest_graveyard")
		}
	}
	return true
}
