package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// reanimate_cast_gate.go — a spell whose body returns "target <type> card"
// from a graveyard to the battlefield needs such a card to be cast (CR
// 601.2c). Reanimate (tape r7 g601, g603) and Unearth (g606) were cast
// with no creature card in any graveyard and resolved doing nothing. The
// announcement-target gate (requiredCastTargetsExist) doesn't enumerate
// graveyard cards for a Reanimate node, so this reads the node plus its
// printed sentence ("from a graveyard" / "from your graveyard", "with
// mana value N or less").

var reanimateCastMVRE = regexp.MustCompile(`with mana value (\d+) or (less|greater)`)

// reanimateCastTargetsExist reports false when some targeted Reanimate
// sentence of card's spell body has no legal graveyard card.
func reanimateCastTargetsExist(gs *GameState, seatIdx int, card *Card) bool {
	if gs == nil || card == nil || card.AST == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return true
	}
	for _, ab := range card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || len(st.Modification.Args) == 0 {
			continue
		}
		if st.Modification.ModKind != "typed_spell_effect" && st.Modification.ModKind != "spell_effect" {
			continue
		}
		r, ok := st.Modification.Args[0].(*gameast.Reanimate)
		if !ok || r == nil || !r.Query.Targeted {
			continue
		}
		if !reanimateTargetCardExists(gs, seatIdx, r, strings.ToLower(st.Raw)) {
			return false
		}
	}
	return true
}

func reanimateTargetCardExists(gs *GameState, seatIdx int, r *gameast.Reanimate, raw string) bool {
	base := strings.ToLower(strings.TrimSpace(r.Query.Base))
	switch base {
	case "creature", "artifact", "enchantment", "land", "planeswalker", "permanent":
	default:
		return true // a shape this gate doesn't read: never refuse
	}
	ownOnly := strings.Contains(raw, "from your graveyard")
	mvOp, mvN := "", 0
	if m := reanimateCastMVRE.FindStringSubmatch(raw); m != nil {
		mvN, _ = strconv.Atoi(m[1])
		mvOp = m[2]
	}
	for i, s := range gs.Seats {
		if s == nil || (ownOnly && i != seatIdx) {
			continue
		}
		for _, c := range s.Graveyard {
			if c == nil {
				continue
			}
			if base == "permanent" {
				if cardHasType(c, "instant") || cardHasType(c, "sorcery") {
					continue
				}
			} else if !cardHasType(c, base) {
				continue
			}
			if mvOp != "" {
				mv := manaCostOf(c)
				if (mvOp == "less" && mv > mvN) || (mvOp == "greater" && mv < mvN) {
					continue
				}
			}
			return true
		}
	}
	return false
}
