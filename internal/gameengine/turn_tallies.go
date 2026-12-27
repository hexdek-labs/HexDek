package gameengine

import "strconv"

// LastTurnSpellRecord is how many spells were cast during the previous
// game turn: by all players together, by the most active single player,
// and by that turn's active player. Zero before the first reset.
type LastTurnSpellRecord struct {
	// Total spells cast last turn, all players.
	Total int
	// MaxBySeat is the largest number any one player cast last turn.
	MaxBySeat int
	// ByActive is what last turn's active player cast during that turn.
	ByActive int
	// ActiveSeat is the seat whose turn the current "this turn" tallies
	// belong to; it becomes last turn's active seat at the next reset.
	ActiveSeat int
	// Recorded is false until the first reset has run, so ActiveSeat's
	// zero value is not mistaken for seat 0 and the first turn of the
	// game (which has no "last turn") answers neither gate.
	Recorded bool
	// HasLastTurn is true once a whole turn has been recorded (from the
	// second turn on).
	HasLastTurn bool
}

// recordLastTurnSpells snapshots the ending turn's cast counts into
// gs.LastTurnSpells. Called by ResetTurnTallies before it zeroes them.
func recordLastTurnSpells(gs *GameState, newActive int) {
	prevActive := -1
	hadTurn := gs.LastTurnSpells.Recorded
	if hadTurn {
		prevActive = gs.LastTurnSpells.ActiveSeat
	}
	rec := LastTurnSpellRecord{Total: gs.SpellsCastThisTurn, ActiveSeat: newActive, Recorded: true, HasLastTurn: hadTurn}
	for i, s := range gs.Seats {
		if s == nil {
			continue
		}
		if s.SpellsCastThisTurn > rec.MaxBySeat {
			rec.MaxBySeat = s.SpellsCastThisTurn
		}
		if i == prevActive {
			rec.ByActive = s.SpellsCastThisTurn
		}
	}
	gs.LastTurnSpells = rec
}

// SpellsCastByActiveDuringCurrentTurn returns the number of spells the
// active player of the turn whose tallies are still live has cast. Turn
// drivers call it at the top of a new turn, before ResetTurnTallies, to
// feed the day/night check: CR 502.2 counts only the previous turn's
// active player's spells. Before any reset has run it falls back to the
// all-player count.
func SpellsCastByActiveDuringCurrentTurn(gs *GameState) int {
	if gs == nil {
		return 0
	}
	if !gs.LastTurnSpells.Recorded {
		return gs.SpellsCastThisTurn
	}
	a := gs.LastTurnSpells.ActiveSeat
	if a < 0 || a >= len(gs.Seats) || gs.Seats[a] == nil {
		return 0
	}
	return gs.Seats[a].SpellsCastThisTurn
}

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

	// #1379 — keep last turn's spell counts before they are cleared.
	recordLastTurnSpells(gs, activeSeat)

	// CR §701.4 — close the "beheld this turn" window (game-turn scope).
	ClearBeholdRegistry(gs)

	// Storm's global count (all players' spells this turn).
	gs.SpellsCastThisTurn = 0
	gs.TurnDeaths = 0
	gs.TurnNontokenDeaths = 0
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["_trigger_fires_this_turn"] = 0
	delete(gs.Flags, "creature_died_this_turn")
	delete(gs.Flags, "permanents_to_graveyard_this_turn")
	delete(gs.Flags, flagCombatPhasesThisTurn)
	// "creature that dealt damage to you this turn" (dealt_damage_to_you.go).
	clearDealtDamageToPlayerFlags(gs)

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
