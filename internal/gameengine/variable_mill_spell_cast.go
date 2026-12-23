package gameengine

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine/per_card/specs"
)

func variableMillFlashbackCost(card *Card) string {
	if card == nil {
		return ""
	}
	return specs.VariablePlayerMillFlashback(card.DisplayName())
}

// The parsed spell can leave the target in residual text. Announce it
// before paying, so both the hand and graveyard paths use the same target.
func planRequiredPlayerSpellTargets(gs *GameState, seat int, card *Card, targets []Target) ([]Target, error) {
	if variableMillFlashbackCost(card) == "" {
		return targets, nil
	}
	filter := gameast.Filter{Base: "player", Targeted: true}
	if targets == nil {
		source := &Permanent{Card: card, Controller: seat, Owner: card.Owner}
		targets = AnnounceTargets(gs, source, seat, filter)
	}
	if len(targets) != 1 || !targetInLegalSet(targets[0], legalSinglePlayerTargets(gs, filter, seat)) {
		return nil, &CastError{Reason: "no_legal_player_spell_target"}
	}
	return targets, nil
}

// Plan the variable flashback cost on a copy of the pool so the colored
// requirement and X are paid together.
func planVariableFlashbackMana(gs *GameState, seatIdx int, card *Card, baseCost int) (int, int, ColoredManaPool, error) {
	seat := gs.Seats[seatIdx]
	pool := *EnsureTypedPool(seat)
	manaCost := variableMillFlashbackCost(card)
	baseCost = max(1, baseCost)
	mods := ScanCostModifiersWithContext(gs, card, seatIdx, CastContext{FromGraveyard: true})
	mods = append(mods, selfSpellCostReductionMods(gs, card, seatIdx)...)
	costForX := func(x int) int {
		return applyCostModifiersFloored(baseCost+x, mods, 1)
	}
	if _, ok := printedManaPayment(pool, manaCost, costForX(0), "noncreature"); !ok {
		return 0, 0, ColoredManaPool{}, &CastError{Reason: "insufficient_flashback_mana"}
	}

	// Reductions can make a declared X larger than the amount paid.
	low, high := 0, pool.Total()
	for _, modifier := range mods {
		if modifier.Kind == CostModReduction {
			high += max(0, modifier.Amount)
		}
	}
	for low < high {
		mid := low + (high-low+1)/2
		if _, ok := printedManaPayment(pool, manaCost, costForX(mid), "noncreature"); ok {
			low = mid
		} else {
			high = mid - 1
		}
	}
	chosenX := low
	if seat.Hat != nil {
		chosenX = max(0, min(low, seat.Hat.ChooseX(gs, seatIdx, card, low)))
	}
	cost := costForX(chosenX)
	payment, _ := printedManaPayment(pool, manaCost, cost, "noncreature")
	return chosenX, cost, payment, nil
}
