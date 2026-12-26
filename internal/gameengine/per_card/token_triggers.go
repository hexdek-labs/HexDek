package per_card

import "github.com/hexdek/hexdek/internal/gameengine"

// ============================================================================
// Token-creation triggered abilities.
//
// These handlers register for the "token_created" event that fires after
// any token creation (resolve.go CreateToken, CreateTokenCopy, and the
// tokens.go helpers). The engine sets gs.Flags["in_token_trigger"]=1
// before firing, so tokens created by these handlers do NOT re-trigger
// (preventing infinite loops).
// ============================================================================

// --- Chatterfang, Squirrel General ---
//
// Oracle text:
//   Forestwalk
//   If one or more tokens would be created under your control, those
//   tokens plus that many 1/1 green Squirrel creature tokens are created
//   instead.
//
// A replacement effect (CR 614.1a), applied by the engine inside the
// would_create_token event (token_replacements.go): the Squirrels are
// created with the tokens, in the same event. It used to be a
// token_created trigger that made the Squirrels later, on the stack.
func registerChatterfang(r *Registry) {}

// --- Pitiless Plunderer ---
//
// Oracle text:
//   Whenever another creature you control dies, create a Treasure token.
//
// Death trigger, not token-created. Registers on "creature_dies".
func registerPitilessPlunderer(r *Registry) {
	r.OnTrigger("Pitiless Plunderer", "creature_dies", pitilessPlundererTrigger)
}

func pitilessPlundererTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}

	// Only triggers on creatures YOU control dying.
	controllerSeat, _ := ctx["controller_seat"].(int)
	if controllerSeat != seat {
		return
	}

	// "Another creature" -- the dying creature must not be Pitiless Plunderer itself.
	if dyingPerm, ok := ctx["perm"].(*gameengine.Permanent); ok && dyingPerm == perm {
		return
	}

	gameengine.CreateTreasureToken(gs, seat)

	emit(gs, "pitiless_plunderer", "Pitiless Plunderer", map[string]interface{}{
		"seat":  seat,
		"token": "Treasure",
	})
}

// Anointed Procession is a would_create_token replacement registered at
// its ETB in batch17_sweep.go, not a token_created trigger.
