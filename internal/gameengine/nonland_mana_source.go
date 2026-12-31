package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// nonland_mana_source.go — mana creatures and other nonland, non-artifact
// mana sources.
//
// The tournament pilot funds spells by tapping its mana base into the pool
// (tapAllManaSources) and funds responses the same way (fundResponseMana).
// Both tapped lands (TapLandForMana) and mana artifacts (ApplyArtifactMana)
// and nothing else, and the AI's activation enumerator skips mana abilities
// because "they resolve inline". So Llanowar Elves, Birds of Paradise,
// Elvish Archdruid, Priest of Titania, Noble Hierarch, Selvala and every
// other mana creature never made mana in a simulated game.
//
// TapNonlandManaSource taps such a permanent for a mana ability whose only
// cost is {T} (CR 605.1a mana ability; CR 605.3a it doesn't use the stack),
// through ActivateAbility so the ability's own effect, stax checks and
// summoning sickness (CR 302.6) apply. Abilities with any other cost
// (mana, sacrifice, life, discard, counters) are left to deliberate play.

// FreeTapManaAbilityIndex returns the AST index of p's first mana ability
// whose whole cost is {T}, or -1. An ability inside a leveler or Class band
// counts only while p is in that band (CR 711.2a: "As long as this creature
// has at least N1 level counters on it, but no more than N2 ..., it has
// [abilities]"); Joraga Treespeaker's "LEVEL 1-4 {T}: Add {G}{G}" is not an
// ability of a level-0 Joraga.
func FreeTapManaAbilityIndex(p *Permanent) int {
	if p == nil || p.Card == nil || p.Card.AST == nil {
		return -1
	}
	lo, hi, inBand := 0, -1, false
	for i, ab := range p.Card.AST.Abilities {
		if st, ok := ab.(*gameast.Static); ok && st.Modification != nil && st.Modification.ModKind == "class_level_band" {
			lo, hi = parseBandArgs(st.Modification.Args)
			inBand = true
			continue
		}
		act, ok := ab.(*gameast.Activated)
		if !ok || !freeTapCost(act.Cost) {
			continue
		}
		if inBand && !permanentInLevelBand(p, lo, hi) {
			continue
		}
		if IsManaAbility(p, i) {
			return i
		}
	}
	return -1
}

// permanentInLevelBand: p's level (level counters, or a Class's level) is
// within [lo, hi]; hi < 0 is open-ended.
func permanentInLevelBand(p *Permanent, lo, hi int) bool {
	lvl := p.Counters["level"]
	if p.Flags != nil && p.Flags["class_level"] > lvl {
		lvl = p.Flags["class_level"]
	}
	return lvl >= lo && (hi < 0 || lvl <= hi)
}

func freeTapCost(c gameast.Cost) bool {
	return c.Tap && !c.Untap && (c.Mana == nil || len(c.Mana.Symbols) == 0) &&
		c.Sacrifice == nil && c.Discard == nil && c.PayLife == nil &&
		!c.ExileSelf && !c.ReturnSelfToHand && c.RemoveCountersN == nil &&
		c.RemoveCountersKnd == "" && extraIsOnlyLiftedSymbols(c.Extra)
}

// labelOnlyCostRE: an Extra entry that is only an ability-word label and a
// symbol run ("vivid - {t}", Bloom Tender). The loader lifts the symbols
// into Cost.Tap / Cost.Mana and keeps the entry for label readers, so it
// carries no further cost.
var labelOnlyCostRE = regexp.MustCompile(`^(?:[^{}:]+? - )?(?:\{[^}]+\})+$`)

func extraIsOnlyLiftedSymbols(extra []string) bool {
	for _, e := range extra {
		if !labelOnlyCostRE.MatchString(strings.ToLower(strings.TrimSpace(e))) {
			return false
		}
	}
	return true
}

// TapNonlandManaSource taps a nonland, non-artifact-only permanent seat
// controls for its free {T} mana ability. Lands and mana artifacts have
// their own tap paths. Returns whether it tapped and made mana.
func TapNonlandManaSource(gs *GameState, seat *Seat, p *Permanent) bool {
	if gs == nil || seat == nil || p == nil || p.Card == nil || p.Tapped || p.PhasedOut ||
		p.Controller != seat.Idx || p.IsLand() || IsArtifactOnly(p) {
		return false
	}
	if p.Flags != nil && p.Flags["face_down"] != 0 {
		return false
	}
	idx := FreeTapManaAbilityIndex(p)
	if idx < 0 && !HasGrantedManaAbility(gs, p) {
		return false
	}
	if p.IsCreature() && p.SummoningSick && !gs.HasKeywordOf(p, "haste") {
		return false
	}
	if idx < 0 {
		// #1297: a "{T}: Add ..." ability another permanent grants it
		// (Cryptolith Rite, Paradise Mantle, Tyvar Kell, ...).
		if grantedManaSuppressed(gs, seat.Idx, p) {
			return false
		}
		return tapForGrantedMana(gs, seat, p)
	}
	if supp := StaxCheck(gs, seat.Idx, p, idx); supp.Suppressed {
		return false
	}
	before := EnsureTypedPool(seat).Total()
	if err := ActivateAbility(gs, seat.Idx, p, idx, nil); err != nil {
		return false
	}
	return p.Tapped && EnsureTypedPool(seat).Total() > before
}
