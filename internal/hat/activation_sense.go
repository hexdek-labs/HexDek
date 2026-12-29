package hat

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// activation_sense.go: activations that only waste mana or permanents are not
// offered to any player: mana spent in one's own upkeep, a land animated when
// it can't attack, creatures fed to a small effect.

// ActivationIsUseful is false for activations no player would make.
func ActivationIsUseful(gs *gameengine.GameState, p *gameengine.Permanent, abilityIdx int) bool {
	if p.Card.AST != nil && abilityIdx >= 0 && abilityIdx < len(p.Card.AST.Abilities) {
		if act, ok := p.Card.AST.Abilities[abilityIdx].(*gameast.Activated); ok {
			raw := strings.ToLower(act.Raw)
			// "Return this card from your graveyard ..." works only there.
			if strings.Contains(raw, "return this card from your graveyard") {
				return false
			}
			mana := gameengine.AbilityManaValue(p, abilityIdx)
			// Mana spent in one's own upkeep is missing in the main phase.
			if mana > 0 && gs.Active == p.Controller && gs.Phase == "beginning" && len(gs.Stack) == 0 {
				return false
			}
			// "{3}: Untap Basalt Monolith" only turns its mana around.
			if strings.HasPrefix(raw, "{3}: untap this artifact") {
				return false
			}
			// A land becomes a creature to attack, with mana nothing else needs.
			if p.IsLand() && mana > 0 && strings.Contains(raw, "until end of turn") && strings.Contains(raw, "creature") {
				if gs.Active != p.Controller || gs.Step != "precombat_main" || p.IsCreature() || p.SummoningSick || hasCastableCard(gs, p.Controller) {
					return false
				}
			}
			if act.Cost.Sacrifice != nil && strings.Contains(raw, "creature:") && !strings.Contains(raw, "sacrifice this") {
				if !worthSacrificing(gs, p, act) {
					return false
				}
			}
		}
	}
	return gameengine.ActivationHintOK(gs, p, abilityIdx)
}

// hasCastableCard reports whether seat holds a spell it could pay for.
func hasCastableCard(gs *gameengine.GameState, seat int) bool {
	mana := gameengine.AvailableManaEstimate(gs, gs.Seats[seat])
	for _, c := range append(append([]*gameengine.Card(nil), gs.Seats[seat].Hand...), gs.Seats[seat].CommandZone...) {
		if c != nil && !cardHasType(c, "land") && gameengine.CalculateTotalCost(gs, c, seat) <= mana {
			return true
		}
	}
	return false
}

// worthSacrificing keeps players from feeding their board to small effects:
// fodder is a cheap creature that can come back from the graveyard. An effect
// that grows with the creature's power (Jarad) may take a strong one.
func worthSacrificing(gs *gameengine.GameState, src *gameengine.Permanent, act *gameast.Activated) bool {
	for _, v := range gameengine.FindSacrificeVictims(gs, src.Controller, src, act) {
		if v == nil || gameengine.IsCommanderCard(gs, v.Owner, v.Card) {
			return false
		}
		if !v.IsToken() && gameengine.ManaCostOf(v.Card) <= 2 && strings.Contains(gameengine.OracleTextLower(v.Card), "from your graveyard") {
			continue
		}
		if !strings.Contains(strings.ToLower(act.Raw), "sacrificed creature's power") {
			return false
		}
		n, kills := gs.PowerOf(v), false
		for _, o := range gs.LivingOpponents(src.Controller) {
			kills = kills || gs.Seats[o].Life <= n
		}
		if !kills && n < gameengine.ManaCostOf(v.Card)+2 {
			return false
		}
	}
	return true
}
