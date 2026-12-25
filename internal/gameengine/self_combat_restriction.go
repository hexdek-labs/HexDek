package gameengine

import (
	"regexp"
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
// Only the bare wordings are recognised, plus the graveyard-count gate
// "can't attack [or block] unless there are N or more [permanent | Lesson]
// cards in your graveyard" (The Ancient One's Descend 8, River Serpent,
// Deep-Sea Terror, The Lion-Turtle), which is checked live. Other
// qualified ones ("can't be blocked by Walls", "as long as ...") are left
// alone.

type selfCombatRestrictions struct {
	cantBlock     bool
	cantBeBlocked bool
	cantAttack    bool
	// blockedOnlyByAll: "can't be blocked unless all creatures defending
	// player controls block it" (Tromokratis). A block is legal only when
	// every creature the defending player controls blocks it.
	blockedOnlyByAll bool
	// Qualified "can't be blocked by <X>" / "except by <X>" / "by more
	// than one creature" / "except by N or more creatures"
	// (self_block_filters.go).
	cantBeBlockedBy []blockerPred
	blockedOnlyBy   []blockerPred
	maxBlockers     int
	minBlockers     int
	// attackOnlyIfDefenderControls: "can't attack unless defending player
	// controls <X>" (self_attack_unless.go).
	attackOnlyIfDefenderControls func(*Permanent) bool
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
		if !ok || st.Modification == nil || st.Condition != nil {
			continue
		}
		kind := st.Modification.ModKind
		qualified := strings.HasPrefix(kind, "block_restriction_")
		if kind != "restriction" && kind != "parsed_tail" && !qualified {
			continue
		}
		raw := strings.TrimRight(strings.ToLower(strings.TrimSpace(st.Raw)), ".")
		if m := graveyardGateRE.FindStringSubmatch(raw); m != nil {
			n, ok := wordToInt(m[3])
			if ok && graveyardGateCount(gs, p.Controller, strings.TrimSpace(m[4])) < n {
				switch m[2] {
				case "attack or block":
					out.cantAttack, out.cantBlock = true, true
				case "attack":
					out.cantAttack = true
				case "block":
					out.cantBlock = true
				}
			}
			continue
		}
		if kind != "restriction" && !qualified {
			continue
		}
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
			case "can't be blocked unless all creatures defending player controls block it":
				out.blockedOnlyByAll = true
			default:
				if m := reAttackUnlessDefender.FindStringSubmatch(rest); m != nil {
					if p, ok := parseDefenderControlsPhrase(m[1]); ok {
						out.attackOnlyIfDefenderControls = p
					}
					break
				}
				addQualifiedBlockRestriction(&out, rest)
			}
			break
		}
	}
	return out
}

var graveyardGateRE = regexp.MustCompile(`^(?:descend \d+ - )?(this creature|~) can't (attack or block|attack|block) unless there are (\w+) or more (permanent |lesson )?cards in your graveyard$`)

// graveyardGateCount counts the cards in seat's graveyard that a
// "N or more [permanent | Lesson] cards" gate counts.
func graveyardGateCount(gs *GameState, seat int, kind string) int {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	n := 0
	for _, c := range gs.Seats[seat].Graveyard {
		if c == nil {
			continue
		}
		switch kind {
		case "permanent":
			if !cardIsPermanentType(c) {
				continue
			}
		case "lesson":
			if !cardHasSubtype(c, "lesson") {
				continue
			}
		}
		n++
	}
	return n
}
