package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// bucket_events.go — #1292.
//
// When the exporter can't name a trigger's event it writes a bucket name
// that describes the actor, not the action: nontoken_ally_event,
// nontoken_creature_event, one_or_more_typed_event, legend_ally_event,
// another_creature_or_artifact_event, compound_opp_tribe_event,
// group_attack. The engine aliases most of them to "etb" (group_attack to
// "attack"). With no actor recorded, the trigger then counts as a
// SELF-trigger on that event, so:
//
//	Rayblade Trooper  "Whenever a nontoken creature you control with a
//	                   +1/+1 counter on it dies, create a Soldier" fired
//	                   when Rayblade Trooper itself entered;
//	Remembrance, Gutter Grime, Fire Nation Sentinels … (dies) likewise;
//	Éomer, Marshal of Rohan "Whenever one or more other attacking legendary
//	                   creatures you control die, untap … additional
//	                   combat" fired on Éomer's own attack.
//
// The action is still the verb of the trigger's first clause. This pass
// rebinds the bucket to the observer event the engine already dispatches
// from the raw wording: a dies-verb to another_creature_dies, an
// enters-verb ("… you control enter(s)") to ally_etb. The observer
// dispatchers recover the actor filter from the raw text and fail closed
// on wordings they don't recognise, so a misread can only make a trigger
// quiet, never fire it on the wrong event.

var bucketEvents = map[string]bool{
	"nontoken_ally_event":                true,
	"nontoken_creature_event":            true,
	"one_or_more_typed_event":            true,
	"one_or_more_other_ally_event":       true,
	"legend_ally_event":                  true,
	"another_creature_or_artifact_event": true,
	"compound_opp_tribe_event":           true,
	"group_attack":                       true,
}

var (
	bucketDiesRE   = regexp.MustCompile(`\b(?:dies|die)\b`)
	bucketEntersRE = regexp.MustCompile(`\byou control (?:enters|enter)\b`)
	bucketSelfRE   = regexp.MustCompile(`\b(?:this creature|this permanent|~)\b`)
)

// bucketEventFor returns the event a bucket trigger's first clause names,
// or "" to leave it alone.
func bucketEventFor(raw string) string {
	r := strings.ToLower(strings.TrimSpace(raw))
	if !strings.HasPrefix(r, "whenever ") {
		return ""
	}
	clause := r
	if i := strings.Index(r, ","); i > 0 {
		clause = r[:i]
	}
	if bucketSelfRE.MatchString(clause) {
		return "" // "whenever ~ or another …" — dual forms stay as they are
	}
	switch {
	case bucketDiesRE.MatchString(clause) && !strings.Contains(clause, "enter"):
		return "another_creature_dies"
	case bucketEntersRE.MatchString(clause) && !bucketDiesRE.MatchString(clause):
		return "ally_etb"
	}
	return ""
}

func postProcessBucketEvents(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok || t.Trigger.Actor != nil || !bucketEvents[strings.ToLower(t.Trigger.Event)] {
			continue
		}
		if ev := bucketEventFor(t.Raw); ev != "" {
			t.Trigger.Event = ev
		}
	}
	for _, f := range card.Faces {
		postProcessBucketEvents(f)
	}
}
