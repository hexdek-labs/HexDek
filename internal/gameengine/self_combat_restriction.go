package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// self_combat_restriction.go — a creature's own printed "This creature
// can't block." / "This creature can't be blocked." / "This creature can't
// attack or block." (Invisible Stalker, Phantom Warrior, Gravecrawler,
// Bloodbraid Marauder, ~146 prod cards).
//
// The exporter files these as a Static restriction Modification (args
// "cant_block" / "unblockable" / ...). The only consumer was the effect
// resolver, which runs when a spell or ability resolves; a permanent's
// static never resolves, so the restriction did nothing: Phantom Warrior
// was blocked and Gravecrawler blocked. Read the static through the layer
// system (AbilitiesOf, so "loses all abilities" removes it) at the
// combat-legality chokepoints.
//
// Only the bare wordings are recognised. Qualified ones ("can't be blocked
// by Walls", "can't block unless ...", "as long as ...") are left alone.

type selfCombatRestrictions struct {
	cantBlock     bool
	cantBeBlocked bool
	cantAttack    bool
}

var selfRestrictionSubjects = []string{"this creature ", "~ ", "this permanent ", "this vehicle "}

func selfCombatRestrictionsOf(gs *GameState, p *Permanent) selfCombatRestrictions {
	var out selfCombatRestrictions
	if p == nil || p.Card == nil {
		return out
	}
	var abs []gameast.Ability
	if gs != nil {
		abs = gs.AbilitiesOf(p)
	} else if p.Card.AST != nil {
		abs = p.Card.AST.Abilities
	}
	for _, ab := range abs {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "restriction" || st.Condition != nil {
			continue
		}
		raw := strings.TrimRight(strings.ToLower(strings.TrimSpace(st.Raw)), ".")
		for _, subj := range selfRestrictionSubjects {
			rest, ok := strings.CutPrefix(raw, subj)
			if !ok {
				continue
			}
			switch rest {
			case "can't block":
				out.cantBlock = true
			case "can't be blocked":
				out.cantBeBlocked = true
			case "can't attack or block":
				out.cantAttack, out.cantBlock = true, true
			case "can't attack":
				out.cantAttack = true
			}
			break
		}
	}
	return out
}
