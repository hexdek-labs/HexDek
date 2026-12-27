package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// self_attack_unless.go — #1442: "This creature can't attack unless
// defending player controls an Island" (Sea Serpent and ~30 other cards:
// Islands, Swamps, Mountains, Forests, a blue permanent, an enchantment,
// ...). The static was read by nothing, so a Sea Serpent attacked anyone.
// It may attack only a player who controls a matching permanent, and it
// can't attack at all when no opponent does.
//
// Only simple object phrases are recognised: a single type or subtype
// word, "<color> permanent|creature", or an "or" list of those. Anything
// else ("a creature with flying", "a snow land") leaves the restriction
// off, as before.

var reAttackUnlessDefender = regexp.MustCompile(`^can't attack unless defending player controls (.+)$`)

var attackUnlessColorWord = map[string]string{
	"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G",
}

// parseDefenderControlsPhrase turns "an island", "a blue permanent", "an
// island or a swamp" into a permanent predicate.
func parseDefenderControlsPhrase(phrase string) (func(*Permanent) bool, bool) {
	var preds []func(*Permanent) bool
	for _, part := range strings.Split(phrase, " or ") {
		words := strings.Fields(strings.TrimSpace(part))
		if len(words) > 0 && (words[0] == "a" || words[0] == "an") {
			words = words[1:]
		}
		var p func(*Permanent) bool
		switch len(words) {
		case 1:
			p = defenderObjectPred(words[0])
		case 2:
			letter, ok := attackUnlessColorWord[words[0]]
			if !ok || (words[1] != "permanent" && words[1] != "creature") {
				return nil, false
			}
			creature := words[1] == "creature"
			p = func(q *Permanent) bool {
				return q.Card != nil && CardHasColor(q.Card, letter) && (!creature || q.IsCreature())
			}
		}
		if p == nil {
			return nil, false
		}
		preds = append(preds, p)
	}
	if len(preds) == 0 {
		return nil, false
	}
	return func(q *Permanent) bool {
		for _, p := range preds {
			if p(q) {
				return true
			}
		}
		return false
	}, true
}

func defenderObjectPred(word string) func(*Permanent) bool {
	switch word {
	case "creature":
		return func(q *Permanent) bool { return q.IsCreature() }
	case "artifact":
		return func(q *Permanent) bool { return q.IsArtifact() }
	case "enchantment":
		return func(q *Permanent) bool { return q.IsEnchantment() }
	case "land":
		return func(q *Permanent) bool { return q.IsLand() }
	case "planeswalker":
		return func(q *Permanent) bool { return q.IsPlaneswalker() }
	case "permanent":
		return func(q *Permanent) bool { return true }
	}
	if _, isColor := attackUnlessColorWord[word]; isColor {
		return nil
	}
	sub := word
	return func(q *Permanent) bool { return q.Card != nil && cardHasSubtype(q.Card, sub) }
}

// attackAllowedAgainst reports whether p may attack defender under its own
// "can't attack unless defending player controls ..." static.
func attackAllowedAgainst(gs *GameState, r selfCombatRestrictions, p *Permanent, defender int) bool {
	if !attackGatesAllow(gs, r, p, defender) {
		return false
	}
	if r.attackOnlyIfDefenderControls == nil {
		return true
	}
	if gs == nil || defender < 0 || defender >= len(gs.Seats) || gs.Seats[defender] == nil {
		return false
	}
	for _, q := range gs.Seats[defender].Battlefield {
		if q != nil && !q.PhasedOut && r.attackOnlyIfDefenderControls(q) {
			return true
		}
	}
	return false
}

// filterAttackUnlessDefenders narrows a defender pool to the players p may
// attack. Creatures without the restriction pass through unchanged.
func filterAttackUnlessDefenders(gs *GameState, p *Permanent, opps []int) []int {
	opps = filterCantAttackSeats(p, opps)
	r := selfCombatRestrictionsOf(gs, p)
	if r.attackOnlyIfDefenderControls == nil && len(r.attackGates) == 0 {
		return opps
	}
	out := make([]int, 0, len(opps))
	for _, d := range opps {
		if attackAllowedAgainst(gs, r, p, d) {
			out = append(out, d)
		}
	}
	return out
}

// CantAttackSeatFlag is the per-permanent flag a "can't attack you"
// restriction stamps: Flags[CantAttackSeatFlag(n)] > 0 means p can't attack
// seat n. Varchild, Betrayer of Kjeldor's "Survivors your opponents control
// ... can't attack you" sets it on each Survivor (tape r20 g1905 #436-#448:
// five Survivors attacked Varchild's controller and took the monarchy).
func CantAttackSeatFlag(seat int) string { return "cant_attack_seat_" + strconv.Itoa(seat) }

// filterCantAttackSeats drops the seats p is forbidden to attack.
func filterCantAttackSeats(p *Permanent, opps []int) []int {
	if p == nil || p.Flags == nil {
		return opps
	}
	out := make([]int, 0, len(opps))
	for _, d := range opps {
		if p.Flags[CantAttackSeatFlag(d)] == 0 {
			out = append(out, d)
		}
	}
	return out
}
