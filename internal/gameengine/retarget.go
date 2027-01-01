package gameengine

import (
	"regexp"
	"strings"
)

// retarget.go — "You may choose new targets for target spell or ability"
// (Deflecting Swat, Redirect, Misdirection's "change the target"): CR
// 115.7. The residual reader only logged change_target, and the engine
// had no writer that moved a stack item's target, so a redirected Murder
// still killed its first target.
//
// The chooser is the redirecting spell's controller. The new target must
// be legal for the redirected spell (its own filter, its controller's
// point of view, its source for protection); the chooser's Hat picks, and
// without a Hat the policy picks with the spell's intent from the
// chooser's side. A spell with no single announced target keeps its
// targets.

var reChooseNewTargets = regexp.MustCompile(`^(?:you may )?(?:choose new targets|change the target) for target (?:spell|ability|spell or ability|instant or sorcery spell)(?: with a single target)?$`)

// resolveChooseNewTargetsText handles the residual sentence for the
// resolving item's stack-item target.
func resolveChooseNewTargetsText(gs *GameState, src *Permanent, raw string) bool {
	low := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	if !reChooseNewTargets.MatchString(low) {
		return false
	}
	retargetResolvingItemsTarget(gs, src, strings.HasPrefix(low, "change the target"))
	return true
}

// retargetResolvingItemsTarget retargets the spell or ability the
// resolving item targets. mustChange is "change the target" (CR 115.7a:
// a different legal target if one exists); "you may choose new targets"
// may keep the old one (115.7d).
func retargetResolvingItemsTarget(gs *GameState, src *Permanent, mustChange bool) {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	for _, t := range it.Targets {
		if t.Kind == TargetKindStackItem && t.Stack != nil && stackItemOnStack(gs, t.Stack) {
			ChooseNewTargets(gs, controllerSeat(src), t.Stack, mustChange)
		}
	}
}

func stackItemOnStack(gs *GameState, item *StackItem) bool {
	for _, s := range gs.Stack {
		if s == item {
			return true
		}
	}
	return false
}

// ChooseNewTargets lets chooser pick a new target for item's single
// target (CR 115.7). With mustChange the old target is not offered when
// another legal target exists. Returns whether the target changed.
func ChooseNewTargets(gs *GameState, chooser int, item *StackItem, mustChange bool) bool {
	if gs == nil || item == nil || len(item.Targets) != 1 || chooser < 0 || chooser >= len(gs.Seats) || gs.Seats[chooser] == nil {
		return false
	}
	f, eff, ok := announceSpellTargetSpec(item)
	if !ok {
		return false
	}
	src := item.Source
	if src == nil && item.Card != nil {
		src = &Permanent{Card: item.Card, Controller: item.Controller, Owner: item.Card.Owner, Flags: map[string]int{}, Counters: map[string]int{}}
	}
	var legal []Target
	switch {
	case isPlayerFilter(f):
		legal = legalSinglePlayerTargets(gs, f, item.Controller)
	case isAnyTargetShape(f):
		legal = legalAnyTargets(gs, item.Controller, src)
	default:
		legal = legalSinglePermanentTargets(gs, f, item.Controller, src)
	}
	if len(legal) == 0 {
		return false
	}
	old := item.Targets[0]
	if mustChange {
		var others []Target
		for _, t := range legal {
			if !sameTarget(t, old) {
				others = append(others, t)
			}
		}
		if len(others) == 0 {
			return false
		}
		legal = others
	}
	choice := old
	if mustChange {
		choice = legal[0]
	}
	if h := gs.Seats[chooser].Hat; h != nil {
		if t := h.ChooseTarget(gs, chooser, f, legal); targetInLegalSet(t, legal) {
			choice = t
		}
	} else if old.Kind == TargetKindPermanent {
		choice = policyPickSinglePermanentIntent(legal, chooser, announceIntentHarmful(eff))
	}
	if sameTarget(choice, old) {
		return false
	}
	item.Targets[0] = choice
	gs.LogEvent(Event{
		Kind:   "change_target",
		Seat:   chooser,
		Source: stackItemName(item),
		Details: map[string]interface{}{
			"from": targetLabel(old),
			"to":   targetLabel(choice),
			"rule": "115.7",
		},
	})
	return true
}

func sameTarget(a, b Target) bool {
	return a.Kind == b.Kind && a.Seat == b.Seat && a.Permanent == b.Permanent && a.Card == b.Card && a.Stack == b.Stack
}

func targetLabel(t Target) string {
	switch t.Kind {
	case TargetKindPermanent:
		if t.Permanent != nil && t.Permanent.Card != nil {
			return t.Permanent.Card.DisplayName()
		}
	case TargetKindSeat:
		return "seat " + itoa(t.Seat)
	case TargetKindCard:
		if t.Card != nil {
			return t.Card.DisplayName()
		}
	}
	return ""
}
