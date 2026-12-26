package per_card

// registerKataraTheFearless wires Katara, the Fearless.
//
// Oracle text:
//
//	If a triggered ability of an Ally you control triggers, that
//	ability triggers an additional time.
//
// The engine's source-based trigger doubling (trigger_doubling.go) reads
// this static from the card's text and applies it to every triggered
// ability of an Ally its controller controls: ETB, attack, dies and the
// rest. The old handler registered only a would_fire_etb_trigger
// replacement, so non-ETB triggers fired once; keeping it as well would
// count Katara twice on ETB triggers. Nothing to register.
func registerKataraTheFearless(r *Registry) {}
