package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// counter_replacement_plus_one.go — "If one or more counters would be put
// on an artifact or creature you control, that many plus one of each of
// those kinds of counters are put on that permanent instead." (Winding
// Constrictor), "If one or more +1/+1 counters would be put on a creature
// you control, that many plus one +1/+1 counters are put on it instead"
// (Michelangelo, High Score, Solid Ground, Kami of Whispered Hopes,
// Caradora, Benevolent Hydra, Mowu, Doc Samson, Pir ...).
//
// Only Hardened Scales, Conclave Mentor and Ozolith were registered (by
// name); every other card with the same replacement (CR 614.1a, 122.6)
// added nothing. The static's text now registers the shared +1 counter
// replacement on the would_put_counter chain, which every counter
// placement — including "enters with N counters" — goes through.

var reCounterPlusOne = regexp.MustCompile(`^if (?:one or more (\+1/\+1 )?counters would be put on|you would put one or more (\+1/\+1 )?counters on) (another creature you control|a creature you control|an artifact or creature you control|a permanent you control|a permanent your team controls|a creature or vehicle you control|~|this creature), (?:put )?that many plus one (?:\+1/\+1 counters|of each of those kinds of counters) (?:are put |is put )?on (?:it|that permanent|that creature) instead\.?$`)

// counterPlusOneNamed are registered by name elsewhere.
var counterPlusOneNamed = map[string]bool{
	"Hardened Scales": true, "Conclave Mentor": true, "Ozolith, the Shattered Spire": true,
}

func registerCounterPlusOne(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil || counterPlusOneNamed[p.Card.DisplayName()] {
		return
	}
	for _, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Condition != nil {
			continue
		}
		m := reCounterPlusOne.FindStringSubmatch(strings.ToLower(strings.TrimSpace(st.Raw)))
		if m == nil {
			continue
		}
		plusOneOnly := m[1] != "" || m[2] != ""
		scope := m[3]
		hid := handlerKey(p.Card.DisplayName(), "plus1_text", p)
		if gs.hasReplacementHandler(hid) {
			return
		}
		src := p
		gs.RegisterReplacement(&ReplacementEffect{
			EventType:      "would_put_counter",
			HandlerID:      hid,
			SourcePerm:     p,
			ControllerSeat: p.Controller,
			Timestamp:      p.Timestamp,
			Category:       CategoryOther,
			Applies: func(gs *GameState, ev *ReplEvent) bool {
				t := ev.TargetPerm
				if t == nil || ev.Count() <= 0 {
					return false
				}
				if plusOneOnly && ev.String("counter_type") != "+1/+1" {
					return false
				}
				switch scope {
				case "~", "this creature":
					return t == src
				}
				if t.Controller != src.Controller {
					return false
				}
				switch scope {
				case "another creature you control":
					return t != src && gs.IsCreatureOf(t)
				case "a creature you control":
					return gs.IsCreatureOf(t)
				case "an artifact or creature you control":
					return gs.IsCreatureOf(t) || gs.HasTypeOf(t, "artifact")
				case "a creature or vehicle you control":
					return gs.IsCreatureOf(t) || gs.HasSubtypeOf(t, "vehicle") || cardHasSubtype(t.Card, "vehicle")
				}
				return true // a permanent you control / your team controls
			},
			ApplyFn: func(gs *GameState, ev *ReplEvent) {
				ev.SetCount(ev.Count() + 1)
				gs.LogEvent(Event{
					Kind: "replacement_applied", Seat: src.Controller, Source: src.Card.DisplayName(),
					Amount: ev.Count(), Details: map[string]interface{}{"rule": "614.1a", "effect": "plus_one_counter"},
				})
			},
		})
		addProvidesReplacements(p, ReplacementSpec{Name: p.Card.DisplayName(), EventType: "would_put_counter", Category: CategoryOther, HandlerID: hid})
		return
	}
}
