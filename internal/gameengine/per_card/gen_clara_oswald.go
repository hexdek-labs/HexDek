package per_card

// registerClaraOswald wires Clara Oswald.
//
// Oracle text:
//
//	Impossible Girl — If Clara Oswald is your commander, choose a color
//	before the game begins. Clara Oswald is the chosen color.
//	If a triggered ability of a Doctor you control triggers, that
//	ability triggers an additional time.
//	Doctor's companion (You can have two commanders if the other is
//	the Doctor.)
//
// The Doctor-trigger doubling is applied by the engine's source-based
// trigger doubling (trigger_doubling.go), which reads the clause from the
// card's oracle text (Clara's AST is a per-card placeholder, so astload
// keeps the text) and doubles every triggered ability of a Doctor its
// controller controls, not only ETB triggers. The old would_fire_etb_trigger
// replacement would now count Clara twice on ETB triggers, so it is gone.
// Impossible Girl and Doctor's companion are setup-time / command-zone
// mechanics with no battlefield handler.
func registerClaraOswald(r *Registry) {}
