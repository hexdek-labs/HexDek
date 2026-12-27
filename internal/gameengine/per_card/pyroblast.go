package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// registerPyroblast wires Pyroblast (and Red Elemental Blast — same
// oracle text in the modal era, both are blasted off this file).
//
// Oracle text (verified via hexdek.dev/api/oracle/card/Pyroblast):
//
//	Choose one —
//	  • Counter target spell if it's blue.
//	  • Destroy target permanent if it's blue.
//
// {R} instant. cEDH sideboard staple — single-mana hoser for the
// blue-spell-heavy meta. Counters the spell on resolve only if
// the target was/is blue; destroys the permanent on resolve only
// if the target was/is blue.
//
// Implementation chooses mode at resolve based on what's available:
//   - If a blue spell is on the stack (excluding this Pyroblast),
//     counter it. Reuses findCounterableSpell with cardHasColor(_, "U")
//     filter.
//   - Otherwise, scan all seats' battlefields for the
//     highest-priority blue permanent (any opponent's first, then
//     own if none on opponents) and destroy it via DestroyPermanent.
//   - If no blue target exists in either zone, the spell resolves
//     with no effect (per the "if it's blue" clause — the target
//     was either never blue or non-existent). Emit a fail breadcrumb
//     so the engine logs the no-op.
//
// Red Elemental Blast has identical pre-MH3 effect and the same
// resolution shape; we wire both names to the same handler.
func registerPyroblast(r *Registry) {
	r.OnCast("Pyroblast", onCastChooseModes(pyroblastCastModes))
	r.OnCast("Red Elemental Blast", onCastChooseModes(pyroblastCastModes))
	r.OnResolve("Pyroblast", pyroblastResolve)
	r.OnResolve("Red Elemental Blast", pyroblastResolve)
}

// pyroblastBlueSpell is the opposing blue spell a counter mode aims at.
func pyroblastBlueSpell(gs *gameengine.GameState, seat int) *gameengine.StackItem {
	return findCounterableSpell(gs, seat, func(si *gameengine.StackItem) bool {
		return si != nil && si.Card != nil && cardHasColor(si.Card, "U")
	})
}

// pyroblastCastModes chooses the mode as the spell is cast (CR 700.2a):
// counter (mode 0) when a blue opposing spell is on the stack, else
// destroy (mode 1).
func pyroblastCastModes(gs *gameengine.GameState, item *gameengine.StackItem) ([]int, *gameengine.StackItem) {
	// An announced target already decided the mode.
	if announcedAnyTarget(item) {
		if si, ok := announcedStackTarget(gs, item); ok {
			return []int{0}, si
		}
		return []int{1}, nil
	}
	if t := pyroblastBlueSpell(gs, item.Controller); t != nil {
		return []int{0}, t
	}
	return []int{1}, nil
}

func pyroblastResolve(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "pyroblast"
	if gs == nil || item == nil {
		return
	}

	// The announced target decides the mode (#1584 sweep): a spell is
	// countered if it is blue, a permanent destroyed if it is blue
	// ("if it's blue" is checked on resolution; otherwise nothing
	// happens). The picks below are only for a lazy resolution.
	if announcedAnyTarget(item) {
		if si, ok := announcedStackTarget(gs, item); ok {
			if si != nil && !si.Countered && si.Card != nil && cardHasColor(si.Card, "U") {
				si.Countered = true
				emitCounter(gs, slug, "Pyroblast", item.Controller, si)
				return
			}
			emitFail(gs, slug, item.Card.DisplayName(), "announced_spell_gone_or_not_blue", nil)
			return
		}
		if p, ok := announcedPermanentTarget(gs, item); ok {
			if p != nil && p.Card != nil && cardHasColor(p.Card, "U") {
				gameengine.DestroyPermanent(gs, p, nil)
				emit(gs, slug, item.Card.DisplayName(), map[string]interface{}{
					"seat":      item.Controller,
					"destroyed": p.Card.DisplayName(),
					"mode":      "destroy_blue_permanent",
				})
				return
			}
			emitFail(gs, slug, item.Card.DisplayName(), "announced_permanent_gone_or_not_blue", nil)
			return
		}
	}

	// Mode 1: counter a blue spell on the stack.
	// The mode chosen as it was cast (CR 700.2a; modal_cast_modes.go). A
	// counter mode whose spell is gone (or no longer blue) does nothing
	// (CR 608.2b) rather than turning into a destroy.
	if modes, ok := gameengine.CastModalModes(item); ok {
		if modes[0] == 0 {
			t := lockedCounterTarget(gs, item, slug)
			if t == nil {
				return
			}
			if t.Card == nil || !cardHasColor(t.Card, "U") {
				emitFail(gs, slug, item.Card.DisplayName(), "counter_target_not_blue", nil)
				return
			}
			t.Countered = true
			emitCounter(gs, slug, "Pyroblast", item.Controller, t)
			return
		}
		pyroblastDestroyBlue(gs, item)
		return
	}

	target := pyroblastBlueSpell(gs, item.Controller)
	if target != nil {
		target.Countered = true
		emitCounter(gs, slug, "Pyroblast", item.Controller, target)
		return
	}

	// Mode 2: destroy a blue permanent. Prefer opponents' blue
	// permanents over own (Pyroblast is targeted removal — typical
	// use is hosing opponent's blue threats).
	pyroblastDestroyBlue(gs, item)
}

// pyroblastDestroyBlue resolves the destroy mode: the first blue permanent
// an opponent controls, else one of its controller's.
func pyroblastDestroyBlue(gs *gameengine.GameState, item *gameengine.StackItem) {
	const slug = "pyroblast"
	var dest *gameengine.Permanent
	for i, s := range gs.Seats {
		if s == nil || s.Lost || i == item.Controller {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.Card == nil {
				continue
			}
			if cardHasColor(p.Card, "U") {
				dest = p
				break
			}
		}
		if dest != nil {
			break
		}
	}
	if dest == nil {
		// Fall back to own blue permanent if no opponent's blue exists.
		if item.Controller >= 0 && item.Controller < len(gs.Seats) && gs.Seats[item.Controller] != nil {
			for _, p := range gs.Seats[item.Controller].Battlefield {
				if p == nil || p.Card == nil {
					continue
				}
				if cardHasColor(p.Card, "U") {
					dest = p
					break
				}
			}
		}
	}
	if dest == nil {
		emitFail(gs, slug, item.Card.DisplayName(), "no_blue_target", nil)
		return
	}
	gameengine.DestroyPermanent(gs, dest, nil)
	emit(gs, slug, item.Card.DisplayName(), map[string]interface{}{
		"seat":      item.Controller,
		"destroyed": dest.Card.DisplayName(),
		"mode":      "destroy_blue_permanent",
	})
}
