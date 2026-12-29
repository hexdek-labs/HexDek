package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerMassOfMysteries wires Mass of Mysteries.
//
// Oracle text:
//
//	First strike, vigilance, trample
//	At the beginning of combat on your turn, another target Elemental
//	you control gains myriad until end of turn.
//
// The copies themselves come from the engine's myriad keyword.
func registerMassOfMysteries(r *Registry) {
	r.OnTrigger("Mass of Mysteries", "combat_begin", massOfMysteriesCombatBegin)
}

func massOfMysteriesCombatBegin(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "mass_of_mysteries_grant_myriad"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	activeSeat, _ := ctx["active_seat"].(int)
	if activeSeat != perm.Controller {
		return
	}
	// The best attacker: a legendary one's copies would die to the legend rule.
	target := bestCreatureOf(gs, perm.Controller, []int{perm.Controller}, func(p *gameengine.Permanent) bool {
		return p != perm && hasCreatureType(gs, p, "elemental") && !p.IsLegendary() && !p.Tapped &&
			(!p.SummoningSick || gs.HasKeywordOf(p, "haste"))
	})
	if target == nil {
		emitFail(gs, slug, perm.Card.DisplayName(), "no_elemental_target", nil)
		return
	}
	grantKeywordUntilEOT(gs, target, "myriad")
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":   perm.Controller,
		"target": target.Card.DisplayName(),
	})
}
