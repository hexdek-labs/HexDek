package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerTaiiWakeenPerfectShot wires Taii Wakeen, Perfect Shot.
//
// Oracle text:
//
//	{R}{W}
//	Legendary Creature — Human Mercenary
//	Whenever a source you control deals noncombat damage to a creature
//	  equal to that creature's toughness, draw a card.
//	{X}, {T}: If a source you control would deal noncombat damage to a
//	  permanent or player this turn, it deals that much damage plus X
//	  instead.
//
// Implementation:
//   - "noncombat_damage_to_creature" trigger gated to source controller
//     == Taii's controller and damage_amount == defender_perm's
//     toughness: draw a card.
//   - {X}, {T} (AST ability index 1): registers a damage replacement
//     for the rest of the turn. Noncombat damage from a source Taii's
//     controller controls is increased by X. The effect belongs to the
//     resolved ability, not to Taii, so it is registered with no source
//     permanent (it survives Taii leaving) and goes inert once the turn
//     ends. The handler owns the effect: the generic path can't resolve
//     the "if ... would deal ... instead" conditional and flagged a
//     parser gap on every activation (live gap list: 16,910).
func registerTaiiWakeenPerfectShot(r *Registry) {
	r.OnTrigger("Taii Wakeen, Perfect Shot", "noncombat_damage_to_creature", taiiWakeenOnNoncombatDamage)
	r.OnActivated("Taii Wakeen, Perfect Shot", taiiWakeenActivate)
	r.OwnsActivatedEffect("Taii Wakeen, Perfect Shot", taiiWakeenPlusXIdx)
}

const taiiWakeenPlusXIdx = 1

func taiiWakeenActivate(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "taii_wakeen_plus_x_noncombat"
	if gs == nil || src == nil || src.Card == nil || abilityIdx != taiiWakeenPlusXIdx {
		return
	}
	x, _ := ctx["x"].(int)
	if x <= 0 {
		emit(gs, slug, src.Card.DisplayName(), map[string]interface{}{"seat": src.Controller, "x": 0})
		return
	}
	controller := src.Controller
	turn := gs.Turn
	gs.RegisterDamageReplacement(&gameengine.DamageReplacement{
		HandlerID: slug,
		Fn: func(gs *gameengine.GameState, dctx *gameengine.DamageContext) {
			if dctx == nil || dctx.Amount <= 0 || gs.Turn != turn {
				return
			}
			switch dctx.Kind {
			case gameengine.DamageNonCombatPlayer, gameengine.DamageNonCombatCreature,
				gameengine.DamageNonCombatPlaneswalker:
			default:
				return
			}
			if dctx.Source == nil || dctx.Source.Controller != controller {
				return
			}
			dctx.Amount += x
		},
	})
	emit(gs, slug, src.Card.DisplayName(), map[string]interface{}{
		"seat": controller,
		"x":    x,
	})
}

func taiiWakeenOnNoncombatDamage(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "taii_wakeen_perfect_shot_draw"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	srcCtrl, _ := ctx["source_controller"].(int)
	if srcCtrl != perm.Controller {
		return
	}
	target, _ := ctx["target_perm"].(*gameengine.Permanent)
	if target == nil || target.Card == nil {
		return
	}
	dmg, _ := ctx["amount"].(int)
	tough := target.Card.BaseToughness
	if target.Counters != nil {
		tough += target.Counters["+1/+1"]
		tough -= target.Counters["-1/-1"]
	}
	if dmg != tough {
		return
	}
	drawOne(gs, perm.Controller, perm.Card.DisplayName())
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":      perm.Controller,
		"target":    target.Card.DisplayName(),
		"toughness": tough,
	})
}
