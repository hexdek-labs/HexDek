package per_card

import (
	"sort"
	"testing"
)

// registeredNames returns every distinct normalized card name the registry
// knows about, across all five handler maps.
func registeredNames(r *Registry) map[string]bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := map[string]bool{}
	for n := range r.etb {
		out[n] = true
	}
	for n := range r.onCast {
		out[n] = true
	}
	for n := range r.onResolve {
		out[n] = true
	}
	for n := range r.activated {
		out[n] = true
	}
	for n := range r.onTrigger {
		out[n] = true
	}
	return out
}

// TestResetPreservesEveryRegisteredCard pins the invariant that Reset()
// rebuilds the registry WITHOUT losing handlers.
//
// Reset() rebuilds from registerDefaults() plus the AddResetHook callbacks,
// so any family registered only by a bare init() is stripped permanently —
// the 2026-05-17 Sai-pollution bug. That fix added the hook mechanism but
// two files registered TWO families each while hooking only one, so nine
// handlers were still being lost. Without an invariant test the loss is
// silent: the package still compiles, and every post-Reset test simply
// stops covering those cards.
func TestResetPreservesEveryRegisteredCard(t *testing.T) {
	before := registeredNames(Global())
	if len(before) == 0 {
		t.Fatal("registry empty before Reset — registration did not run")
	}

	Reset()

	after := registeredNames(Global())

	var lost []string
	for n := range before {
		if !after[n] {
			lost = append(lost, n)
		}
	}
	sort.Strings(lost)

	if len(lost) > 0 {
		t.Errorf("Reset() lost %d of %d registered cards: %v\n"+
			"A family registered in init() needs a matching AddResetHook(...) "+
			"in the same file, or Reset() strips it permanently.",
			len(lost), len(before), lost)
	}
	if len(after) < len(before) {
		t.Errorf("registry shrank across Reset(): %d -> %d", len(before), len(after))
	}
}

// TestResetPreservesZoneLeakHandlers names the cards whose handlers exist
// specifically to prevent the 2026-05-08 CardIdentity zone-leak (a card
// appearing in both library and graveyard). Losing these to Reset() silently
// un-covers the exact bug the handlers were written for, so they get an
// explicit assertion rather than relying on the aggregate count.
func TestResetPreservesZoneLeakHandlers(t *testing.T) {
	critical := []string{
		// shuffle-self-from-graveyard family (zone-leak guards)
		"dread", "purity", "guile", "vigor",
		// etb-basic-land-ramp family
		"borderland ranger", "civic wayfinder", "farhaven elf",
		"pilgrims eye", "sylvan ranger",
	}

	Reset()
	names := registeredNames(Global())

	for _, c := range critical {
		if !names[NormalizeName(c)] {
			t.Errorf("handler for %q is missing after Reset()", c)
		}
	}
}
