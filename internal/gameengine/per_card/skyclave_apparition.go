package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Skyclave Apparition — {1}{W}{W} Creature — Kor Spirit 2/2.
//
//	When this creature enters, exile up to one target nonland, nontoken
//	permanent you don't control with mana value 4 or less.
//	When this creature leaves the battlefield, the exiled card's owner
//	creates an X/X blue Illusion creature token, where X is the mana value
//	of the exiled card.
//
// The exported ETB filter keeps only "nonland" (no "nontoken", no "you
// don't control", no mana value cap), and the leaves-the-battlefield
// sentence is an untyped_effect nothing resolves: tape r16 g1503 #1498
// (Skyclave died with a Nazgûl under it and S2 never got a 3/3 Illusion).
// The ETB is implemented here (OwnsETBTrigger) so the exiled card is
// remembered on the Apparition, and the leaves trigger makes the token.

const (
	skyclaveName       = "Skyclave Apparition"
	skyclaveXFlag      = "skyclave_exiled_mv_plus1"
	skyclaveOwnerFlag  = "skyclave_exiled_owner_plus1"
	skyclaveMaxManaVal = 4
)

func init() {
	registerSkyclaveApparition(Global())
	AddResetHook(registerSkyclaveApparition)
}

func registerSkyclaveApparition(r *Registry) {
	r.OnETB(skyclaveName, skyclaveETB)
	r.OwnsETBTrigger(skyclaveName)
	r.OnTriggerIf(skyclaveName, "permanent_ltb", skyclaveLeaves, skyclaveLeavesTriggers)
}

func skyclaveETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	var best *gameengine.Permanent
	bestMV := -1
	for _, opp := range gs.Opponents(perm.Controller) {
		s := gs.Seats[opp]
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.Card == nil || p.PhasedOut || p.IsLand() || p.IsToken() {
				continue
			}
			mv := cardCMC(p.Card)
			if mv > skyclaveMaxManaVal || !gameengine.CanBeTargetedBy(gs, p, perm.Controller) {
				continue
			}
			if mv > bestMV || (mv == bestMV && best != nil && p.Power() > best.Power()) {
				best, bestMV = p, mv
			}
		}
	}
	if best == nil {
		emit(gs, "skyclave_apparition_etb", skyclaveName, map[string]interface{}{"seat": perm.Controller, "exiled": ""})
		return
	}
	owner := best.Card.Owner
	name := best.Card.DisplayName()
	if !gameengine.ExilePermanent(gs, best, perm) {
		return
	}
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	perm.Flags[skyclaveXFlag] = bestMV + 1
	perm.Flags[skyclaveOwnerFlag] = owner + 1
	emit(gs, "skyclave_apparition_etb", skyclaveName, map[string]interface{}{
		"seat": perm.Controller, "exiled": name, "mana_value": bestMV,
	})
}

func skyclaveLeavesTriggers(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
	if perm == nil || ctx == nil || perm.Flags == nil {
		return false
	}
	leaving, _ := ctx["perm"].(*gameengine.Permanent)
	return leaving == perm && perm.Flags[skyclaveXFlag] > 0 && perm.Flags[skyclaveOwnerFlag] > 0
}

func skyclaveLeaves(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || perm.Flags == nil {
		return
	}
	x := perm.Flags[skyclaveXFlag] - 1
	owner := perm.Flags[skyclaveOwnerFlag] - 1
	if x < 0 || owner < 0 || owner >= len(gs.Seats) {
		return
	}
	delete(perm.Flags, skyclaveXFlag)
	delete(perm.Flags, skyclaveOwnerFlag)
	mintTokens(gs, owner, 1, perm, false, func() *gameengine.Card {
		return &gameengine.Card{
			Name:          "Illusion Token",
			Owner:         owner,
			Types:         []string{"token", "creature", "illusion"},
			Colors:        []string{"U"},
			BasePower:     x,
			BaseToughness: x,
		}
	})
	emit(gs, "skyclave_apparition_illusion", skyclaveName, map[string]interface{}{
		"owner": owner, "x": x,
	})
}
