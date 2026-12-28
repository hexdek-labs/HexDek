package astload

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// cast_trigger_tail.go — "Whenever you cast a spell, put a +1/+1 counter
// on each creature you control" (Leader's Talent), "When you cycle this
// card, destroy up to X target artifacts" (Rampaging War Mammoth),
// "Whenever this creature becomes the target of a spell or ability,
// return it to its owner's hand" (Cowardice), "Whenever you cast a spell
// from anywhere other than your hand, draw a card" (Vega) and ~240 more.
//
// The exporter's trigger regex stops after the verb ("cast", "cycle",
// "becomes the target of", "discard"), so the trigger keeps the event and
// the rest of the sentence — "<object>, <effect>" — lands in a
// cast_trigger_tail effect, which the engine only logs. The trigger
// fired and did nothing.
//
// The object phrase is not lost: the trigger's matching reads it from
// the ability's raw text (observerCastMatchesByRaw and friends, which
// fail closed on wording they don't know). This pass keeps only the
// effect: the text after the object phrase becomes a residual effect
// that the engine resolves from text, like every other unparsed clause.

// castTailListWords start the next item of a list inside the object
// phrase ("an instant, sorcery, or Wizard spell"), so a comma before
// them is not the end of the phrase.
var castTailListWords = []string{"or ", "and ", "and/or ", "instant", "sorcery", "artifact", "creature",
	"enchantment", "planeswalker", "battle", "land", "kindred", "legendary"}

// castTailGenericObject: for events whose matching does NOT read the
// object phrase, only the phrase that adds no qualifier is safe to keep
// (anything else would let the trigger fire more widely than printed).
var castTailGenericObject = map[string]bool{
	"this card": true, "his spell": true, "this spell": true,
	"a spell or ability": true, "a creature": true,
}

// castTriggerTailEffect returns the effect text of an "<object>, <effect>"
// tail and its object phrase, or "".
func castTriggerTailEffect(tail string) (string, string) {
	t := strings.TrimSpace(tail)
	for off := 0; ; {
		i := strings.Index(t[off:], ", ")
		if i < 0 {
			return "", ""
		}
		i += off
		rest := strings.TrimSpace(t[i+2:])
		listItem := false
		for _, w := range castTailListWords {
			if strings.HasPrefix(strings.ToLower(rest), w) {
				listItem = true
				break
			}
		}
		if !listItem && rest != "" {
			return rest, strings.ToLower(strings.TrimSpace(t[:i]))
		}
		off = i + 2
	}
}

func postProcessCastTriggerTail(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok {
			continue
		}
		me, ok := t.Effect.(*gameast.ModificationEffect)
		if !ok || me.ModKind != "cast_trigger_tail" || len(me.Args) == 0 {
			continue
		}
		tail, _ := me.Args[0].(string)
		body, object := castTriggerTailEffect(tail)
		// Cast triggers match their spell from the raw wording
		// (observerCastMatchesByRaw, fail closed); other events only keep
		// a tail whose object phrase adds no qualifier.
		castEvent := strings.Contains(strings.ToLower(t.Trigger.Event), "cast")
		if body != "" && (castEvent || castTailGenericObject[object]) {
			t.Effect = &gameast.ModificationEffect{ModKind: "parsed_effect_residual", Args: []interface{}{body}}
		}
	}
	for _, f := range card.Faces {
		postProcessCastTriggerTail(f)
	}
}
