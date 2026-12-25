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
	// "can't attack [or block] unless <game-state condition>"
	// (self_combat_gates.go).
	attackGates []combatGate
	blockGates  []combatGate
	// "can't block creatures with <X>" (Zurgo Bellstriker, Cyclops
	// Tyrant, Spitfire Handler): pred(gs, blocker, attacker) true means
	// this creature can't block that attacker. The roles are swapped
	// against cantBeBlockedBy because the phrase describes the attacker.
	cantBlockCreatures []blockerPred
}

var selfRestrictionSubjects = []string{"this creature ", "~ ", "this permanent ", "this vehicle "}

// selfSubjectsFor adds the card's own name forms to the generic subjects:
// the exporter keeps "rhonas can't attack ...", "zurgo can't block ..."
// for the Amonkhet gods and other legends.
func selfSubjectsFor(p *Permanent) []string {
	subs := selfRestrictionSubjects
	if p == nil || p.Card == nil {
		return subs
	}
	name := strings.ToLower(strings.TrimSpace(p.Card.Name))
	if i := strings.Index(name, " // "); i > 0 {
		name = name[:i]
	}
	if name == "" {
		return subs
	}
	out := append([]string(nil), subs...)
	out = append(out, name+" ")
	if i := strings.Index(name, ","); i > 0 {
		out = append(out, name[:i]+" ")
	}
	if i := strings.Index(name, " "); i > 0 && name[:i] != "the" {
		out = append(out, name[:i]+" ")
	}
	return out
}

// cantBlockCreaturesPrefix: "can't block creatures with power 2 or greater",
// "... with power greater than this creature's power".
const cantBlockCreaturesPrefix = "can't block "

// wanderingWolfRaw: "creatures with power less than this creature's power
// can't block it" (Wandering Wolf, Shrill Howler, Elusive Otter, ~11 cards).
const wanderingWolfRaw = "creatures with power less than this creature's power can't block it"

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
		// typed_spell_effect / parsed_tail carry a few restriction
		// wordings too (Rhonas, Zurgo, Bast); only the "unless" gates and
		// "can't block creatures with" are read from them, fail closed.
		loose := kind == "parsed_tail" || kind == "typed_spell_effect"
		if kind != "restriction" && !loose && !qualified {
			continue
		}
		raw := strings.TrimRight(strings.ToLower(strings.TrimSpace(st.Raw)), ".")
		if raw == wanderingWolfRaw && kind == "restriction" {
			out.cantBeBlockedBy = append(out.cantBeBlockedBy, func(gs *GameState, a, b *Permanent) bool {
				return gs.PowerOf(b) < gs.PowerOf(a)
			})
			continue
		}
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
		if loose {
			for _, subj := range selfSubjectsFor(p) {
				if rest, ok := strings.CutPrefix(raw, subj); ok {
					if !addCombatGate(&out, rest) {
						addCantBlockCreatures(&out, rest)
					}
					break
				}
			}
			continue
		}
		for _, subj := range selfSubjectsFor(p) {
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
				if addCombatGate(&out, rest) || addCantBlockCreatures(&out, rest) {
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

// addCantBlockCreatures records "can't block creatures with <X>"; it reports
// whether rest had that shape and parsed.
func addCantBlockCreatures(out *selfCombatRestrictions, rest string) bool {
	phrase, ok := strings.CutPrefix(rest, cantBlockCreaturesPrefix)
	if !ok || !strings.HasPrefix(phrase, "creatures with ") {
		return false
	}
	if phrase == "creatures with power greater than this creature's power" {
		phrase = "creatures with greater power"
	}
	pred, ok := parseBlockerPhrase(phrase)
	if !ok {
		return false
	}
	out.cantBlockCreatures = append(out.cantBlockCreatures, pred)
	return true
}

// blockerMayBlockAttacker applies the blocker's own "can't block creatures
// with <X>" and "can't block unless <cond>" to one attacker.
func blockerMayBlockAttacker(gs *GameState, r selfCombatRestrictions, blocker, attacker *Permanent) bool {
	for _, p := range r.cantBlockCreatures {
		// The phrase describes the attacker: pass it as the "blocker"
		// argument the phrase predicates read, and this creature as the
		// reference creature ("greater power" than this one).
		if p(gs, blocker, attacker) {
			return false
		}
	}
	return blockGatesAllow(gs, r, blocker, attacker.Controller)
}
