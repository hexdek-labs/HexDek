package gameengine

import (
	"regexp"
	"strings"
)

// residual_mill_count.go — "mill N, where N comes from somewhere" (#1127).
//
// The fixed-count mill wordings already resolve ("each opponent mills three
// cards", "you may have target player mill a card"). The variable-count
// wordings reached resolveResidualByText as raw text and matched nothing,
// so the card resolved and no library moved:
//
//	target player mills half their library, rounded up      (Fleet Swallower)
//	target player mills half their library, rounded down    (Traumatize)
//	target player mills x cards, where x is this creature's toughness  (Phenax)
//	target player mills x cards, where x is the number of charge counters
//	    on this artifact                                    (Grindclock)
//	each opponent mills cards equal to the number of cards in their hand
//	                                                        (Folio of Fancies)
//	up to one target player mills cards equal to this creature's power
//	                                                        (Veteran Ice Climber)
//	defending player mills half their library, rounded up  (Terisian Mindbreaker)
//
// One count resolver feeds the mill primitive. "their" / "that player's" in
// the count refer to the player being milled, so the count is evaluated per
// milled player. Subjects that need context this matcher does not have
// ("that player" from a trigger, "enchanted player", "its controller") and
// the "mills twice that many instead" replacements are deliberately NOT
// matched: they stay visible as residual gaps rather than milling the
// wrong player.

var reMillCount = regexp.MustCompile(`^(?:you may have )?` +
	`(up to one target player|any number of target players each|target player|target opponent|each opponent|each player|defending player|you)` +
	` mills? (half (?:their|your) library, rounded (?:up|down)|x cards, where x is .+|cards equal to .+)$`)

// resolveMillCountResidual executes a variable-count mill clause. Returns
// true when the clause was recognized and resolved.
func resolveMillCountResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || src == nil {
		return false
	}
	txt := strings.ToLower(strings.TrimSpace(raw))
	txt = strings.TrimRight(txt, ".\"")
	m := reMillCount.FindStringSubmatch(txt)
	if m == nil {
		return false
	}
	seat := controllerSeat(src)
	var seats []int
	switch m[1] {
	case "target player", "target opponent", "up to one target player", "any number of target players each":
		// Mill is harmful: the greedy policy aims it at an opponent.
		if t := choicePlayerSeat(gs, seat, m[1], true); t >= 0 {
			seats = []int{t}
		}
	case "each opponent":
		seats = gs.Opponents(seat)
	case "each player":
		for i, s := range gs.Seats {
			if s != nil && !s.Lost {
				seats = append(seats, i)
			}
		}
	case "defending player":
		if d, ok := AttackerDefender(src); ok {
			seats = []int{d}
		} else if t := choicePlayerSeat(gs, seat, "target opponent", true); t >= 0 {
			seats = []int{t}
		}
	case "you":
		seats = []int{seat}
	}
	if len(seats) == 0 {
		return false
	}
	countSpec := m[2]
	// Resolve the count for every seat first: a count that cannot be
	// evaluated must leave the clause unhandled, not mill zero and claim it.
	counts := make([]int, len(seats))
	for i, s := range seats {
		n, ok := millCountFor(gs, src, s, countSpec)
		if !ok {
			return false
		}
		counts[i] = n
	}
	total := 0
	for i, s := range seats {
		total += millSeatN(gs, src, s, counts[i])
	}
	gs.LogEvent(Event{
		Kind:   "mill",
		Seat:   seat,
		Source: sourceName(src),
		Amount: total,
		Details: map[string]interface{}{
			"subject": m[1],
			"count":   countSpec,
			"rule":    "residual:mill_count",
		},
	})
	return true
}

// millCountFor evaluates the count phrase for the milled player.
func millCountFor(gs *GameState, src *Permanent, milled int, spec string) (int, bool) {
	if milled < 0 || milled >= len(gs.Seats) || gs.Seats[milled] == nil {
		return 0, false
	}
	if strings.HasPrefix(spec, "half ") {
		lib := len(gs.Seats[milled].Library)
		if strings.HasSuffix(spec, "rounded up") {
			return (lib + 1) / 2, true
		}
		return lib / 2, true
	}
	basis := ""
	switch {
	case strings.HasPrefix(spec, "x cards, where x is "):
		basis = strings.TrimPrefix(spec, "x cards, where x is ")
	case strings.HasPrefix(spec, "cards equal to "):
		basis = strings.TrimPrefix(spec, "cards equal to ")
	default:
		return 0, false
	}
	return millBasisCount(gs, src, milled, strings.TrimSpace(basis))
}

var reMillCountersOn = regexp.MustCompile(`^the number of ([a-z+/0-9-]+) counters on (?:this [a-z]+|~|it)$`)

// millBasisCount maps a count basis to a number. "their" / "that player's"
// mean the milled player; "your" means the source's controller.
func millBasisCount(gs *GameState, src *Permanent, milled int, basis string) (int, bool) {
	ctrl := controllerSeat(src)
	switch basis {
	case "this creature's power", "its power", "~'s power":
		return gs.PowerOf(src), true
	case "this creature's toughness", "its toughness", "~'s toughness":
		return gs.ToughnessOf(src), true
	case "the number of cards in their hand", "the number of cards in that player's hand":
		return len(gs.Seats[milled].Hand), true
	case "the number of cards in your hand":
		if ctrl >= 0 && ctrl < len(gs.Seats) && gs.Seats[ctrl] != nil {
			return len(gs.Seats[ctrl].Hand), true
		}
		return 0, false
	case "the number of cards in their graveyard", "the number of cards in that player's graveyard":
		return len(gs.Seats[milled].Graveyard), true
	case "the amount of life you gained this turn":
		if ctrl >= 0 && ctrl < len(gs.Seats) && gs.Seats[ctrl] != nil {
			return gs.Seats[ctrl].Turn.LifeGained, true
		}
		return 0, false
	case "your life total":
		if ctrl >= 0 && ctrl < len(gs.Seats) && gs.Seats[ctrl] != nil {
			return gs.Seats[ctrl].Life, true
		}
		return 0, false
	}
	if cm := reMillCountersOn.FindStringSubmatch(basis); cm != nil {
		return src.Counters[cm[1]], true
	}
	return whereXCount(gs, src, basis)
}

// millSeatN mills n cards from seat's library, applying the §614 mill
// doublers (Bruvac) the same way resolveMill does. Returns cards milled.
func millSeatN(gs *GameState, src *Permanent, seat, n int) int {
	if n <= 0 {
		return 0
	}
	n *= millDoubleFactor(gs, seat)
	milled := 0
	for i := 0; i < n; i++ {
		if _, ok := gs.millOne(seat); ok {
			milled++
		}
	}
	return milled
}
