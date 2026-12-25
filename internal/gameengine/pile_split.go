package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// pile_split.go — "Fact or Fiction" piles.
//
//	Fact or Fiction / Sphinx of Uthuun / Unesh:
//	  Reveal the top N cards of your library. An opponent separates those
//	  cards into two piles. Put one pile into your hand and the other into
//	  your graveyard.
//	Steam Augury / Intrude on the Mind / Epiphany at the Drownyard:
//	  Reveal the top N cards of your library and separate them into two
//	  piles. An opponent chooses one of those piles. Put that pile into your
//	  hand and the other into your graveyard.
//
// The export splits these into Reveal (which only logged), a marker
// (opp_separates_piles, or opp_choose["pile"]) and
// pile_split_distribution["hand_vs_graveyard"]. The last two had no case,
// so the spells did nothing beyond two parser_gap events (tape r4 g304
// #669-676). resolveReveal now remembers how many library cards it
// revealed; the marker records who splits; the distribution splits the
// revealed cards and moves them.
//
// Splitting is a two-player min/max over card value (a nonland card is
// worth 2, a land 1): whoever separates the piles makes the split the
// other side's best answer to is as bad for them as possible, and the
// chooser takes the better pile for themselves.

const (
	pileModeOpponentSplits  = 1 // the opponent separates; the controller chooses
	pileModeOpponentChooses = 2 // the controller separates; the opponent chooses
)

func pileCardValue(c *Card) int {
	if c == nil {
		return 0
	}
	if cardHasType(c, "land") {
		return 1
	}
	return 2
}

// splitRevealedPiles splits cards into the pile that goes to hand and the
// pile that goes to the graveyard.
func splitRevealedPiles(cards []*Card, mode int) (hand, gy []*Card) {
	n := len(cards)
	if n == 0 {
		return nil, nil
	}
	if n > 12 {
		n = 12 // 4096 partitions at most; the rest join the graveyard pile
	}
	bestMask, bestScore := -1, 0
	for mask := 0; mask < 1<<n; mask++ {
		a, b := 0, 0
		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				a += pileCardValue(cards[i])
			} else {
				b += pileCardValue(cards[i])
			}
		}
		hi, lo := a, b
		if b > a {
			hi, lo = b, a
		}
		var score int
		if mode == pileModeOpponentChooses {
			// The controller splits; the opponent hands them the worse
			// pile, so the controller maximises the smaller pile.
			score = lo
		} else {
			// The opponent splits; the controller takes the better pile,
			// so the opponent minimises the larger pile.
			score = -hi
		}
		if bestMask < 0 || score > bestScore {
			bestMask, bestScore = mask, score
		}
	}
	var a, b []*Card
	va, vb := 0, 0
	for i, c := range cards {
		if i < n && bestMask&(1<<i) != 0 {
			a = append(a, c)
			va += pileCardValue(c)
		} else {
			b = append(b, c)
			if i < n {
				vb += pileCardValue(c)
			}
		}
	}
	better, worse := a, b
	if vb > va {
		better, worse = b, a
	}
	if mode == pileModeOpponentChooses {
		return worse, better
	}
	return better, worse
}

func resolvePileSplitDistribution(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	if gs == nil || len(e.Args) == 0 {
		return false
	}
	if dist, _ := e.Args[0].(string); dist != "hand_vs_graveyard" {
		return false
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	n := gs.lastRevealTop
	mode := gs.pileMode
	gs.lastRevealTop, gs.pileMode = 0, 0
	if n <= 0 {
		return false
	}
	lib := gs.Seats[seat].Library
	if n > len(lib) {
		n = len(lib)
	}
	revealed := append([]*Card(nil), lib[:n]...)
	hand, gy := splitRevealedPiles(revealed, mode)
	for _, c := range hand {
		MoveCard(gs, c, seat, "library", "hand", "pile_split")
	}
	for _, c := range gy {
		MoveCard(gs, c, seat, "library", "graveyard", "pile_split")
	}
	gs.LogEvent(Event{
		Kind:   "pile_split",
		Seat:   seat,
		Source: sourceName(src),
		Amount: len(hand),
		Details: map[string]interface{}{
			"to_hand":      len(hand),
			"to_graveyard": len(gy),
			"mode":         mode,
		},
	})
	return true
}

// logUnhandledModification mirrors resolveModificationEffect's default
// arm for a kind claimed only in part (opp_choose: "pile" only).
func logUnhandledModification(gs *GameState, src *Permanent, e *gameast.ModificationEffect) {
	gs.LogEvent(Event{
		Kind:   "modification_effect",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Details: map[string]interface{}{
			"mod_kind": e.ModKind,
			"args":     e.Args,
		},
	})
	if src != nil {
		if src.Flags == nil {
			src.Flags = map[string]int{}
		}
		src.Flags["parser_gap"]++
	}
	gs.LogEvent(Event{
		Kind:   "parser_gap",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Details: map[string]interface{}{
			"snippet": e.ModKind,
			"reason":  "unhandled_modification_effect",
		},
	})
}
