package astload

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// enters_or_dies.go — "When this creature enters or dies, mill three
// cards" (Stitcher's Supplier; tape r6 g503).
//
// The exporter keeps only the enters trigger, whose effect is a
// Modification "or_dies_trigger_tail" carrying "or dies, <effect>", so the
// death half never triggered and the enters half resolved as an inert
// fragment. Add the missing trigger (dies, or leaves the battlefield) with
// the same effect; the engine resolves the fragment's effect text for both
// (resolve_helpers.go, or_dies_trigger_tail).

func postProcessEntersOrDies(card *gameast.CardAST) {
	if card == nil {
		return
	}
	var add []gameast.Ability
	for _, ab := range card.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok || t.Trigger.Event != "etb" {
			continue
		}
		me, ok := t.Effect.(*gameast.ModificationEffect)
		if !ok || me.ModKind != "or_dies_trigger_tail" || len(me.Args) == 0 {
			continue
		}
		tail, _ := me.Args[0].(string)
		tail = strings.ToLower(strings.TrimSpace(tail))
		event, rest := "", ""
		switch {
		case strings.HasPrefix(tail, "or dies,"):
			event, rest = "die", strings.TrimSpace(strings.TrimPrefix(tail, "or dies,"))
		case strings.HasPrefix(tail, "or leaves the battlefield,"):
			event, rest = "ltb", strings.TrimSpace(strings.TrimPrefix(tail, "or leaves the battlefield,"))
		default:
			continue
		}
		if rest == "" || hasTriggerEvent(card, event) {
			continue
		}
		verb := "dies"
		if event == "ltb" {
			verb = "leaves the battlefield"
		}
		add = append(add, &gameast.Triggered{
			Trigger: gameast.Trigger{Event: event},
			Effect:  me,
			Raw:     "when this creature " + verb + ", " + rest,
		})
	}
	card.Abilities = append(card.Abilities, add...)
	for _, f := range card.Faces {
		postProcessEntersOrDies(f)
	}
}

func hasTriggerEvent(card *gameast.CardAST, event string) bool {
	for _, ab := range card.Abilities {
		if t, ok := ab.(*gameast.Triggered); ok && t.Trigger.Event == event {
			return true
		}
	}
	return false
}
