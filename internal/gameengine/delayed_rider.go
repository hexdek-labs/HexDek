package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// delayed_rider.go — "Create a 3/1 Vampire token … Sacrifice it at the
// beginning of the next end step." (Hungry for More), "Exile it at the
// beginning of the next end step" (Elemental Appeal, Chandra, Flamecaller),
// "Destroy this artifact at the beginning of the next end step" (Rocket
// Launcher).
//
// The exporter splits such a sentence into the action ("sacrifice it") and
// a separate delayed_trigger marker Static ("at the beginning of the next
// end step"). The action then ran at once against whatever "it" meant at
// that moment (usually nothing, or the source itself), and the marker
// registered a delayed trigger with no effect. This glues the two back
// together: the action becomes the body of a delayed triggered ability
// (CR 603.7) that acts on the object the sentence named when it was
// created (CR 603.7c): the tokens the same resolution just created, else
// the object the resolution last acted on, else the source for "this
// <permanent>".

const delayedRiderKind = "delayed_rider"

// delayedRiderMarker reports whether st is a bare delayed_trigger marker
// ("at the beginning of the next end step") and returns its text.
func delayedRiderMarker(st *gameast.Static) (string, bool) {
	if st == nil || st.Modification == nil || st.Condition != nil || st.Modification.ModKind != "delayed_trigger" {
		return "", false
	}
	for _, a := range st.Modification.Args {
		if _, ok := a.(gameast.Effect); ok {
			return "", false
		}
	}
	raw := strings.ToLower(modArgString(st.Modification.Args, 0))
	if raw == "" {
		raw = strings.ToLower(st.Raw)
	}
	if delayedRiderTiming(raw) == "" {
		return "", false
	}
	return raw, true
}

// delayedRiderTiming maps the marker's text to a DelayedTrigger.TriggerAt.
func delayedRiderTiming(raw string) string {
	switch {
	case strings.Contains(raw, "your next end step"):
		return "your_next_end_step"
	case strings.Contains(raw, "next end step"):
		return "next_end_step"
	case strings.Contains(raw, "your next upkeep"):
		return "your_next_upkeep"
	case strings.Contains(raw, "next upkeep"):
		return "next_upkeep"
	case strings.Contains(raw, "end of combat"):
		return "end_of_combat"
	}
	return ""
}

// delayedRiderAction reports whether eff is an action a delayed rider can
// defer: sacrifice / exile / destroy / bounce of "it" or of the source.
func delayedRiderAction(eff gameast.Effect) (gameast.Filter, bool) {
	var f gameast.Filter
	switch e := eff.(type) {
	case *gameast.Sacrifice:
		f = e.Query
	case *gameast.Exile:
		f = e.Target
	case *gameast.Destroy:
		f = e.Target
	case *gameast.Bounce:
		f = e.Target
	default:
		return f, false
	}
	if f.Targeted || (!isPronounBase(f.Base) && !delayedRiderSelfBase(f.Base)) {
		return f, false
	}
	return f, true
}

func delayedRiderSelfBase(base string) bool {
	switch base {
	case "self", "this", "this_creature", "this creature":
		return true
	}
	return false
}

// bindDelayedRider wraps the last effect of items into a delayed rider when
// st is a delayed_trigger marker following it. It reports whether st was
// consumed.
func bindDelayedRider(items []gameast.Effect, st *gameast.Static) bool {
	if len(items) == 0 {
		return false
	}
	raw, ok := delayedRiderMarker(st)
	if !ok {
		return false
	}
	last := items[len(items)-1]
	if _, ok := delayedRiderAction(last); !ok {
		return false
	}
	items[len(items)-1] = &gameast.ModificationEffect{ModKind: delayedRiderKind, Args: []interface{}{raw, last}}
	return true
}

// chainRecordCreatedTokens notes the tokens one create-token effect made, so
// a later "sacrifice it" / "exile them" in the same resolution can name them.
func chainRecordCreatedTokens(gs *GameState, perms []*Permanent) {
	if ch := currentChain(gs); ch != nil && len(perms) > 0 {
		ch.createdTokens = append([]*Permanent(nil), perms...)
	}
}

// resolveDelayedRider registers the deferred action against the objects it
// names now.
func resolveDelayedRider(gs *GameState, src *Permanent, e *gameast.ModificationEffect) {
	if gs == nil || len(e.Args) < 2 {
		return
	}
	raw, _ := e.Args[0].(string)
	action, _ := e.Args[1].(gameast.Effect)
	f, ok := delayedRiderAction(action)
	timing := delayedRiderTiming(raw)
	if !ok || timing == "" {
		return
	}
	var refs []*Permanent
	if delayedRiderSelfBase(f.Base) {
		if src != nil && permanentOnBattlefield(gs, src) {
			refs = []*Permanent{src}
		}
	} else if ch := currentChain(gs); ch != nil && f.Quantifier == "all" && len(ch.returned) > 0 {
		// "Exile / Sacrifice those creatures": every creature the
		// resolution returned (reanimate_those.go).
		refs = append(refs, ch.returned...)
	} else if ch := currentChain(gs); ch != nil && len(ch.createdTokens) > 0 {
		refs = append(refs, ch.createdTokens...)
	} else if p := chainReferentPermanent(gs); p != nil {
		refs = []*Permanent{p}
	} else if len(gs.pronounFrames) > 0 {
		if p := gs.pronounFrames[len(gs.pronounFrames)-1]; p != nil && permanentOnBattlefield(gs, p) {
			refs = []*Permanent{p}
		}
	}
	seat := controllerSeat(src)
	name := sourceName(src)
	if len(refs) == 0 {
		gs.LogEvent(Event{
			Kind: "parser_gap", Seat: seat, Source: name,
			Details: map[string]interface{}{"snippet": "delayed_rider_no_referent", "raw": raw},
		})
		return
	}
	gs.RegisterDelayedTrigger(&DelayedTrigger{
		TriggerAt:       timing,
		ControllerSeat:  seat,
		SourceCardName:  name,
		SourceTimestamp: gs.NextTimestamp(),
		OneShot:         true,
		EffectFn: func(gs *GameState) {
			for _, r := range refs {
				// The same object only: a token that left ceased, and a
				// card that left and came back is a new object (CR 400.7).
				if !permanentOnBattlefield(gs, r) {
					continue
				}
				if delayedRiderSelfBase(f.Base) {
					ResolveEffect(gs, r, action)
					continue
				}
				depth := pushPronounFrame(gs)
				gs.pronounFrames[len(gs.pronounFrames)-1] = r
				ResolveEffect(gs, src, action)
				popPronounFrame(gs, depth)
			}
		},
	})
	gs.LogEvent(Event{
		Kind: "delayed_trigger_registered", Seat: seat, Source: name,
		Details: map[string]interface{}{"trigger_at": timing, "raw": raw, "objects": len(refs), "rule": "603.7"},
	})
}
