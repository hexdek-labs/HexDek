package gameengine

import "slices"

// exileInstruction counts cards exiled together from graveyards or the
// battlefield. A separate instruction uses a separate count.
type exileInstruction struct {
	count int
}

func (instruction exileInstruction) fire(gs *GameState) {
	if instruction.count > 0 {
		FireCardTrigger(gs, "cards_exiled_from_graveyards_or_battlefield", map[string]interface{}{
			"count": instruction.count,
		})
	}
}

// ExileGraveyard exiles a seat's graveyard as one instruction and
// returns the number of cards actually exiled.
func ExileGraveyard(gs *GameState, seat int) int {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	var instruction exileInstruction
	for _, card := range slices.Clone(gs.Seats[seat].Graveyard) {
		moveCard(gs, card, seat, "graveyard", "exile", "exile-from-graveyard", false, &instruction)
	}
	instruction.fire(gs)
	return instruction.count
}

// ExileInstruction groups the cards moved by a single custom exile
// instruction. Its methods use the normal zone and replacement paths.
type ExileInstruction struct {
	game  *GameState
	moves exileInstruction
}

// RunExileInstruction groups moves performed by resolve. Call it once per
// instruction, including a separate call for each mode of a modal spell.
func RunExileInstruction(gs *GameState, resolve func(*ExileInstruction)) {
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	instruction := &ExileInstruction{game: gs}
	resolve(instruction)
	instruction.moves.fire(gs)
}

// ExilePermanent moves a permanent using the canonical battlefield exit.
func (instruction *ExileInstruction) ExilePermanent(perm, source *Permanent) bool {
	return exilePermanent(instruction.game, perm, source, &instruction.moves)
}

// ExileCard moves a card from a non-battlefield zone.
func (instruction *ExileInstruction) ExileCard(card *Card, owner int, fromZone, reason string) MoveResult {
	return moveCard(instruction.game, card, owner, fromZone, "exile", reason, false, &instruction.moves)
}
