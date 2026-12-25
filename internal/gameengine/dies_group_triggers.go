package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// dies_group_triggers.go — "Whenever one or more [other] [nontoken]
// creatures [you control] die, ..." (Morbid Opportunist, Great Fierce Bee,
// Sengir Connoisseur, Ghoulish Procession, Homicide Investigator,
// Scavenger's Talent, Dramatic Finale, The Skullspore Nexus, Blood Spatter
// Analysis).
//
// The exporter files these under event buckets no dispatcher reads
// (one_or_more_other_creatures, one_or_more_typed_event), so the
// triggers never fired (tape r4 g302: Morbid Opportunist drew nothing
// after a Spirit token died). "One or more" triggers once for a group of
// creatures dying together (CR 603.2c); the trigger is held until a player
// would next receive priority and is not added again while one from the
// same source is waiting (holdTriggerOnce, leave_graveyard_triggers.go).
// "This ability triggers only once each turn" (Morbid Opportunist) rides
// on the node's TimingRestriction and is enforced when it is pushed.

var diesGroupTriggerRE = regexp.MustCompile(`^whenever one or more (other )?(nontoken )?creatures( you control| your opponents control)? die$`)

// another_creature_dies is where astload's bucket pass (bucket_events.go)
// rebinds one_or_more_typed_event dies-wordings; the per-creature observer
// walk skips the "one or more" heads so they fire once per group here.
var diesGroupEvents = map[string]bool{
	"one_or_more_other_creatures": true,
	"one_or_more_typed_event":     true,
	"another_creature_dies":       true,
}

// isDiesGroupTrigger: t is a "whenever one or more ... die" trigger this
// file dispatches.
func isDiesGroupTrigger(t *gameast.Triggered) bool {
	_, ok := parseDiesGroupTrigger(t)
	return ok
}

type diesGroupTrigger struct {
	other, nontoken bool
	who             string // "", "you", "opp"
}

func parseDiesGroupTrigger(t *gameast.Triggered) (diesGroupTrigger, bool) {
	if t == nil || !diesGroupEvents[strings.ToLower(t.Trigger.Event)] {
		return diesGroupTrigger{}, false
	}
	m := diesGroupTriggerRE.FindStringSubmatch(combatDamageTriggerHead(t.Raw))
	if m == nil {
		return diesGroupTrigger{}, false
	}
	spec := diesGroupTrigger{other: m[1] != "", nontoken: m[2] != ""}
	switch strings.TrimSpace(m[3]) {
	case "you control":
		spec.who = "you"
	case "your opponents control":
		spec.who = "opp"
	}
	return spec, true
}

// fireDiesGroupTriggers runs after the creature dying died.
func fireDiesGroupTriggers(gs *GameState, dying *Permanent) {
	if gs == nil || dying == nil {
		return
	}
	for _, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		for _, bearer := range append([]*Permanent(nil), seat.Battlefield...) {
			if bearer == nil || bearer.Card == nil || bearer.Card.AST == nil || bearer.PhasedOut || bearer == dying {
				continue
			}
			if gs.HasLostAllAbilities(bearer) {
				continue
			}
			if HasTriggerHook != nil && PerCardOwnsTrigger(bearer.Card.DisplayName(), "creature_dies") {
				continue
			}
			for _, ab := range bearer.Card.AST.Abilities {
				t, ok := ab.(*gameast.Triggered)
				if !ok || t.Effect == nil {
					continue
				}
				spec, match := parseDiesGroupTrigger(t)
				if !match {
					continue
				}
				if spec.nontoken && dying.IsToken() {
					continue
				}
				if spec.who == "you" && dying.Controller != bearer.Controller {
					continue
				}
				if spec.who == "opp" && dying.Controller == bearer.Controller {
					continue
				}
				holdTriggerOnce(gs, bearer, func(item *StackItem) bool { return item.Trigger == t }, func() {
					PushTriggeredAbilityNode(gs, bearer, t)
				})
			}
		}
	}
}
