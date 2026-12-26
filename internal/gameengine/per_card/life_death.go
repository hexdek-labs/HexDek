package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Life // Death — split card.
//
//	Life {G} Sorcery: All lands you control become 1/1 creatures until end
//	of turn. They're still lands.
//	Death {1}{B} Sorcery: Return target creature card from your graveyard
//	to the battlefield. You lose life equal to its mana value.
//
// The AST is a bare <per-card:life> placeholder with no handler, so the
// spell resolved doing nothing (tape r5 g404 #1373-1378, r2 g101 #1933).
//
// Half policy: Death when a creature card in your graveyard costs no more
// than your life minus 5 (take the highest such mana value); otherwise
// Life. The half is chosen as the spell is cast and only its cost is paid
// (tape r15 g1404 charged {G}{1}{B}); resolution follows that choice.
func init() {
	registerLifeDeath(Global())
	AddResetHook(registerLifeDeath)
	gameengine.RegisterSplitHalfPolicy("Life // Death", func(gs *gameengine.GameState, seat int, _ *gameengine.Card) int {
		if lifeDeathPick(gs, seat) != nil {
			return 1 // Death
		}
		return 0 // Life
	})
}

func registerLifeDeath(r *Registry) {
	r.OnResolve("Life // Death", lifeDeathResolve)
}

// lifeDeathPick is the creature card Death would return, or nil.
func lifeDeathPick(gs *gameengine.GameState, seat int) *gameengine.Card {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return nil
	}
	s := gs.Seats[seat]
	var pick *gameengine.Card
	for _, c := range s.Graveyard {
		if c == nil || !cardHasType(c, "creature") || !gameengine.CardCanEnterBattlefield(c) {
			continue
		}
		mv := c.EffectiveCMC()
		if s.Life-mv < 5 {
			continue
		}
		if pick == nil || mv > pick.EffectiveCMC() {
			pick = c
		}
	}
	return pick
}

func lifeDeathResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "life_death"
	if gs == nil || item == nil {
		return
	}
	seat := item.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	s := gs.Seats[seat]
	half := 0
	if item.Card != nil {
		half = item.Card.SplitHalf
		defer gameengine.RestoreSplitHalfCost(item.Card)
	}
	pick := lifeDeathPick(gs, seat)
	if half == 2 && pick == nil {
		// Death was cast and its target is gone: the spell does nothing.
		emit(gs, slug, "Life // Death", map[string]interface{}{"seat": seat, "half": "death", "returned": ""})
		return
	}
	if half == 1 {
		pick = nil // Life was cast
	}
	if pick != nil {
		mv := pick.EffectiveCMC()
		if gameengine.ReanimateCardUnderControl(gs, pick, seat, seat, false, "Life // Death") {
			gameengine.LoseLife(gs, seat, mv, "Life // Death")
			emit(gs, slug, "Life // Death", map[string]interface{}{
				"seat": seat, "half": "death", "returned": pick.DisplayName(), "life_lost": mv,
			})
			_ = gs.CheckEnd()
			return
		}
	}
	animated := 0
	for _, p := range s.Battlefield {
		if p == nil || p.PhasedOut || !gs.HasTypeOf(p, "land") {
			continue
		}
		gameengine.RegisterAddTypes(gs, p, []string{"creature"}, gameengine.DurationEndOfTurn, "Life // Death", "life_animate")
		gameengine.RegisterSetPT(gs, p, 1, 1, gameengine.DurationEndOfTurn, "Life // Death", "life_animate")
		animated++
	}
	gs.InvalidateCharacteristicsCache()
	emit(gs, slug, "Life // Death", map[string]interface{}{
		"seat": seat, "half": "life", "lands": animated,
	})
}
