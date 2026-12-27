package per_card

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// King of the Oathbreakers (tape r8 g702: Mortify destroyed a targeted
// Spirit, which never phased out; the card exports as a <long-tail>
// placeholder).
//
//	Flying
//	Whenever King of the Oathbreakers or another Spirit you control becomes
//	the target of a spell, it phases out.
//	Whenever King of the Oathbreakers or another Spirit you control phases
//	in, create a tapped 1/1 white Spirit creature token with flying.
//
// The engine fires permanent_targeted_by_spell once per targeted permanent
// after a spell's targets are announced, and permanent_phased_in from
// PhaseIn. A phased-out target is illegal when the spell resolves, so the
// spell fizzles against it.

func init() {
	registerKingOfTheOathbreakers(Global())
	AddResetHook(registerKingOfTheOathbreakers)
}

const kingOathbreakersName = "King of the Oathbreakers"

func registerKingOfTheOathbreakers(r *Registry) {
	// The watched-permanent check is the trigger condition: a spell
	// targeting anything else does not trigger it at all (tape r13 g1202,
	// r14 g1302: it went on the stack for an opponent's Bracers, Queen
	// Marchesa and Lyse Hext and resolved doing nothing).
	r.OnTriggerIf(kingOathbreakersName, "permanent_targeted_by_spell", kingOathbreakersTargeted, kingOathbreakersTargetedTriggers)
	// Same for phasing in: another player's permanent phasing in does not
	// trigger it (tape r16 g1502 #664: an opponent's Alesha).
	r.OnTriggerIf(kingOathbreakersName, "permanent_phased_in", kingOathbreakersPhasedIn, kingOathbreakersPhasedInTriggers)
}

// kingOathbreakersWatches: the King itself, or another Spirit its
// controller controls.
func kingOathbreakersWatches(king, p *gameengine.Permanent) bool {
	if p == nil || p.Card == nil || king == nil {
		return false
	}
	if p == king {
		return true
	}
	if p.Controller != king.Controller {
		return false
	}
	for _, t := range p.Card.Types {
		if strings.EqualFold(t, "spirit") {
			return true
		}
	}
	return gameengine.CardIsCreatureType(p.Card, "spirit")
}

func kingOathbreakersTargetedTriggers(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
	if ctx == nil {
		return false
	}
	target, _ := ctx["perm"].(*gameengine.Permanent)
	return kingOathbreakersWatches(perm, target) && !target.PhasedOut
}

func kingOathbreakersTargeted(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	target, _ := ctx["perm"].(*gameengine.Permanent)
	if !kingOathbreakersWatches(perm, target) || target.PhasedOut {
		return
	}
	gameengine.PhaseOut(gs, target)
	emit(gs, "king_oathbreakers_phase_out", kingOathbreakersName, map[string]interface{}{
		"seat": perm.Controller, "phased_out": target.Card.DisplayName(),
	})
}

func kingOathbreakersPhasedInTriggers(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
	if ctx == nil {
		return false
	}
	p, _ := ctx["perm"].(*gameengine.Permanent)
	return kingOathbreakersWatches(perm, p)
}

func kingOathbreakersPhasedIn(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	p, _ := ctx["perm"].(*gameengine.Permanent)
	if !kingOathbreakersWatches(perm, p) {
		return
	}
	toks := mintTokens(gs, perm.Controller, 1, perm, true, func() *gameengine.Card {
		return &gameengine.Card{
			Name:          "Spirit Token",
			Owner:         perm.Controller,
			Types:         []string{"token", "creature", "spirit"},
			Colors:        []string{"W"},
			BasePower:     1,
			BaseToughness: 1,
		}
	})
	for _, t := range toks {
		gameengine.SetKeywordFlags(gs, t, "flying")
	}
}
