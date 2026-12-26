package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// copy_permanent_source.go — which permanent a CopyPermanent ("create a
// token that's a copy of ...") copies.
//
// resolveCopyPermanent ignored the effect's target and copied the last
// creature found on any battlefield. Necroduality ("Whenever a nontoken
// Zombie you control enters, create a token that's a copy of that
// creature") therefore copied an opponent's Beast token every time a Zombie
// entered (tape r11 g1003 #589/#602/#1029). The node's target base says
// what it copies:
//
//	"that" / "it"        the trigger's event object, else the object an
//	                     earlier part of the resolution acted on, else the
//	                     announced target
//	"this" / "thing" (~) the source
//	"enchanted" / "equipped" what the source is attached to
//	a targeted filter    the announced target, else a pick
//
// A back-reference that names no permanent (a card in exile or a
// graveyard: "a copy of the exiled card") copies nothing here rather than
// a random creature. Other bases keep the old pick.

// copyPermanentSource returns the permanent e copies, and whether the base
// was recognised (a recognised base with no permanent copies nothing).
func copyPermanentSource(gs *GameState, src *Permanent, e *gameast.CopyPermanent) (*Permanent, bool) {
	base := strings.ToLower(strings.TrimSpace(e.Target.Base))
	live := func(p *Permanent) *Permanent {
		if p != nil && p.Card != nil && permanentOnBattlefield(gs, p) {
			return p
		}
		return nil
	}
	switch base {
	case "that", "it", "that_creature", "that creature":
		if p := live(eventObjectOther(gs, src)); p != nil {
			return p, true
		}
		if p := live(chainReferentPermanent(gs)); p != nil && p != src {
			return p, true
		}
		if p := announcedPermanentTarget(gs); p != nil {
			return p, true
		}
		if base == "it" {
			return live(src), true
		}
		return nil, true
	case "this", "thing", "self", "~":
		return live(src), true
	case "the":
		// "a copy of the exiled card" / "the chosen card" (Soul Foundry,
		// Prototype Portal, Dollhouse of Horrors, Tawnos, Who's That
		// Praetor?) names a card, never a permanent: copy_card_token.go
		// resolves it, and with no such card nothing is copied (the
		// any-creature fallback below copied a random creature).
		return nil, true
	case "enchanted", "equipped":
		if src != nil {
			return live(src.AttachedTo), true
		}
		return nil, true
	}
	if e.Target.Targeted {
		if p := announcedPermanentTarget(gs); p != nil {
			return p, true
		}
		for _, t := range PickTarget(gs, src, e.Target) {
			if t.Kind == TargetKindPermanent && t.Permanent != nil {
				return t.Permanent, true
			}
		}
		return nil, true
	}
	return nil, false
}

// announcedPermanentTarget is the first live permanent the resolving item
// announced as a target.
func announcedPermanentTarget(gs *GameState) *Permanent {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return nil
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil {
		return nil
	}
	for _, t := range it.Targets {
		if t.Kind == TargetKindPermanent && t.Permanent != nil && permanentOnBattlefield(gs, t.Permanent) {
			return t.Permanent
		}
	}
	return nil
}
