package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// The Black Gate / Minas Morgul, Dark Fortress (#1507)
//
// Oracle text:
//
//	The Black Gate — {1}{B}, {T}: Choose a player with the most life or
//	tied for most life. Target creature can't be blocked by creatures that
//	player controls this turn.
//
//	Minas Morgul — {3}{B}, {T}: Put a shadow counter on target creature.
//	For as long as that creature has a shadow counter on it, it's a Wraith
//	in addition to its other types.
//
// Both abilities export as "<per-card:...>" placeholders. Since #1498 the
// engine announces their target from the oracle text, but no handler ever
// applied the effect, so they resolved doing nothing. The engine has paid
// the cost; the handlers act on the announced target. The mana ability
// carries no target and is left alone.

func init() {
	registerBlackGateMinasMorgul(Global())
	AddResetHook(registerBlackGateMinasMorgul)
}

func registerBlackGateMinasMorgul(r *Registry) {
	r.OnActivated("The Black Gate", blackGateActivate)
	r.OnActivated("Minas Morgul, Dark Fortress", minasMorgulActivate)
}

// announcedCreatureTarget is the single announced permanent target still
// on the battlefield as a creature, or nil.
func announcedCreatureTarget(gs *gameengine.GameState, ctx map[string]interface{}) *gameengine.Permanent {
	ts, _ := ctx["targets"].([]gameengine.Target)
	if len(ts) != 1 || ts[0].Kind != gameengine.TargetKindPermanent || ts[0].Permanent == nil {
		return nil
	}
	p := ts[0].Permanent
	if !p.IsCreature() || !gameengine.IsEffectivelyOnBattlefield(gs, p) {
		return nil
	}
	return p
}

func blackGateActivate(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	if gs == nil || src == nil {
		return
	}
	target := announcedCreatureTarget(gs, ctx)
	if target == nil {
		return
	}
	// Choose among the players tied for most life: an opponent of the
	// target's controller when one is tied (the useful choice).
	most := -1 << 30
	for _, s := range gs.Seats {
		if s != nil && !s.Lost && !s.LeftGame && s.Life > most {
			most = s.Life
		}
	}
	chosen := -1
	for i, s := range gs.Seats {
		if s == nil || s.Lost || s.LeftGame || s.Life != most {
			continue
		}
		if chosen < 0 || (chosen == target.Controller && i != target.Controller) {
			chosen = i
		}
	}
	if chosen < 0 {
		return
	}
	gameengine.SetUnblockableBySeatEOT(target, chosen)
	emit(gs, "black_gate_unblockable", "The Black Gate", map[string]interface{}{
		"seat":          src.Controller,
		"target":        target.Card.DisplayName(),
		"chosen_player": chosen,
	})
}

func minasMorgulActivate(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	if gs == nil || src == nil {
		return
	}
	target := announcedCreatureTarget(gs, ctx)
	if target == nil {
		return
	}
	gameengine.PutCountersTriggered(gs, target, "shadow", 1, src)
	emitPartial(gs, "minas_morgul_shadow", "Minas Morgul, Dark Fortress", "wraith_type_while_countered_not_modeled")
	emit(gs, "minas_morgul_shadow", "Minas Morgul, Dark Fortress", map[string]interface{}{
		"seat":   src.Controller,
		"target": target.Card.DisplayName(),
	})
}
