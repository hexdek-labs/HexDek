package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// etb_trigger_text.go — the enter-trigger statics, read from their text:
//
//   - "If a permanent entering causes a triggered ability of a permanent you
//     control to trigger, that ability triggers an additional time." (Elesh
//     Norn, Mother of Machines; Starfield Vocalist; Virtue of Knowledge;
//     with a narrower subject: Naban "a Wizard you control", Traveling
//     Chocobo "a land or Bird you control"). CR 603.2d.
//   - "Permanents entering don't cause abilities of permanents your
//     opponents control to trigger." (Elesh Norn) and "Artifacts and
//     creatures entering don't cause abilities to trigger." (Doorkeeper
//     Thrull). CR 603.2.
//
// Panharmonicon, Yarok and Ancient Greenwarden are registered by name
// (replacement.go) and Torpor Orb's exported kind by etb_trigger_stopper.go;
// those are skipped here. Both effects ride the would_fire_etb_trigger
// chain every enter trigger asks.

var (
	reETBDoubler = regexp.MustCompile(`^if (a permanent|an? [a-z ]+?) entering(?: the battlefield)? causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time$`)
	reETBStopper = regexp.MustCompile(`^(permanents|creatures|artifacts and creatures) entering don'?t cause abilities( of permanents your opponents control)? to trigger$`)
)

var etbTextNamed = map[string]bool{
	"Panharmonicon": true, "Yarok, the Desecrated": true, "Ancient Greenwarden": true,
}

func registerETBTriggerText(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil || etbTextNamed[p.Card.DisplayName()] {
		return
	}
	var placeholders []int
	for i, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Condition != nil || (st.Modification != nil && st.Modification.ModKind == "suppress_etb_triggers") {
			continue
		}
		if placeholderAbilityText(st.Raw) {
			placeholders = append(placeholders, i)
			continue
		}
		registerETBTextLine(gs, p, i, st.Raw)
	}
	// A card whose statics exported as "<per-card:...>" placeholders keeps
	// its printed text in AST.OracleText (Elesh Norn, Mother of Machines):
	// read the doubler / stopper sentences from there, one per placeholder.
	if len(placeholders) == 0 {
		return
	}
	k := 0
	for _, line := range strings.Split(p.Card.AST.OracleText, "\n") {
		if k >= len(placeholders) {
			break
		}
		if registerETBTextLine(gs, p, placeholders[k], line) {
			k++
		}
	}
}

// registerETBTextLine registers the doubler or stopper one sentence reads
// as, and reports whether it was one.
func registerETBTextLine(gs *GameState, p *Permanent, idx int, text string) bool {
	raw := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(text)), ".")
	if m := reETBDoubler.FindStringSubmatch(raw); m != nil {
		registerETBTextDoubler(gs, p, idx, enteringMatcher(m[1]))
		return true
	}
	if m := reETBStopper.FindStringSubmatch(raw); m != nil {
		registerETBTextStopper(gs, p, idx, enteringMatcher(m[1]), m[2] != "")
		return true
	}
	return false
}

// enteringMatcher turns the subject ("a permanent", "an artifact or
// creature", "a land or bird you control", "artifacts and creatures") into
// a test of the entering permanent.
func enteringMatcher(subject string) func(gs *GameState, src, entering *Permanent) bool {
	s := strings.TrimSpace(subject)
	youControl := strings.HasSuffix(s, " you control")
	s = strings.TrimSuffix(s, " you control")
	s = strings.TrimPrefix(strings.TrimPrefix(s, "a "), "an ")
	var kinds []string
	for _, k := range regexp.MustCompile(` or | and `).Split(s, -1) {
		k = strings.TrimSuffix(strings.TrimSpace(k), "s")
		if k != "" {
			kinds = append(kinds, k)
		}
	}
	return func(gs *GameState, src, entering *Permanent) bool {
		if entering == nil {
			return false
		}
		if youControl && entering.Controller != src.Controller {
			return false
		}
		for _, k := range kinds {
			if k == "permanent" || gs.HasTypeOf(entering, k) || cardHasSubtype(entering.Card, k) {
				return true
			}
		}
		return false
	}
}

func registerETBTextDoubler(gs *GameState, p *Permanent, idx int, entering func(*GameState, *Permanent, *Permanent) bool) {
	hid := handlerKey(p.Card.DisplayName(), "etb_text_dbl_"+itoaRepl(idx), p)
	if gs.hasReplacementHandler(hid) {
		return
	}
	gs.RegisterReplacement(&ReplacementEffect{
		EventType: "would_fire_etb_trigger", HandlerID: hid, SourcePerm: p,
		ControllerSeat: p.Controller, Timestamp: p.Timestamp, Category: CategoryOther,
		Applies: func(gs *GameState, ev *ReplEvent) bool {
			return ev.Source != nil && ev.Source.Controller == p.Controller && ev.Count() > 0 && entering(gs, p, ev.TargetPerm)
		},
		ApplyFn: func(gs *GameState, ev *ReplEvent) {
			ev.SetCount(ev.Count() + 1)
			gs.LogEvent(Event{Kind: "replacement_applied", Seat: p.Controller, Source: p.Card.DisplayName(),
				Amount: ev.Count(), Details: map[string]interface{}{"rule": "603.2d", "effect": "etb_trigger_extra"}})
		},
	})
}

func registerETBTextStopper(gs *GameState, p *Permanent, idx int, entering func(*GameState, *Permanent, *Permanent) bool, opponentsOnly bool) {
	hid := handlerKey(p.Card.DisplayName(), "etb_text_stop_"+itoaRepl(idx), p)
	if gs.hasReplacementHandler(hid) {
		return
	}
	gs.RegisterReplacement(&ReplacementEffect{
		EventType: "would_fire_etb_trigger", HandlerID: hid, SourcePerm: p,
		ControllerSeat: p.Controller, Timestamp: p.Timestamp, Category: CategoryOther,
		Applies: func(gs *GameState, ev *ReplEvent) bool {
			if !entering(gs, p, ev.TargetPerm) {
				return false
			}
			return !opponentsOnly || (ev.Source != nil && ev.Source.Controller != p.Controller)
		},
		ApplyFn: func(gs *GameState, ev *ReplEvent) {
			ev.Cancelled = true
			ev.SetCount(0)
			gs.LogEvent(Event{Kind: "replacement_applied", Seat: p.Controller, Source: p.Card.DisplayName(),
				Details: map[string]interface{}{"rule": "603.2", "effect": "etb_trigger_suppressed"}})
		},
	})
}
