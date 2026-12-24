package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// trigger_event_ctx.go — "that player" / "that many" for triggered
// abilities.
//
// Combat-damage triggers ("whenever this creature deals combat damage to a
// player, that player loses half their life" — Virtus, Shredder, Ebonblade
// Reaper; "… put that many +1/+1 counters on this creature"; "… you get
// that many {E}") were pushed with no record of WHICH player was dealt the
// damage or HOW MUCH, so their effects (lose_half_life,
// counters_var_on_this, energy_gain) had nothing to read and fell to the
// parser_gap default. The dispatcher now hands the event's seat and amount
// to the pushed StackItem; resolvers read it back while it resolves.

type triggerEventCtx struct {
	seat   int
	amount int
	perm   *Permanent // the event's object when it is not the source (#1321)
	// objectOnly: the dispatcher knows the event's object but no player
	// or amount (a death observer), so HasEventCtx stays false.
	objectOnly bool
}

// withTriggerEventObject runs push recording only the event's object —
// the creature that died for "whenever another creature you control dies,
// you gain life equal to its toughness" (#1290). No seat / amount is
// claimed, so "that much" and "that player" keep their old fallbacks.
func withTriggerEventObject(gs *GameState, perm *Permanent, push func()) {
	if gs == nil || perm == nil {
		push()
		return
	}
	prev := gs.pendingTriggerCtx
	gs.pendingTriggerCtx = &triggerEventCtx{seat: -1, perm: perm, objectOnly: true}
	push()
	gs.pendingTriggerCtx = prev
}

// resolvingTriggerEventObject returns the event object of the innermost
// resolving item, whether or not it also recorded a seat / amount.
func resolvingTriggerEventObject(gs *GameState) *Permanent {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return nil
	}
	if it := gs.resolvingItems[len(gs.resolvingItems)-1]; it != nil {
		return it.EventPerm
	}
	return nil
}

// withTriggerEventCtx runs push with an event context the next
// pushTriggeredAbility consumes. seat < 0 means "no player".
func withTriggerEventCtx(gs *GameState, seat, amount int, push func()) {
	if gs == nil {
		push()
		return
	}
	prev := gs.pendingTriggerCtx
	gs.pendingTriggerCtx = &triggerEventCtx{seat: seat, amount: amount}
	push()
	gs.pendingTriggerCtx = prev
}

// withTriggerEventPerm is withTriggerEventCtx carrying the event's object
// (an ally attacker, the equipped creature) for pronoun resolution.
func withTriggerEventPerm(gs *GameState, seat, amount int, perm *Permanent, push func()) {
	if gs == nil {
		push()
		return
	}
	prev := gs.pendingTriggerCtx
	gs.pendingTriggerCtx = &triggerEventCtx{seat: seat, amount: amount, perm: perm}
	push()
	gs.pendingTriggerCtx = prev
}

// resolvingTriggerEventPerm returns the event object of the innermost
// resolving item, if that item is a trigger that recorded one.
func resolvingTriggerEventPerm(gs *GameState) *Permanent {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return nil
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil || !it.HasEventCtx {
		return nil
	}
	return it.EventPerm
}

// resolvingTriggerEvent returns the event context of the innermost
// resolving triggered ability that carries one.
func resolvingTriggerEvent(gs *GameState) (seat, amount int, ok bool) {
	if gs == nil {
		return -1, 0, false
	}
	for i := len(gs.resolvingItems) - 1; i >= 0; i-- {
		if it := gs.resolvingItems[i]; it != nil && it.HasEventCtx {
			return it.EventSeat, it.EventAmount, true
		}
	}
	return -1, 0, false
}

// resolveLoseHalfLife: "that player loses half their life, rounded
// up|down" (args[0] = "up" | "down").
func resolveLoseHalfLife(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	seat, _, ok := resolvingTriggerEvent(gs)
	if !ok || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	life := gs.Seats[seat].Life
	if life <= 0 {
		return true
	}
	n := life / 2
	if strings.EqualFold(modArgString(e.Args, 0), "up") {
		n = (life + 1) / 2
	}
	LoseLife(gs, seat, n, sourceName(src))
	return true
}

// resolveCountersVarOnThis: "put that many +1/+1 counters on this
// creature" — the amount is the triggering event's.
func resolveCountersVarOnThis(gs *GameState, src *Permanent) bool {
	_, amount, ok := resolvingTriggerEvent(gs)
	if !ok || src == nil {
		return false
	}
	if amount > 0 {
		PutCountersTriggered(gs, src, "+1/+1", amount, src)
	}
	return true
}

var reEnergyCount = regexp.MustCompile(`you get (one|two|three|four|five|six|seven|eight|nine|ten|\d+) \{e\}`)

// resolveEnergyGain: "you get six {E}" / "you get that many {E}".
func resolveEnergyGain(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	txt := strings.ToLower(modArgString(e.Args, 0))
	n := 0
	switch {
	case strings.Contains(txt, "that many"):
		_, amount, ok := resolvingTriggerEvent(gs)
		if !ok {
			return false
		}
		n = amount
	default:
		if m := reEnergyCount.FindStringSubmatch(txt); m != nil {
			words := map[string]int{"one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
				"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10}
			if v, ok := words[m[1]]; ok {
				n = v
			} else {
				n, _ = atoiSafe(m[1])
			}
		} else {
			n = strings.Count(txt, "{e}")
		}
	}
	if n > 0 {
		GainEnergy(gs, controllerSeat(src), n)
	}
	return true
}
