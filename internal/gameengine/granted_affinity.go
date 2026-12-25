package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// granted_affinity.go — "Spells you cast have affinity for artifacts"
// (Sami, Wildcat Captain; tape r8 g705: Wake the Past paid 7 with two
// artifacts out, Toggo paid 3 with three). The exporter writes
// Static{grant_affinity, [spell types, counted type]}, which nothing read.
// Five corpus cards: ["", "artifacts"], ["artifact creature", "artifacts"],
// ["creature and planeswalker", "artifacts"], ["enchantment", "auras"],
// ["instant and sorcery", "creatures"].

// grantedAffinities returns one reduction for each grant_affinity static on
// a permanent seatIdx controls that applies to card. Each instance is its
// own reduction (CR 702.41b).
func grantedAffinities(gs *GameState, card *Card, seatIdx int) []CostModifier {
	if gs == nil || card == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return nil
	}
	var out []CostModifier
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p == nil || p.PhasedOut || p.Card == nil || p.Card.AST == nil {
			continue
		}
		for _, ab := range p.Card.AST.Abilities {
			st, ok := ab.(*gameast.Static)
			if !ok || st.Condition != nil || st.Modification == nil || st.Modification.ModKind != "grant_affinity" || len(st.Modification.Args) < 2 {
				continue
			}
			spellTypes, _ := st.Modification.Args[0].(string)
			counted, _ := st.Modification.Args[1].(string)
			if !grantedAffinityApplies(card, strings.ToLower(strings.TrimSpace(spellTypes))) {
				continue
			}
			counted = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(counted)), "s")
			if n := CountPermanentsByType(gs, seatIdx, counted); n > 0 {
				out = append(out, CostModifier{
					Kind:   CostModReduction,
					Amount: n,
					Source: p.Card.DisplayName() + " (affinity for " + counted + "s)",
				})
			}
		}
	}
	return out
}

// grantedAffinityApplies: "" is every spell; "X and Y" spells are spells
// that are X or Y; "artifact creature" spells have both types.
func grantedAffinityApplies(card *Card, spellTypes string) bool {
	if spellTypes == "" {
		return true
	}
	words := strings.FieldsFunc(spellTypes, func(r rune) bool { return r == ' ' || r == ',' })
	if strings.Contains(spellTypes, " and ") || strings.Contains(spellTypes, " or ") {
		for _, t := range words {
			if t != "and" && t != "or" && cardHasType(card, t) {
				return true
			}
		}
		return false
	}
	for _, t := range words {
		if !cardHasType(card, t) {
			return false
		}
	}
	return true
}
