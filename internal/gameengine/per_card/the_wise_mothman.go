package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerTheWiseMothman wires The Wise Mothman.
//
// Oracle text (Scryfall, verified 2026-05-01):
//
//	Flying
//	Whenever The Wise Mothman enters or attacks, each player gets a rad
//	counter.
//	Whenever one or more nonland cards are milled, put a +1/+1 counter
//	on each of up to X target creatures, where X is the number of nonland
//	cards milled this way.
//
// Implementation:
//   - Flying — handled by the AST keyword pipeline.
//   - The parsed ETB ability puts one rad counter on each living seat.
//   - "creature_attacks" hands out rad counters when Mothman is the attacker.
//   - "cards_milled" queues one counter trigger for the whole instruction.
//     The engine locks the targets when it puts that trigger on the stack.
func registerTheWiseMothman(r *Registry) {
	r.OnTrigger("The Wise Mothman", "creature_attacks", theWiseMothmanAttacks)
	r.OnTrigger("The Wise Mothman", "cards_milled", theWiseMothmanMilled)
}

func theWiseMothmanMilled(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	count, _ := ctx["nonland_count"].(int)
	if count <= 0 || perm == nil || perm.PhasedOut || gameengine.IsFaceDown(perm) ||
		gs.HasLostAllAbilities(perm) {
		return
	}
	gameengine.PushCreatureCounterTrigger(gs, perm, count)
}

func theWiseMothmanAttacks(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "the_wise_mothman_attack_rad_each_player"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	atkPerm, _ := ctx["attacker_perm"].(*gameengine.Permanent)
	if atkPerm != perm {
		return
	}
	dealtRad := theWiseMothmanHandOutRad(gs, perm, "attack")
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":   perm.Controller,
		"radded": dealtRad,
	})
}

// theWiseMothmanHandOutRad gives each living seat one rad counter and
// returns the list of seats that were affected for logging.
func theWiseMothmanHandOutRad(gs *gameengine.GameState, perm *gameengine.Permanent, reason string) []int {
	out := make([]int, 0, len(gs.Seats))
	for i, s := range gs.Seats {
		if s == nil || s.Lost {
			continue
		}
		if s.Flags == nil {
			s.Flags = map[string]int{}
		}
		s.Flags["rad_counters"]++
		gs.LogEvent(gameengine.Event{
			Kind:   "counter_mod",
			Seat:   perm.Controller,
			Target: i,
			Source: perm.Card.DisplayName(),
			Amount: 1,
			Details: map[string]interface{}{
				"counter_kind": "rad",
				"op":           "put",
				"on_player":    true,
				"reason":       "the_wise_mothman_" + reason,
			},
		})
		out = append(out, i)
	}
	return out
}
