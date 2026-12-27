package gameengine

// runaway_budget.go — prod hang 2026-12-27 (build 25b5ffd7): one grinder
// game spent 59 minutes inside a single turn. Ondu Spiritdancer's "Do this
// only once each turn" was not bound to its trigger, so every token copy
// of an enchantment entered and copied itself again; each step
// recomputed a layer system that grew by one anthem per copy. The
// wall-clock deadline (game_deadline.go) ended the game, but the ETB
// fan-out already in progress kept running.
//
// maxCopyTokensPerTurn bounds the loop itself: more token copies of
// permanents in one turn than any real game makes is a loop, and the game
// ends as a draw (reason "copy_loop_cap"), the CR 104.4b outcome for a
// mandatory loop.

const maxCopyTokensPerTurn = 200

// noteCopyToken counts a token copy of a permanent for this turn and ends
// the game as a loop draw once the per-turn cap is exceeded. True when
// the game is over (the copy must not be made).
func noteCopyToken(gs *GameState) bool {
	if gs == nil {
		return false
	}
	if gs.Flags != nil && gs.Flags["ended"] == 1 {
		return true
	}
	if gs.copyTokenTurn != gs.Turn {
		gs.copyTokenTurn, gs.copyTokens = gs.Turn, 0
	}
	gs.copyTokens++
	if gs.copyTokens <= maxCopyTokensPerTurn {
		return false
	}
	LogLoopGuardFired(gs, "copy_loop_cap", map[string]interface{}{"copies": gs.copyTokens, "turn": gs.Turn})
	EndGameAsLoopDraw(gs, "copy_loop_cap")
	return true
}
