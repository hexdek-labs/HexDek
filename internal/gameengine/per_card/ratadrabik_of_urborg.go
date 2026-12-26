package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerRatadrabikOfUrborg wires Ratadrabik of Urborg.
//
// Oracle text (Scryfall, verified 2026-05-04):
//
//	Vigilance, ward {2}
//	Other Zombies you control have vigilance.
//	Whenever another legendary creature you control dies, create a
//	token that's a copy of that creature, except it's not legendary
//	and it's a 2/2 black Zombie in addition to its other colors and
//	types.
//
// Implementation:
//   - Vigilance + ward {2} via ETB Flag stamping (engine ward machinery
//     consults perm.Flags["kw:ward"]/["ward_cost"]).
//   - "creature_dies" trigger: when a *legendary* creature controlled by
//     Ratadrabik's controller (other than Ratadrabik) dies, mint a copy
//     token by cloning Card.Name and stripping the legendary supertype.
//     The clone is forced to a 2/2 with creature/zombie/token types and
//     black added to its colors.
func registerRatadrabikOfUrborg(r *Registry) {
	r.OnETB("Ratadrabik of Urborg", ratadrabikETB)
	r.OnTrigger("Ratadrabik of Urborg", "creature_dies", ratadrabikLegendaryDies)
}

func ratadrabikETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil {
		return
	}
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	gameengine.SetKeywordFlags(gs, perm, "ward")
	perm.Flags["ward_cost"] = 2
}

func ratadrabikLegendaryDies(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "ratadrabik_legendary_zombie_copy"
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	deadController, _ := ctx["controller_seat"].(int)
	if deadController != perm.Controller {
		return
	}
	deadCard, _ := ctx["card"].(*gameengine.Card)
	if deadCard == nil || deadCard == perm.Card {
		return
	}
	if !cardHasType(deadCard, "creature") || !cardHasType(deadCard, "legendary") {
		return
	}

	// "Create a token that's a copy of that creature, except it's not
	// legendary and it's a 2/2 black Zombie in addition to its other
	// colors and types." A copy keeps the original's name and abilities
	// (CR 707.2). The old handler built a nameless-ish "<Name> Token"
	// with no abilities and no AST, outside the token pipeline: its
	// copied triggers could not be scoped (tape r11 g1003: the
	// "Varina, Lich Queen Token" copy triggered on an opponent's attack)
	// and token doublers never saw it.
	mintTokens(gs, perm.Controller, 1, perm, false, func() *gameengine.Card {
		cp := deadCard.DeepCopy()
		cp.InstanceID = ""
		types := []string{"token"}
		for _, t := range deadCard.Types {
			if t == "legendary" || t == "token" {
				continue
			}
			types = append(types, t)
		}
		for _, want := range []string{"creature", "zombie"} {
			if !cardHasType(&gameengine.Card{Types: types}, want) {
				types = append(types, want)
			}
		}
		cp.Types = types
		hasBlack := false
		for _, c := range cp.Colors {
			if c == "B" {
				hasBlack = true
			}
		}
		if !hasBlack {
			cp.Colors = append(cp.Colors, "B")
		}
		cp.BasePower, cp.BaseToughness = 2, 2
		gameengine.MintTokenInstanceID(gs, cp, deadCard.InstanceID, "")
		return cp
	})
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":     perm.Controller,
		"copied":   deadCard.DisplayName(),
		"token_pt": "2/2",
	})
}
