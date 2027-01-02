package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// death_payoff.go — does a creature dying pay off for this seat?
//
// A sacrifice outlet that makes mana (Phyrexian Altar, Ashnod's Altar:
// "Sacrifice a creature: Add ...") is a mana ability, and the main-phase
// activation loop leaves mana abilities out (they resolve inline, tapped
// for costs). With a payoff for creatures dying on the battlefield
// (Zulaport Cutthroat, Blood Artist) the sacrifice itself is the point, and
// the loop offers it (tournament buildActivationOptions).

var deathPayoffRE = regexp.MustCompile(`whenever[^.]*\b(another|a)\b[^.]*creature[^.]*\bdies\b`)

var recursiveCreatureRE = regexp.MustCompile(`(cast this card from your graveyard|return this card from your graveyard|return ~ from your graveyard|persist|undying)`)

// SacrificeOutletUseful: sacrificing creatures for mana pays off for
// seatIdx: a death payoff is out, and either a creature can come back from
// the graveyard to be sacrificed again (Gravecrawler: "you may cast this
// card from your graveyard") or there are as many creatures as the lowest
// opponent's life (each death drains at least one). Otherwise the outlet
// would just throw the board away for mana.
func SacrificeOutletUseful(gs *GameState, seatIdx int) bool {
	if !DeathPayoffPresent(gs, seatIdx) {
		return false
	}
	creatures := 0
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p == nil || p.Card == nil || !p.IsCreature() {
			continue
		}
		creatures++
		if recursiveCreatureRE.MatchString(OracleTextLower(p.Card)) {
			return true
		}
	}
	// A creature in the graveyard that may be cast from there comes back
	// too (Gravecrawler after its first sacrifice).
	for _, c := range gs.Seats[seatIdx].Graveyard {
		if c != nil && CardHasTypeInZone(c, "graveyard", "creature") && recursiveCreatureRE.MatchString(OracleTextLower(c)) {
			return true
		}
	}
	lowest := -1
	for _, o := range gs.LivingOpponents(seatIdx) {
		if l := gs.Seats[o].Life; lowest < 0 || l < lowest {
			lowest = l
		}
	}
	return lowest > 0 && creatures >= lowest
}

// DeathPayoffPresent: seatIdx controls a permanent that triggers when
// another creature (or a creature it controls) dies.
func DeathPayoffPresent(gs *GameState, seatIdx int) bool {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return false
	}
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p == nil || p.Card == nil || p.PhasedOut {
			continue
		}
		ot := OracleTextLower(p.Card)
		if strings.Contains(ot, "dies") && deathPayoffRE.MatchString(ot) && !gs.HasLostAllAbilities(p) {
			return true
		}
	}
	return false
}

// SacrificeCreatureManaAbility: ability idx of perm is a mana ability whose
// cost sacrifices a creature (Phyrexian Altar).
func SacrificeCreatureManaAbility(perm *Permanent, idx int) bool {
	if perm == nil || perm.Card == nil || perm.Card.AST == nil || idx < 0 || idx >= len(perm.Card.AST.Abilities) {
		return false
	}
	act, ok := perm.Card.AST.Abilities[idx].(*gameast.Activated)
	if !ok || act.Cost.Sacrifice == nil || !IsManaAbility(perm, idx) {
		return false
	}
	base := act.Cost.Sacrifice.Base
	return base == "creature" || base == "another creature" || base == "a creature"
}
