package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// damaged_by.go — which sources dealt damage to a permanent this turn, for
// "whenever a creature dealt damage by this creature this turn dies"
// (Sengir Vampire, Vampiric Dragon, Abattoir Ghoul, Dread Slaver, Soul
// Collector, Seraph, Scythe of the Wretched "by equipped creature",
// Vampiric Embrace "by enchanted creature" ... ~25 corpus cards, which
// never fired: nothing recorded who had damaged whom).
//
// Every damage-to-permanent site notes its source; the record is wiped
// with marked damage at cleanup. The death observer (graveyard_actor.go)
// reads it off the dying permanent.

// noteDamagedBy records that src dealt amount > 0 damage to target.
func noteDamagedBy(target, src *Permanent, amount int) {
	if target == nil || src == nil || amount <= 0 {
		return
	}
	if target.DamagedBy == nil {
		target.DamagedBy = map[*Permanent]bool{}
	}
	target.DamagedBy[src] = true
}

// damagedBySource resolves the "dealt damage by <X> this turn" source of
// an observer: "this creature" / "~" / its own name is the observer;
// "equipped creature" / "enchanted creature" is what it is attached to.
func damagedBySource(observer *Permanent, who string) *Permanent {
	switch who {
	case "equipped creature", "enchanted creature":
		return observer.AttachedTo
	}
	return observer
}

// damagedBySelfWord reports whether who names the observer itself: "this
// creature", "~", "~ zol" (Garza Zol), or the first word of its name
// ("zurgo").
func damagedBySelfWord(observer *Permanent, who string) bool {
	if who == "this creature" || who == "~" || strings.HasPrefix(who, "~ ") {
		return true
	}
	if observer == nil || observer.Card == nil {
		return false
	}
	name := strings.ToLower(observer.Card.DisplayName())
	first, _, _ := strings.Cut(name, " ")
	first = strings.TrimSuffix(first, ",")
	return who == name || who == first
}

// resolveReanimateEventCard: a Reanimate of "that card" in a death
// observer — the trigger's event object's card, while it is still in its
// owner's graveyard.
func resolveReanimateEventCard(gs *GameState, src *Permanent, e *gameast.Reanimate) bool {
	if gs == nil || src == nil || e == nil || e.Query.Base != "that_card" {
		return false
	}
	obj := resolvingTriggerEventObject(gs)
	if obj == nil || obj.Card == nil || obj == src {
		return false
	}
	c := obj.Card
	owner := c.Owner
	if owner < 0 || owner >= len(gs.Seats) {
		return false
	}
	inGY := false
	for _, g := range gs.Seats[owner].Graveyard {
		if g == c {
			inGY = true
			break
		}
	}
	if !inGY {
		reportEffectOutcome(gs, false)
		return true
	}
	seat := src.Controller
	if e.Controller == "owner" {
		seat = owner
	}
	ok := reanimateFrom(gs, src, owner, seat, c, e.Destination == "battlefield_tapped")
	reportEffectOutcome(gs, ok)
	return true
}
