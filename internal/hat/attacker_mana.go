package hat

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// attacker_mana.go — before combat, don't pay for an activated ability
// with mana from creatures that could attack.
//
// MAS decision board win-hoof: with nine Llanowar Elves and Craterhoof
// Behemoth, the hat spent the Elves' mana on Ezuri's pump and regenerate
// abilities in the first main phase, so the Elves were tapped and only
// Craterhoof attacked. Mana from a creature tapped only for a speculative
// float comes back (the creature untaps) if nothing spends it.

// spendsAttackersMana: in our precombat main phase, paying this non-mana
// ability's mana cost needs mana that only our would-be attackers supply.
func spendsAttackersMana(gs *gameengine.GameState, seatIdx int, opt gameengine.Activation) bool {
	if gs.Active != seatIdx || gs.Step != "precombat_main" || opt.Permanent == nil || opt.Permanent.Card == nil || opt.Permanent.Card.AST == nil {
		return false
	}
	abs := opt.Permanent.Card.AST.Abilities
	if opt.Ability < 0 || opt.Ability >= len(abs) || gameengine.IsManaAbility(opt.Permanent, opt.Ability) {
		return false
	}
	act, ok := abs[opt.Ability].(*gameast.Activated)
	if !ok || act.Cost.Mana == nil {
		return false
	}
	cost := act.Cost.Mana.CMC()
	if cost == 0 {
		return false
	}
	seat := gs.Seats[seatIdx]
	attackers := 0
	for _, p := range seat.Battlefield {
		if p == nil || !p.IsCreature() || p.SummoningSick || gs.HasKeywordOf(p, "defender") || !hasManaAbility(p) {
			continue
		}
		if !p.Tapped || gameengine.HasSpeculativeTap(p) {
			attackers++
		}
	}
	if attackers == 0 {
		return false
	}
	return cost > gameengine.AvailableManaEstimate(gs, seat)-attackers
}

func hasManaAbility(p *gameengine.Permanent) bool {
	if p.Card == nil || p.Card.AST == nil {
		return false
	}
	for i := range p.Card.AST.Abilities {
		if gameengine.IsManaAbility(p, i) {
			return true
		}
	}
	return false
}
