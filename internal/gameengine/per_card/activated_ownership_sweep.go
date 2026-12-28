package per_card

// activated_ownership_sweep.go — declare OwnsActivatedEffect for OnActivated
// handlers that implement their activated ability in full (#1372).
//
// The dispatcher calls a card's OnActivated handler and then also resolves
// the parsed AST effect unless the card declares ownership, so the ability
// happened twice wherever the parsed effect was resolvable (The Ancient One
// looted twice, #1373). 152 cards had an OnActivated handler and an
// undeclared, resolvable, non-mana parsed activated effect.
//
// Every one of their 192 abilities was activated on a fixed board three
// ways: as today (handler + parsed effect), handler only, parsed effect
// only. The entries below are the abilities where the handler alone did
// the whole printed effect and today's run did it twice. Most are exact
// doubles (the handler-only and parsed-only runs changed the board the
// same way); for Survival of the Fittest, Urza, Jhoira of the Ghitu and
// Kenrith's draw the handler is the correct one and the parsed effect did
// something else on top (no discard cost / an untyped copy / counters on
// the wrong object / a draw for an opponent).
//
// Abilities where the handler did nothing (the parsed effect is the real
// implementation), where the parsed effect added nothing, or where the
// handler is wrong in another way (it pays the cost again, or ignores which
// ability was activated) are NOT listed here.
var activatedOwnershipSweep = []struct {
	name string
	idx  []int
}{
	{"Kargan Intimidator", []int{1}},
	{"Azami, Lady of Scrolls", []int{0}},
	{"Meria, Scholar of Antiquity", []int{1}},
	{"Akroma, Angel of Fury", []int{4}},
	{"Kefka, Court Mage // Kefka, Ruler of Ruin", []int{1}},
	{"Niambi, Esteemed Speaker", []int{2}},
	{"Helix Pinnacle", []int{1}},
	{"Ashling the Pilgrim", []int{0}},
	{"Kenrith, the Returned King", []int{1, 2, 3, 4}},
	{"Shorikai, Genesis Engine", []int{0}},
	{"Golos, Tireless Pilgrim", []int{1}},
	{"Slimefoot, the Stowaway", []int{1}},
	{"Burnished Hart", []int{0}},
	{"Bruce Banner // The Incredible Hulk", []int{0}},
	{"Lluwen, Exchange Student // Pest Friend", []int{1}},
	{"Bristly Bill, Spine Sower", []int{1}},
	{"Survival of the Fittest", []int{0}},
	{"Urza, Prince of Kroog", []int{1}},
	{"Jhoira of the Ghitu", []int{0}},
	// The parsed "scry 1" used to resolve as a log line only; now that it
	// really scries, Thrasios's handler (scry, then reveal: land or draw)
	// is the whole ability and the parsed scry would be a second one.
	{"Thrasios, Triton Hero", []int{0}},
}

func init() {
	registerActivatedOwnershipSweep(Global())
	AddResetHook(registerActivatedOwnershipSweep)
}

func registerActivatedOwnershipSweep(r *Registry) {
	if r == nil {
		return
	}
	for _, e := range activatedOwnershipSweep {
		r.OwnsActivatedEffect(e.name, e.idx...)
	}
}
