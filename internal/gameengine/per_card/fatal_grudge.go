package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Fatal Grudge — {2}{B} Instant.
//
//	As an additional cost to cast this spell, sacrifice a nonland
//	permanent.
//	Each opponent chooses a permanent they control that shares a card
//	type with the sacrificed permanent and sacrifices it.
//	Draw a card.
//
// The middle sentence parses to an untyped "each_opponent_chooses" node
// followed by a Sacrifice of "it", so no opponent ever sacrificed
// anything (tape r5 g404 #1263-1274: Coram was sacrificed as the cost and
// both opponents kept their creatures). The additional cost itself is
// paid by the engine and recorded in CostMeta["sacrificed_perm"].
func init() {
	registerFatalGrudge(Global())
	AddResetHook(registerFatalGrudge)
}

func registerFatalGrudge(r *Registry) {
	r.OnResolve("Fatal Grudge", fatalGrudgeResolve)
}

var fatalGrudgeCardTypes = []string{"artifact", "battle", "creature", "enchantment", "kindred", "land", "planeswalker", "tribal"}

func fatalGrudgeResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "fatal_grudge"
	if gs == nil || item == nil {
		return
	}
	seat := item.Controller
	var sacTypes []string
	if v, ok := item.CostMeta["sacrificed_perm"].(*gameengine.Permanent); ok && v != nil && v.Card != nil {
		for _, t := range fatalGrudgeCardTypes {
			if cardHasType(v.Card, t) {
				sacTypes = append(sacTypes, t)
			}
		}
	}
	if len(sacTypes) > 0 {
		for _, opp := range gameengine.APNAPOrder(gs) {
			if opp == seat {
				continue
			}
			s := gs.Seats[opp]
			if s == nil || s.Lost {
				continue
			}
			var candidates []*gameengine.Permanent
			for _, p := range s.Battlefield {
				if p == nil || p.Card == nil || p.PhasedOut {
					continue
				}
				for _, t := range sacTypes {
					if gs.HasTypeOf(p, t) {
						candidates = append(candidates, p)
						break
					}
				}
			}
			if v := gameengine.ChooseForcedSacrifice(gs, opp, candidates, slug); v != nil {
				name := v.Card.DisplayName()
				gameengine.SacrificePermanent(gs, v, slug)
				emit(gs, slug, "Fatal Grudge", map[string]interface{}{
					"seat": seat, "target": opp, "sacrificed": name, "types": sacTypes,
				})
			}
		}
	} else {
		emitFail(gs, slug, "Fatal Grudge", "no_sacrificed_permanent", nil)
	}
	if !gs.CheckEnd() {
		gameengine.DrawCards(gs, seat, 1, nil)
	}
}
