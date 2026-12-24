package gameengine

import "strconv"

// seatTurnFlagKeys are the per-seat Flags mirrors of "this turn" facts.
// Each is a game-turn fact, so it is cleared for EVERY seat at the start of
// every game turn. (miracle_draws_this_turn is zeroed rather than deleted
// because readers historically expect the key to exist.)
var seatTurnFlagKeys = [...]string{
	"life_gained_this_turn",
	"life_lost_this_turn",
	"lost_life_this_turn",
	"cards_drawn_this_turn",
	"spells_cast_this_turn",
	"damage_taken_this_turn",
	"attacked_this_turn",
	flagAttackersThisTurn,
	"creature_dealt_combat_damage_to_player",
}

// ResetTurnTallies clears every "this turn" tally for every seat at
// the start of a game turn. It is the single reset site for turn-scoped
// tallies: TurnCounters, the per-seat cast counter, descend, and their
// Flags mirrors on both the seats and the GameState.
//
// "This turn" means the turn being played right now, for every player
// (CR 500.1: "A turn consists of five phases, in this order: beginning,
// precombat main, combat, postcombat main, and ending."). A waiting
// player's life gained, cards drawn, spells cast and creatures lost during
// an opponent's turn count for that opponent's turn and stop counting when
// the next turn begins, whoever's turn it is. Resetting only the active
// seat (the old behaviour) let a waiting seat read its own previous turn
// as "this turn" (#1184, #1179, #1185, #1186).
//
// Gated on gs.Turn so it runs exactly once per game turn: an extra turn
// has its own gs.Turn and resets; a second untap step within the same turn
// (an additional beginning phase) does not. activeSeat's round-scope
// SpellsCastLastTurn snapshot is taken here too, before the cast counters
// are cleared. Returns true when it reset.
//
// Turn drivers call it at turn start, before anything in the untap step can
// gain life, draw or cast; UntapAll also calls it so drivers that only call
// UntapAll get the same reset. The stamp makes the second call a no-op.
func ResetTurnTallies(gs *GameState, activeSeat int) bool {
	if gs == nil || gs.turnTalliesStamp == gs.Turn+1 {
		return false
	}
	gs.turnTalliesStamp = gs.Turn + 1

	// CR §701.4 — close the "beheld this turn" window (game-turn scope).
	ClearBeholdRegistry(gs)

	// Storm's global count (all players' spells this turn).
	gs.SpellsCastThisTurn = 0
	gs.TurnDeaths = 0
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["_trigger_fires_this_turn"] = 0
	delete(gs.Flags, "creature_died_this_turn")
	delete(gs.Flags, "permanents_to_graveyard_this_turn")

	for i, s := range gs.Seats {
		if s == nil {
			continue
		}
		if i == activeSeat {
			s.SpellsCastLastTurn = s.spellsCastSinceOwnTurn
			s.spellsCastSinceOwnTurn = 0
		}
		// Turn.Reset reuses the Casts / CombatDamageBy backing arrays.
		// Clone does not copy TurnCounters, so no other GameState shares
		// them.
		s.Turn.Reset()
		s.SpellsCastThisTurn = 0
		s.DescendedThisTurn = false

		if s.Flags == nil {
			s.Flags = map[string]int{}
		}
		// Miracle (CR 702.94a: "... if it's the first card you've drawn
		// this turn.") is the precedent for this all-seat reset.
		s.Flags["miracle_draws_this_turn"] = 0
		for _, k := range seatTurnFlagKeys {
			delete(s.Flags, k)
		}

		is := strconv.Itoa(i)
		gs.Flags["draws_this_turn_seat_"+is] = 0
		delete(gs.Flags, descendedKey(i))
	}
	return true
}
