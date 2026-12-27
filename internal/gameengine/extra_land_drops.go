package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// extra_land_drops.go — tape r19 g1803: Cyclonic Rift returned Aesi,
// Tyrant of Gyre Strait to its owner's hand and Aesi was never recast, yet
// its controller kept playing two lands a turn.
//
// "You may play an additional land on each of your turns" is a static
// ability: it applies only while its permanent is on the battlefield. The
// per_card ETB handlers of Aesi, Dryad of the Ilysian Grove, The Gitrog
// Monster, Thalia and The Gitrog Monster and Flubs, the Fool added one to
// a persistent seat counter as the permanent entered and nothing took it
// back, so the extra land play outlived the permanent (and a flicker added
// another). Every other card with the ability (Exploration, Azusa, Oracle
// of Mul Daya, Wayward Swordtooth, Mina and Denn, Case of the Locked
// Hothouse, ...) granted nothing: the parser's extra_land_per_turn /
// extra_land_typed node had no reader.
//
// StaticExtraLandDrops derives the count from the battlefield each time
// the land-play gate asks, so it ends the moment the permanent leaves.

// StaticExtraLandDrops is the number of additional land plays the seat's
// permanents' static abilities grant on its turn.
func StaticExtraLandDrops(gs *GameState, seatIdx int) int {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return 0
	}
	n := 0
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut || p.Controller != seatIdx {
			continue
		}
		for _, ab := range p.Card.AST.Abilities {
			st, ok := ab.(*gameast.Static)
			if !ok || st.Modification == nil || st.Condition != nil {
				continue
			}
			n += extraLandModCount(st.Modification.ModKind, st.Modification.Args)
		}
	}
	return n
}

// extraLandModCount reads an extra_land_per_turn / extra_land_typed node
// ("an additional land" = 1, "two additional lands" = 2), directly or as
// the body of a typed_spell_effect.
func extraLandModCount(kind string, args []interface{}) int {
	switch kind {
	case "extra_land_per_turn", "extra_land_typed":
		if len(args) > 0 {
			if v, ok := asInt(args[0]); ok && v > 0 {
				return v
			}
		}
		return 1
	case "typed_spell_effect":
		total := 0
		for _, a := range args {
			switch m := a.(type) {
			case *gameast.Modification:
				total += extraLandModCount(m.ModKind, m.Args)
			case *gameast.ModificationEffect:
				total += extraLandModCount(m.ModKind, m.Args)
			}
		}
		return total
	}
	return 0
}
