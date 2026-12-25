package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerKrenkoTinStreetKingpin wires Krenko, Tin Street Kingpin.
//
// Oracle text (hexdek.dev/api/oracle/card/Krenko%2C%20Tin%20Street%20Kingpin):
//
//	Whenever Krenko attacks, put a +1/+1 counter on it, then create a
//	number of 1/1 red Goblin creature tokens equal to Krenko's power.
//
// Implementation:
//   - OnTrigger("creature_attacks"). Filter: attacker_perm == self.
//   - One +1/+1 counter through PutCountersTriggered (doublers apply),
//     then Krenko's current power in Goblins through mintTokens (token
//     doublers and token_created apply).
func registerKrenkoTinStreetKingpin(r *Registry) {
	r.OnTrigger("Krenko, Tin Street Kingpin", "creature_attacks", krenkoTinStreetAttack)
}

func krenkoTinStreetAttack(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "krenko_tin_street_kingpin_attack"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	atk, _ := ctx["attacker_perm"].(*gameengine.Permanent)
	if atk != perm {
		return
	}
	seat := gs.Seats[perm.Controller]
	if seat == nil || seat.Lost {
		return
	}
	// "put a +1/+1 counter on it, then create a number of 1/1 red Goblin
	// creature tokens equal to Krenko's power" — one counter, and the
	// count is Krenko's power after it (#1483; this used to put X
	// counters and make X Goblins, X = number of opponents).
	gameengine.PutCountersTriggered(gs, perm, "+1/+1", 1, perm)
	x := gs.PowerOf(perm)
	if x < 0 {
		x = 0
	}
	made := mintTokens(gs, perm.Controller, x, perm, false, func() *gameengine.Card {
		return &gameengine.Card{
			Name:          "Goblin Token",
			Types:         []string{"creature", "token", "goblin", "pip:R"},
			Colors:        []string{"R"},
			BasePower:     1,
			BaseToughness: 1,
		}
	})
	gs.LogEvent(gameengine.Event{
		Kind:   "create_token",
		Seat:   perm.Controller,
		Source: perm.Card.DisplayName(),
		Amount: len(made),
		Details: map[string]interface{}{
			"token":  "Goblin Token",
			"reason": "krenko_tin_street_kingpin",
			"power":  1,
			"tough":  1,
		},
	})

	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":           perm.Controller,
		"x":              x,
		"counters_added": 1,
		"tokens_created": len(made),
	})
}
