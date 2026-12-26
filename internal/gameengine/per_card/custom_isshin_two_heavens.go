package per_card

// registerIsshinCustom wires Isshin, Two Heavens as One.
//
// Oracle text:
//
//	If a creature attacking causes a triggered ability of a permanent
//	you control to trigger, that ability triggers an additional time.
//
// The attack-trigger doubling is the engine's event-based trigger
// doubling (trigger_doubling.go), read from the card's text. The old
// handler was a creature_attacks trigger that went on the stack for every
// attack and only set a flag nothing read. Nothing to register.
func registerIsshinCustom(r *Registry) {}
