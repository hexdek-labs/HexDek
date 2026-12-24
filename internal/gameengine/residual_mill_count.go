package gameengine

import (
	"regexp"
	"strconv"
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
	`(up to one target player|any number of target players each|target player|target opponent|each opponent|each other player|each player|defending player|you)` +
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
	seat := millResolutionController(gs, src)
	var seats []int
	switch m[1] {
	case "target player", "target opponent", "up to one target player", "any number of target players each":
		// Mill is harmful: the greedy policy aims it at an opponent.
		if t := choicePlayerSeat(gs, seat, m[1], true); t >= 0 {
			seats = []int{t}
		}
	case "each opponent":
		seats = eachMillSeats(gs, seat, "opponent")
	case "each player":
		seats = eachMillSeats(gs, seat, "player")
	case "each other player":
		seats = eachMillSeats(gs, seat, "other player")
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
	counts := make(map[int]int, len(seats))
	for _, s := range seats {
		n, ok := millCountFor(gs, src, seat, s, countSpec)
		if !ok {
			return false
		}
		counts[s] = n
	}
	total := 0
	for _, result := range MillBatchBySeat(gs, seats, func(s int) int { return counts[s] }, src) {
		total += len(result.Cards)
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
func millCountFor(gs *GameState, src *Permanent, controller, milled int, spec string) (int, bool) {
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
	return millBasisCount(gs, src, controller, milled, strings.TrimSpace(basis))
}

var reMillCountersOn = regexp.MustCompile(`^the number of ([a-z+/0-9-]+) counters on (?:this [a-z]+|~|it)$`)

// millBasisCount maps a count basis to a number. "their" / "that player's"
// mean the milled player; "your" means the source's controller.
func millBasisCount(gs *GameState, src *Permanent, ctrl, milled int, basis string) (int, bool) {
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
	if src.Controller != ctrl {
		// Evaluate controller-relative counts without changing the real source.
		source := *src
		source.Controller = ctrl
		return whereXCount(gs, &source, basis)
	}
	return whereXCount(gs, src, basis)
}

// millSeatN mills n cards from seat's library through the shared grouped
// mill pipeline (mill-count replacements such as Bruvac, grouped
// cards_milled event). Returns cards milled.
func millSeatN(gs *GameState, src *Permanent, seat, n int) int {
	milled := 0
	for _, r := range MillBatch(gs, []int{seat}, n, src) {
		milled += len(r.Cards)
	}
	return milled
}

// eachPlayerMillCount matches the complete plain mill instruction. A rider
// or an unresolved count must not fall back to milling one card per seat.
var reFixedEachPlayerMill = regexp.MustCompile(`(?i)^each (player|opponent|other player) mills? (a|an|zero|one|two|three|four|five|six|seven|eight|nine|ten|\d+) cards?$`)

func millResolutionController(gs *GameState, src *Permanent) int {
	seat := controllerSeat(src)
	if item := gs.currentResolution(); src != nil && item != nil && item.Source == src && (item.Kind == "activated" || item.Kind == "triggered") {
		return item.Controller
	}
	return seat
}

func eachMillSeats(gs *GameState, controller int, scope string) []int {
	if scope == "opponent" {
		return gs.Opponents(controller)
	}
	var seats []int
	for i, s := range gs.Seats {
		if s == nil || s.Lost || s.LeftGame || (scope == "other player" && i == controller) {
			continue
		}
		seats = append(seats, i)
	}
	return seats
}

func resolveEachPlayerMillEffect(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || src == nil {
		return false
	}
	if resolveMillCountResidual(gs, src, raw) {
		return true
	}
	txt := strings.ToLower(strings.TrimRight(strings.TrimSpace(raw), "."))
	m := reFixedEachPlayerMill.FindStringSubmatch(txt)
	if m == nil {
		return false
	}
	n := 0
	switch m[2] {
	case "a", "an":
		n = 1
	case "zero":
		n = 0
	default:
		var err error
		n, err = strconv.Atoi(m[2])
		if err != nil {
			var ok bool
			n, ok = wordToInt(m[2])
			if !ok {
				return false
			}
		}
	}
	MillBatch(gs, eachMillSeats(gs, millResolutionController(gs, src), m[1]), n, src)
	return true
}
