package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// residual_that_player_step.go — the effect half of "at the beginning of
// each player's <step>, <effect on that player>" triggers whose text the
// exporter could not type (Citadel of Pain, Karma, Fevered Visions, Black
// Vise, Ancient Runes, ...). astload/trigger_tail_fragment.go hands their
// effect text to the residual resolver; this file resolves the shapes
// that act on "that player" (the event's player, which the phase
// dispatcher records as the active player):
//
//	~ deals N damage to that player / to them
//	~ deals X damage to that player, where X is <count>
//	~ deals damage to that player equal to <count>
//	that player [may] draws N [additional] card(s)
//	that player / they lose(s) N life [and you gain N life]
//	that player discards their hand
//
// <count> is read for that player: "they control" / "their hand" count
// that player's objects, plus "N minus <count>" / "<count> minus N"
// (floored at 0). Anything else — "unless" riders, unknown counts — stays
// unmatched, and the effect stays inert and visible on the census.

var (
	tpsSubject = `(?:~|this (?:artifact|enchantment|creature|aura|land|permanent))`
	tpsDamageN = regexp.MustCompile(`^` + tpsSubject +
		` deals (\d+|x) damage to (?:that player|them)(?:, where x is (.+?))?\.?$`)
	tpsDamageEqual = regexp.MustCompile(`^` + tpsSubject +
		` deals damage to (?:that player|them) equal to (.+?)\.?$`)
	tpsDraw = regexp.MustCompile(`^(?:that player|they) (?:may )?draws? ` + ldNum +
		` (?:additional )?cards?\.?$`)
	tpsLose = regexp.MustCompile(`^(?:that player|they) loses? ` + ldNum +
		` life(?: and you gain ` + ldNum + ` life)?\.?$`)
	tpsDiscardHand = regexp.MustCompile(`^that player discards their hand\.?$`)

	tpsMinusLead  = regexp.MustCompile(`^(\d+) minus (.+)$`)
	tpsMinusTrail = regexp.MustCompile(`^(.+) minus (\d+)$`)
)

func resolveThatPlayerStepResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || src == nil {
		return false
	}
	low := strings.ToLower(strings.TrimSpace(raw))
	if !strings.Contains(low, "that player") && !strings.Contains(low, "them") &&
		!strings.HasPrefix(low, "they ") {
		return false
	}
	seat, ok := thatPlayerEventSeat(gs)
	if !ok {
		return false
	}
	name := sourceName(src)
	switch {
	case tpsDamageN.MatchString(low):
		m := tpsDamageN.FindStringSubmatch(low)
		n := 0
		if m[1] == "x" {
			if m[2] == "" {
				return false
			}
			c, ok := thatPlayerCount(gs, src, seat, m[2])
			if !ok {
				return false
			}
			n = c
		} else {
			n, _ = strconv.Atoi(m[1])
		}
		if n > 0 {
			DealDamage(gs, seat, n, name)
		}
		return true
	case tpsDamageEqual.MatchString(low):
		m := tpsDamageEqual.FindStringSubmatch(low)
		n, ok := thatPlayerCount(gs, src, seat, m[1])
		if !ok {
			return false
		}
		if n > 0 {
			DealDamage(gs, seat, n, name)
		}
		return true
	case tpsDraw.MatchString(low):
		n, ok := ldCount(tpsDraw.FindStringSubmatch(low)[1])
		if !ok {
			return false
		}
		ldDrawN(gs, seat, n)
		return true
	case tpsLose.MatchString(low):
		m := tpsLose.FindStringSubmatch(low)
		n, ok := ldCount(m[1])
		if !ok {
			return false
		}
		g := 0
		if m[2] != "" {
			if g, ok = ldCount(m[2]); !ok {
				return false
			}
		}
		if n > 0 {
			LoseLife(gs, seat, n, name)
		}
		if g > 0 {
			GainLife(gs, src.Controller, g, name)
		}
		return true
	case tpsDiscardHand.MatchString(low):
		s := gs.Seats[seat]
		for len(s.Hand) > 0 {
			DiscardCard(gs, s.Hand[len(s.Hand)-1], seat)
		}
		return true
	}
	return false
}

// thatPlayerCount evaluates a count phrase written from that player's side
// ("the number of untapped lands they control", "3 minus the number of
// cards in their hand") for seat.
func thatPlayerCount(gs *GameState, src *Permanent, seat int, phrase string) (int, bool) {
	p := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(phrase), "."))
	if m := tpsMinusLead.FindStringSubmatch(p); m != nil {
		k, _ := strconv.Atoi(m[1])
		c, ok := thatPlayerCount(gs, src, seat, m[2])
		if !ok {
			return 0, false
		}
		return max(k-c, 0), true
	}
	if m := tpsMinusTrail.FindStringSubmatch(p); m != nil {
		k, _ := strconv.Atoi(m[2])
		c, ok := thatPlayerCount(gs, src, seat, m[1])
		if !ok {
			return 0, false
		}
		return max(c-k, 0), true
	}
	// Rewrite to the controller's point of view and count with seat as
	// the controller. A phrase that doesn't name that player's objects is
	// not this resolver's to read.
	r := strings.NewReplacer(
		"that player controls", "you control",
		"they control", "you control",
		"their hand", "your hand",
		"that player's hand", "your hand",
		"their graveyard", "your graveyard",
		"their library", "your library",
	)
	q := r.Replace(p)
	if q == p {
		return 0, false
	}
	view := *src
	view.Controller = seat
	if n, ok := evalCountPhrase(gs, &view, q); ok {
		return n, true
	}
	return 0, false
}
