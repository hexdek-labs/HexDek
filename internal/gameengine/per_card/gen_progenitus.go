package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerProgenitus wires Progenitus.
//
// Oracle text:
//
//	Protection from everything
//	If Progenitus would be put into a graveyard from anywhere, reveal
//	Progenitus and shuffle it into its owner's library instead.
//
// Only the protection is per-card: the universal-protection sentinel
// Flags["prot:*"] is read by combat and target dispatch. The graveyard
// shuffle is the shared "shuffle it into its owner's library instead" part
// in the engine's zone-change chokepoint (self_shuffle_instead.go), which
// also covers Blightsteel Colossus, Darksteel Colossus, Legacy Weapon and
// Nexus of Fate, and works from every zone, not only the battlefield.
func registerProgenitus(r *Registry) {
	r.OnETB("Progenitus", progenitusETBSetProtection)
}

func progenitusETBSetProtection(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "progenitus_protection_from_everything"
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	perm.Flags["prot:*"] = 1
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":          perm.Controller,
		"prot_star_set": true,
	})
}
