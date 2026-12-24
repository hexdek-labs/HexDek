package gameengine

import "slices"

// MillResult contains the cards milled by one player during an instruction.
type MillResult struct {
	Seat      int
	Cards     []*Card
	Graveyard []*Card // Subset whose final destination was the graveyard.
}

// MillBatch resolves a single mill instruction for the affected seats.
// Separate instructions use separate calls, even when one spell contains
// both instructions. A "cards_milled" trigger event carries []MillResult in
// ctx["results"] after all selected players have milled.
func MillBatch(gs *GameState, seats []int, count int, src *Permanent) []MillResult {
	if count <= 0 {
		return nil
	}
	return millBatchBySeat(gs, seats, func(int) int { return count }, src)
}

// MillBatchBySeat resolves one grouped instruction with a separate count for each player.
func MillBatchBySeat(gs *GameState, seats []int, countForSeat func(int) int, src *Permanent) []MillResult {
	return millBatchBySeat(gs, seats, countForSeat, src)
}

func millBatchBySeat(gs *GameState, seats []int, countForSeat func(int) int, src *Permanent) []MillResult {
	if gs == nil || len(seats) == 0 {
		return nil
	}
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))

	// Finish replacement choices in turn order before any card moves.
	type millPlan struct {
		seat, count int
		cards       []*Card
	}
	var plans []millPlan
	for _, seat := range APNAPOrder(gs) {
		if !slices.Contains(seats, seat) {
			continue
		}
		count := countForSeat(seat)
		if count <= 0 {
			continue
		}
		ev := fireMillCountEvent(gs, seat, count, src)
		if !ev.Cancelled {
			plans = append(plans, millPlan{seat: seat, count: ev.Count()})
		}
	}
	// Select each player's top cards before any of the grouped zone moves.
	for i := range plans {
		library := gs.Seats[plans[i].seat].Library
		plans[i].cards = slices.Clone(library[:min(len(library), plans[i].count)])
	}

	results := make([]MillResult, 0, len(plans))
	var milledSeats []int
	var cardsBySeat [][]string
	total, nonland := 0, 0
	for _, plan := range plans {
		result := MillResult{Seat: plan.seat}
		seat := gs.Seats[plan.seat]
		var names []string
		for _, card := range plan.cards {
			if card == nil || !slices.Contains(seat.Library, card) {
				continue
			}
			dest := moveCard(gs, card, plan.seat, "library", "graveyard", "mill", true, nil).FinalZone
			switch dest {
			case "", "library", "library_top", "library_bottom":
				continue
			}
			seat.Turn.Milled++
			result.Cards = append(result.Cards, card)
			if dest == "graveyard" {
				result.Graveyard = append(result.Graveyard, card)
			}
			names = append(names, card.DisplayName())
			if !CardHasTypeExact(card, "land") {
				nonland++
			}
		}
		results = append(results, result)
		if len(names) != 0 {
			milledSeats = append(milledSeats, plan.seat)
			cardsBySeat = append(cardsBySeat, names)
			total += len(names)
		}
	}
	if total == 0 {
		return results
	}

	gs.LogEvent(Event{
		Kind:   "mill_batch",
		Seat:   millResolutionController(gs, src),
		Target: -1,
		Source: sourceName(src),
		Amount: total,
		Details: map[string]interface{}{
			"seats":         milledSeats,
			"cards_by_seat": cardsBySeat,
			"nonland_count": nonland,
		},
	})
	FireCardTrigger(gs, "cards_milled", map[string]interface{}{
		"results":       results,
		"total":         total,
		"nonland_count": nonland,
		"source_perm":   src,
	})
	FireNonlandMillASTTriggers(gs, nonland)
	return results
}
