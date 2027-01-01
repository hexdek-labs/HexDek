package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// targeted_ast_triggers.go — printed "whenever <X> becomes the target of a
// spell or ability (an opponent controls), ..." triggers (~100 corpus
// abilities: Frost Titan, Diffusion Sliver, Unsettled Mariner, Amulet of
// Safekeeping, Tar Pit Warrior, Phantom Beast, Cephalid Illusionist ...).
//
// The engine fired its "targeted" event only to per_card handlers, so a
// printed trigger of this family never went on the stack. Once a spell or
// ability is on the stack with its targets announced, each target is
// matched against every such trigger; the trigger records the targeting
// spell or ability as its event object ("counter that spell or ability
// unless its controller pays {2}") and that object's controller as its
// event player. The subject and the source filter are read from the
// trigger's printed head, fail-closed: wordings this file does not know
// ("for the first time each turn", "enters or becomes ...") stay as
// before.

var reTargetedHead = regexp.MustCompile(`^(?:whenever|when) (.+?) (?:becomes|become) the target of (a spell or ability|a spell|an ability|an aura spell|an instant or sorcery spell|an activated ability)(?: (an opponent controls|you control))?$`)

// targetedTriggerSpec is a recognised "becomes the target" head.
type targetedTriggerSpec struct {
	subject string
	source  string
	by      string // "", "an opponent controls", "you control"
	once    bool   // "... and/or at least one ..." fires once per spell
}

func parseTargetedTriggerHead(raw string) (targetedTriggerSpec, bool) {
	low := strings.ToLower(strings.TrimSpace(raw))
	head, _, ok := strings.Cut(low, ", ")
	if !ok {
		return targetedTriggerSpec{}, false
	}
	m := reTargetedHead.FindStringSubmatch(head)
	if m == nil {
		return targetedTriggerSpec{}, false
	}
	spec := targetedTriggerSpec{subject: m[1], source: m[2], by: m[3]}
	if strings.Contains(spec.subject, "at least one") {
		spec.once = true
	}
	return spec, true
}

var reTargetedYouControl = regexp.MustCompile(`^(a|another) ([a-z' ]+?) you control$`)

// targetedSubjectMatches reports whether target t is the trigger's
// subject, and whether the subject wording was understood at all.
func targetedSubjectMatches(observer *Permanent, subject string, t Target) (match, known bool) {
	perm := func() *Permanent {
		if t.Kind == TargetKindPermanent {
			return t.Permanent
		}
		return nil
	}()
	youTarget := t.Kind == TargetKindSeat && t.Seat == observer.Controller
	switch subject {
	case "~", "this creature", "this permanent", "this enchantment", "this artifact", "this land", "this planeswalker", "this vehicle":
		return perm == observer, true
	case "enchanted creature", "enchanted permanent":
		return perm != nil && observer.AttachedTo == perm, true
	case "you":
		return youTarget, true
	case "a creature":
		return perm != nil && perm.IsCreature(), true
	case "a creature an opponent controls":
		return perm != nil && perm.IsCreature() && perm.Controller != observer.Controller, true
	case "you or a permanent you control", "you and/or at least one permanent you control":
		return youTarget || (perm != nil && perm.Controller == observer.Controller), true
	}
	m := reTargetedYouControl.FindStringSubmatch(subject)
	if m == nil {
		return false, false
	}
	if perm == nil || perm.Controller != observer.Controller {
		return false, true
	}
	if m[1] == "another" && perm == observer {
		return false, true
	}
	switch kind := m[2]; kind {
	case "permanent":
		return true, true
	case "creature":
		return perm.IsCreature(), true
	case "creature or planeswalker":
		return perm.IsCreature() || perm.IsPlaneswalker(), true
	default:
		// "a sliver creature you control", "a dragon you control".
		words := strings.Fields(kind)
		if len(words) == 2 && words[1] == "creature" {
			return perm.IsCreature() && permHasSubtype(perm, words[0]), true
		}
		if len(words) == 1 {
			return permHasSubtype(perm, words[0]), true
		}
	}
	return false, false
}

func permHasSubtype(p *Permanent, sub string) bool {
	if p == nil || p.Card == nil {
		return false
	}
	for _, t := range p.Card.Types {
		if strings.EqualFold(t, sub) {
			return true
		}
	}
	return false
}

// targetedSourceMatches checks the targeting object against "a spell or
// ability" / "a spell" / "an aura spell" / ... and "an opponent controls".
func targetedSourceMatches(observer *Permanent, spec targetedTriggerSpec, item *StackItem) bool {
	isSpell := item.Kind == "" || item.Kind == "spell"
	switch spec.source {
	case "a spell":
		if !isSpell {
			return false
		}
	case "an ability":
		if isSpell {
			return false
		}
	case "an activated ability":
		if item.Kind != "activated" {
			return false
		}
	case "an aura spell":
		if !isSpell || item.Card == nil || !cardHasType(item.Card, "aura") {
			return false
		}
	case "an instant or sorcery spell":
		if !isSpell || item.Card == nil || !(cardHasType(item.Card, "instant") || cardHasType(item.Card, "sorcery")) {
			return false
		}
	}
	switch spec.by {
	case "an opponent controls":
		return item.Controller != observer.Controller
	case "you control":
		return item.Controller == observer.Controller
	}
	return true
}

// isTargetedTriggerEvent: the trigger events the exporter writes for
// "becomes the target" heads.
func isTargetedTriggerEvent(ev string) bool {
	return EventEquals(ev, "targeted")
}

// fireTargetedASTTriggers pushes the printed "becomes the target"
// triggers for a spell or ability now on the stack with its targets. Once
// per item.
func fireTargetedASTTriggers(gs *GameState, item *StackItem) {
	if gs == nil || item == nil || item.targetedASTFired || len(item.Targets) == 0 {
		return
	}
	item.targetedASTFired = true
	type onceKey struct {
		p   *Permanent
		idx int
	}
	fired := map[onceKey]bool{}
	sacked := map[*Permanent]bool{}
	for _, t := range item.Targets {
		if t.Kind != TargetKindPermanent && t.Kind != TargetKindSeat {
			continue
		}
		// A Phantasmal Image copy's gained "When this creature becomes the
		// target of a spell or ability, sacrifice it" (becomes_target_self.go).
		if p := t.Permanent; t.Kind == TargetKindPermanent && p != nil && !sacked[p] && p.Flags != nil &&
			p.Flags[FlagSacrificeWhenTargeted] > 0 && !p.PhasedOut && !gs.HasLostAllAbilities(p) {
			sacked[p] = true
			PushTriggeredAbility(gs, p, &gameast.Sacrifice{Query: gameast.Filter{Base: "self", Quantifier: "one"}})
		}
		for _, seatIdx := range APNAPOrder(gs) {
			seat := gs.Seats[seatIdx]
			if seat == nil {
				continue
			}
			perms := append([]*Permanent(nil), seat.Battlefield...)
			for _, obs := range perms {
				if obs == nil || obs.Card == nil || obs.Card.AST == nil || obs.PhasedOut || IsFaceDown(obs) || gs.HasLostAllAbilities(obs) {
					continue
				}
				for idx, ab := range obs.Card.AST.Abilities {
					trig, ok := ab.(*gameast.Triggered)
					if !ok || trig.Effect == nil || !isTargetedTriggerEvent(trig.Trigger.Event) {
						continue
					}
					if HasTriggerHook != nil && HasTriggerHook(obs.Card.DisplayName(), "targeted") {
						continue
					}
					spec, ok := parseTargetedTriggerHead(trig.Raw)
					if !ok {
						continue
					}
					if match, known := targetedSubjectMatches(obs, spec.subject, t); !known || !match {
						continue
					}
					if !targetedSourceMatches(obs, spec, item) {
						continue
					}
					k := onceKey{obs, idx}
					if spec.once && fired[k] {
						continue
					}
					fired[k] = true
					gs.LogEvent(Event{
						Kind: "trigger_fires", Seat: obs.Controller,
						Source: obs.Card.DisplayName(),
						Details: map[string]interface{}{
							"event":     "becomes_target",
							"targeting": stackItemName(item),
							"rule":      "603.2",
						},
					})
					withTriggerEventSpell(gs, item.Controller, item, func() {
						PushTriggeredAbilityNode(gs, obs, trig)
					})
					if gs.CheckEnd() {
						return
					}
				}
			}
		}
	}
}
