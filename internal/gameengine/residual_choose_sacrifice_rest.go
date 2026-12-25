package gameengine

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// residual_choose_sacrifice_rest.go — "Each player chooses a creature or
// planeswalker they control, then sacrifices the rest." (Single Combat;
// tape r7 g606 #2047-2054: parsed_effect_residual, nobody sacrificed
// anything though S3 had several creatures.)
//
// The exporter writes "each_player_chooses:<N>:<what> they control, then
// sacrifices the rest". Handled for <what> = creature(s) / planeswalker(s)
// / permanent(s) joined by "or": each player keeps N of those (their
// highest mana value ones) and sacrifices the others of those kinds (CR
// 701.21a: a player sacrifices only permanents they control). The choices
// are all made before anything is sacrificed.

var reResChooseSacRest = regexp.MustCompile(`^each_player_chooses:(\d+):((?:creature|creatures|planeswalker|planeswalkers|permanent|permanents)(?: or (?:creature|creatures|planeswalker|planeswalkers|permanent|permanents))*) they control, then sacrifices the rest\.?$`)

func resolveChooseSacrificeRestResidual(gs *GameState, src *Permanent, raw string) bool {
	m := reResChooseSacRest.FindStringSubmatch(strings.ToLower(strings.TrimSpace(raw)))
	if m == nil || gs == nil {
		return false
	}
	keep, err := strconv.Atoi(m[1])
	if err != nil || keep < 0 {
		return false
	}
	var kinds []string
	for _, w := range strings.Split(m[2], " or ") {
		kinds = append(kinds, strings.TrimSuffix(strings.TrimSpace(w), "s"))
	}
	matches := func(p *Permanent) bool {
		for _, k := range kinds {
			if k == "permanent" || gs.HasTypeOf(p, k) {
				return true
			}
		}
		return false
	}
	var victims []*Permanent
	for _, seat := range APNAPOrder(gs) {
		s := gs.Seats[seat]
		if s == nil || s.Lost {
			continue
		}
		var mine []*Permanent
		for _, p := range s.Battlefield {
			if p != nil && p.Card != nil && !p.PhasedOut && matches(p) {
				mine = append(mine, p)
			}
		}
		sort.SliceStable(mine, func(i, j int) bool {
			return ManaCostOf(mine[i].Card) > ManaCostOf(mine[j].Card)
		})
		if len(mine) > keep {
			victims = append(victims, mine[keep:]...)
		}
	}
	for _, v := range victims {
		SacrificePermanent(gs, v, sourceName(src))
	}
	gs.LogEvent(Event{
		Kind:    "each_player_sacrifices_rest",
		Seat:    controllerSeat(src),
		Source:  sourceName(src),
		Amount:  len(victims),
		Details: map[string]interface{}{"keep": keep, "kinds": kinds},
	})
	return true
}
