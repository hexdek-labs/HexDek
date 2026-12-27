package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Outlaws' Merriment — {1}{R}{W}{W} Enchantment.
//
//	At the beginning of your upkeep, choose one at random. Create a red and
//	white creature token with those characteristics.
//	• 3/1 Human Warrior with trample and haste.
//	• 2/1 Human Cleric with lifelink and haste.
//	• 1/2 Human Rogue with haste and "When this token enters, it deals 1
//	  damage to any target."
//
// The card exports as a bare <long-tail:outlaws_merriment> placeholder
// with no handler, so its upkeep trigger never fired (tape r14 g1305: on
// the battlefield from T26, no token at T30-T40; tape r16 g1502 again).
// The Rogue's 1 damage goes to an opponent's 1-toughness creature when
// there is one, else to the opponent with the lowest life.

const outlawsMerrimentName = "Outlaws' Merriment"

func init() {
	registerOutlawsMerriment(Global())
	AddResetHook(registerOutlawsMerriment)
}

func registerOutlawsMerriment(r *Registry) {
	r.OnTriggerIf(outlawsMerrimentName, "upkeep_controller", outlawsMerrimentUpkeep, outlawsMerrimentYourUpkeep)
}

func outlawsMerrimentYourUpkeep(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
	seat, ok := ctx["active_seat"].(int)
	return ok && perm != nil && seat == perm.Controller
}

type merrimentToken struct {
	name     string
	subtype  string
	pow, tgh int
	keywords []string
}

var merrimentTokens = []merrimentToken{
	{"Human Warrior Token", "warrior", 3, 1, []string{"trample", "haste"}},
	{"Human Cleric Token", "cleric", 2, 1, []string{"lifelink", "haste"}},
	{"Human Rogue Token", "rogue", 1, 2, []string{"haste"}},
}

func outlawsMerrimentUpkeep(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	pick := 0
	if gs.Rng != nil {
		pick = gs.Rng.Intn(len(merrimentTokens))
	}
	spec := merrimentTokens[pick]
	toks := mintTokens(gs, perm.Controller, 1, perm, false, func() *gameengine.Card {
		return &gameengine.Card{
			Name:          spec.name,
			Owner:         perm.Controller,
			Types:         []string{"token", "creature", "human", spec.subtype},
			Colors:        []string{"R", "W"},
			BasePower:     spec.pow,
			BaseToughness: spec.tgh,
		}
	})
	for _, t := range toks {
		gameengine.SetKeywordFlags(gs, t, spec.keywords...)
		if spec.subtype == "rogue" {
			merrimentRoguePing(gs, t)
		}
	}
	emit(gs, "outlaws_merriment", outlawsMerrimentName, map[string]interface{}{
		"seat": perm.Controller, "token": spec.name, "created": len(toks),
	})
}

// merrimentRoguePing: "When this token enters, it deals 1 damage to any
// target."
func merrimentRoguePing(gs *gameengine.GameState, rogue *gameengine.Permanent) {
	var kill *gameengine.Permanent
	weakest := -1
	for _, opp := range gs.Opponents(rogue.Controller) {
		s := gs.Seats[opp]
		if s == nil || s.Lost {
			continue
		}
		for _, p := range s.Battlefield {
			if p != nil && !p.PhasedOut && gs.IsCreatureOf(p) && p.Toughness()-p.MarkedDamage <= 1 &&
				gameengine.CanBeTargetedBy(gs, p, rogue.Controller) && (kill == nil || gs.PowerOf(p) > gs.PowerOf(kill)) {
				kill = p
			}
		}
		if weakest < 0 || s.Life < gs.Seats[weakest].Life {
			weakest = opp
		}
	}
	switch {
	case kill != nil:
		gameengine.DealDamageByPermanent(gs, rogue, kill, 1)
	case weakest >= 0:
		gameengine.DealDamage(gs, weakest, 1, rogue.Card.DisplayName())
	}
}
