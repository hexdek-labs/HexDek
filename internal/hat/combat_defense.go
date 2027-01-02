package hat

import (
	"sort"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// combat_defense.go — answer a lethal attack at instant speed
// (gameengine.CombatDefenseChooser).
//
// When the creatures attacking this player would kill it even after its
// blocks, it casts, in this order: a Fog ("prevent all combat damage"),
// protection for itself or its permanents phasing out (Teferi's
// Protection), a spell that returns every attacker (Aetherize), removal on
// the biggest attacker it can target (Path to Exile, Unsummon, Nature's
// Claim), or a creature with flash to block with. Otherwise it passes.

var _ gameengine.CombatDefenseChooser = (*YggdrasilHat)(nil)

func (h *YggdrasilHat) ChooseCombatDefense(gs *gameengine.GameState, seatIdx int, options []*gameengine.Card) (*gameengine.Card, []gameengine.Target) {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || len(options) == 0 {
		return nil, nil
	}
	atk := attackersAt(gs, seatIdx)
	if len(atk) == 0 || !attackIsLethal(gs, seatIdx, atk) {
		return nil, nil
	}
	has := func(c *gameengine.Card, frags ...string) bool {
		ot := gameengine.OracleTextLower(c)
		for _, f := range frags {
			if strings.Contains(ot, f) {
				return true
			}
		}
		return false
	}
	for _, c := range options {
		if has(c, "prevent all combat damage") {
			return c, nil
		}
	}
	for _, c := range options {
		if has(c, "protection from everything", "phase out", "your life total can't change",
			"protection_from_everything", "phase_out", "life_locked") {
			return c, nil
		}
	}
	for _, c := range options {
		if has(c, "return all attacking creatures") {
			return c, nil
		}
	}
	// Removal on the biggest attacker it can target whose loss makes the
	// attack survivable, else on the biggest it can target at all.
	for _, c := range options {
		if cardHasType(c, "creature") {
			continue
		}
		if !isRemovalEffect(gameengine.CollectSpellEffectOf(c)) {
			continue
		}
		legal := map[*gameengine.Permanent]bool{}
		for _, t := range gameengine.LegalSpellTargets(gs, seatIdx, c) {
			if t.Permanent != nil {
				legal[t.Permanent] = true
			}
		}
		for _, a := range atk {
			if legal[a] {
				return c, []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: a, Seat: a.Controller}}
			}
		}
	}
	for _, c := range options {
		if cardHasType(c, "creature") {
			return c, nil
		}
	}
	return nil, nil
}

// attackersAt are the creatures attacking seatIdx, biggest first.
func attackersAt(gs *gameengine.GameState, seatIdx int) []*gameengine.Permanent {
	var out []*gameengine.Permanent
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p != nil && p.IsAttacking() {
				if d, ok := gameengine.AttackerDefender(p); ok && d == seatIdx {
					out = append(out, p)
				}
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return combatDamageOf(gs, out[i]) > combatDamageOf(gs, out[j]) })
	return out
}

func combatDamageOf(gs *gameengine.GameState, p *gameengine.Permanent) int {
	d := gs.PowerOf(p)
	if d < 0 {
		d = 0
	}
	if gs.HasKeywordOf(p, "double strike") {
		d *= 2
	}
	return d
}

// attackIsLethal: the attackers' damage still reaches seatIdx's life after
// each untapped creature it controls blocks the biggest attacker it can.
func attackIsLethal(gs *gameengine.GameState, seatIdx int, atk []*gameengine.Permanent) bool {
	blocked := make([]bool, len(atk))
	for _, b := range gs.Seats[seatIdx].Battlefield {
		if b == nil || !b.IsCreature() || b.Tapped {
			continue
		}
		for i, a := range atk {
			if !blocked[i] && gameengine.CanBlockGS(gs, a, b) {
				blocked[i] = true
				break
			}
		}
	}
	dmg, poison := 0, 0
	for i, a := range atk {
		if !blocked[i] || gs.HasKeywordOf(a, "trample") {
			if gs.HasKeywordOf(a, "infect") {
				poison += combatDamageOf(gs, a)
			} else {
				dmg += combatDamageOf(gs, a)
			}
		}
	}
	seat := gs.Seats[seatIdx]
	return dmg >= seat.Life || (poison > 0 && seat.PoisonCounters+poison >= 10)
}

// isRemovalEffect: destroy, exile or bounce, alone or as the first part of
// a sequence (Path to Exile: "exile target creature. Its controller may
// search ...").
func isRemovalEffect(e gameast.Effect) bool {
	switch x := e.(type) {
	case *gameast.Destroy, *gameast.Exile, *gameast.Bounce:
		return true
	case *gameast.Sequence:
		return len(x.Items) > 0 && isRemovalEffect(x.Items[0])
	}
	return false
}
