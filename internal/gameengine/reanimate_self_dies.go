package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// reanimate_self_dies.go — "When this creature dies, if it was a creature,
// return it to the battlefield under its owner's control. It's an
// enchantment. (It's not a creature.)" (Enduring Vitality, Curiosity,
// Innocence, Tenacity, Courage).
//
// The exporter writes the return as Reanimate{base: that_thing, from_zone:
// exile}. resolveReanimate searched the controller's graveyard with that
// filter and matched nothing, so the creature stayed dead. "It" is the
// card the trigger's source was, now in its owner's graveyard. The
// "It's an enchantment" rider (a separate Static the engine never read)
// makes the returned permanent stop being a creature (CR 603.10, 613.1d).

const flagReturnedNotACreature = "returned_not_a_creature"

// returnSelfDiesCard is the dies-trigger "return it" card: the source's
// card (or, for an observer, the event creature's card) when it is in its
// owner's graveyard; nil otherwise.
func returnSelfDiesCard(gs *GameState, src *Permanent) *Card {
	inGraveyard := func(c *Card) bool {
		return c != nil && c.Owner >= 0 && c.Owner < len(gs.Seats) && gs.Seats[c.Owner] != nil && cardInGraveyard(gs.Seats[c.Owner], c)
	}
	if inGraveyard(src.Card) {
		return src.Card
	}
	if ep := eventObjectOther(gs, src); ep != nil && inGraveyard(ep.Card) {
		return ep.Card
	}
	return nil
}

// resolveReanimateThatThing handles Reanimate{base: that_thing} whose card
// is in a graveyard. Reports false when it does not apply (the caller's
// other paths run).
func resolveReanimateThatThing(gs *GameState, src *Permanent, e *gameast.Reanimate) bool {
	if gs == nil || src == nil || e == nil || e.Query.Base != "that_thing" {
		return false
	}
	c := returnSelfDiesCard(gs, src)
	if c == nil {
		return false
	}
	seat := src.Controller
	if e.Controller == "owner" {
		seat = c.Owner
	}
	if !reanimateFrom(gs, src, c.Owner, seat, c, e.Destination == "battlefield_tapped") {
		reportEffectOutcome(gs, false)
		return true
	}
	if cardSaysItsAnEnchantment(c) {
		for _, p := range gs.Seats[seat].Battlefield {
			if p != nil && p.Card == c {
				registerNotACreature(gs, p)
				break
			}
		}
	}
	reportEffectOutcome(gs, true)
	return true
}

func cardSaysItsAnEnchantment(c *Card) bool {
	if c == nil || c.AST == nil {
		return false
	}
	for _, ab := range c.AST.Abilities {
		if st, ok := ab.(*gameast.Static); ok && st.Modification != nil &&
			st.Modification.ModKind == "is_enchantment_rider" &&
			strings.TrimSuffix(strings.ToLower(strings.TrimSpace(st.Raw)), ".") == "it's an enchantment" {
			return true
		}
	}
	return false
}

// registerNotACreature makes p stop being a creature for as long as it
// stays on the battlefield: the creature-type suppression flag read by
// both IsCreature and the layer-4 pass (creature_type_suppression_r107.go).
// A new object after it leaves, so the flag goes with it.
func registerNotACreature(gs *GameState, p *Permanent) {
	if p.Flags == nil {
		p.Flags = map[string]int{}
	}
	p.Flags[flagReturnedNotACreature] = 1
	gs.InvalidateCharacteristicsCache()
}

// lkiCreatureSuppressionFlags copies the flags that stop a permanent from
// being a creature onto the stand-in a leaves trigger resolves with, so
// "if it was a creature" reads what it was as it left (CR 603.10): a
// returned Enduring enchantment that dies again was not a creature.
func lkiCreatureSuppressionFlags(p *Permanent) map[string]int {
	out := map[string]int{}
	if p == nil || p.Flags == nil {
		return out
	}
	for _, k := range []string{"bestowed", "reconfigured", "not_creature_while_impending", flagReturnedNotACreature} {
		if v := p.Flags[k]; v != 0 {
			out[k] = v
		}
	}
	return out
}
