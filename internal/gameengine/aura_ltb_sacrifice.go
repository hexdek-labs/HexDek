package gameengine

import (
	"regexp"
	"strings"
)

// aura_ltb_sacrifice.go — the reanimation Auras' "When this enchantment
// leaves the battlefield, that creature's controller sacrifices it"
// (Animate Dead, Dance of the Dead, Necromancy). The first two export the
// sentence as a "<per-card:..._ltb_sacrifice_creature>" placeholder that
// nothing ran, so Disenchanting Animate Dead left its creature behind. The
// creature is the one the Aura was attached to as it left (last-known
// information, CR 608.2h).

var reAuraLTBSacrifice = regexp.MustCompile(`^(?:<per-card:[a-z_]+_ltb_sacrifice_creature>|when (?:this enchantment|this aura|~) leaves the battlefield, that creature's controller sacrifices it)$`)

func resolveAuraLTBSacrifice(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || src == nil {
		return false
	}
	low := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	// Necromancy's effect half alone ("that creature's controller
	// sacrifices it") is this ability when its source left while attached.
	bare := low == "that creature's controller sacrifices it" && src.AttachedTo != nil
	if !bare && !reAuraLTBSacrifice.MatchString(low) {
		return false
	}
	target := src.AttachedTo
	if target == nil || !IsEffectivelyOnBattlefield(gs, target) {
		return true // nothing to sacrifice: the effect did its part
	}
	SacrificePermanent(gs, target, "aura_left_battlefield")
	return true
}
