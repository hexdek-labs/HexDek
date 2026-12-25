package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// its_controller_life.go — "Destroy target artifact or enchantment. Its
// controller gains 4 life." (Nature's Claim, tape r7 g606 #2270-2272).
//
// The second sentence exports as Modification{its_controller_life,
// ["gains"|"loses", N]}, which had no case anywhere, so the life change
// never happened. About twenty cards use it: Nature's Claim, Oust, Last
// Breath, Lay Down Arms (gain); Vapor Snag, Bitter Downfall, Hideous End,
// Undermine, Countersquall, Psychic Barrier, Despoil (lose); and the
// loyalty abilities Ajani, Inspiring Leader −3 and Liliana, Death Mage −3.
//
// "Its controller" is the controller of the object the earlier sentence
// acted on (effect_chain.go, last known information), or of the spell it
// countered.

// itsControllerLifeEffect returns the effect for an its_controller_life
// static, or nil when it isn't one.
func itsControllerLifeEffect(st *gameast.Static) gameast.Effect {
	if st == nil || st.Condition != nil || st.Modification == nil || st.Modification.ModKind != "its_controller_life" {
		return nil
	}
	return &gameast.ModificationEffect{ModKind: st.Modification.ModKind, Args: st.Modification.Args}
}

func resolveItsControllerLife(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	if gs == nil || e == nil || len(e.Args) < 2 {
		return false
	}
	verb := strings.ToLower(strings.TrimSpace(modArgString(e.Args, 0)))
	n := 0
	switch v := e.Args[1].(type) {
	case int:
		n = v
	case float64:
		n = int(v)
	}
	if n <= 0 {
		return false
	}
	seat := -1
	if ch := currentChain(gs); ch != nil && ch.counteredSeat > 0 {
		seat = ch.counteredSeat - 1
	} else if obj, ok := chainStatObject(gs, src, "referent"); ok && obj.perm != nil {
		seat = obj.perm.Controller
	}
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil || gs.Seats[seat].Lost {
		return false
	}
	switch verb {
	case "gains", "gain":
		GainLife(gs, seat, n, sourceName(src))
	case "loses", "lose":
		LoseLife(gs, seat, n, sourceName(src))
	default:
		return false
	}
	return true
}
