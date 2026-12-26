package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// residual_self_base_pt.go — "until end of turn, this creature has base
// power and toughness 5/3, gains trample, and isn't a Human" (Werewolf
// Pack Leader, tape r9 g805). The ability resolved as a parsed_effect_
// residual doing nothing, so the 3/3 Pack Leader kept attacking for 3.
// Same self-only wording on Marsh Flitter, Flexible Waterbender, Brokers
// Initiate, Risen Riptide, Bramblefort Fink and Mirkwood Meditator.
//
// The base P/T is a layer 7b set (CR 613.4b) until end of turn, keywords
// are granted until end of turn, and "isn't a <type>" removes that
// subtype in layer 4 until end of turn. Only the source itself ("this
// creature" / "~") is handled; a target or a mass subject is refused.

var (
	reSelfBasePTLead = regexp.MustCompile(`^(?:until end of turn, )?(?:this creature|~) has base power and toughness (\d+)/(\d+)(.*?)(?: until end of turn)?\.?$`)
	reSelfBasePTMay  = regexp.MustCompile(`^you may have (?:this creature's|~'s) base power and toughness become (\d+)/(\d+) until end of turn\.?$`)
	reSelfIsntA      = regexp.MustCompile(`^isn't an? ([a-z]+)$`)
	// "until end of turn, ~'s base power and toughness become 6/6 and they
	// gain trample" (Moon Girl and Devil Dinosaur, tape r11 g1001 #387:
	// its second-draw trigger resolved doing nothing).
	reSelfBasePTBecome = regexp.MustCompile(`^until end of turn, (?:this creature's|~'s) base power and toughness become (\d+)/(\d+)(?: and (?:it|they) gains? ([a-z, ]+?))?\.?$`)
)

// resolveSelfBasePTResidual applies the wording above to src. Returns
// false for anything it doesn't fully understand.
func resolveSelfBasePTResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || src == nil || src.Card == nil || !src.IsCreature() {
		return false
	}
	low := strings.TrimSpace(strings.ToLower(raw))
	var pw, tg, tail string
	if m := reSelfBasePTMay.FindStringSubmatch(low); m != nil {
		pw, tg = m[1], m[2]
	} else if m := reSelfBasePTBecome.FindStringSubmatch(low); m != nil {
		pw, tg = m[1], m[2]
		if m[3] != "" {
			tail = "gains " + m[3]
		}
	} else if m := reSelfBasePTLead.FindStringSubmatch(low); m != nil {
		// The duration must be stated (leading or trailing); a bare
		// "has base power and toughness 5/5" is a static.
		if !strings.HasPrefix(low, "until end of turn") && !strings.HasSuffix(strings.TrimSuffix(low, "."), "until end of turn") {
			return false
		}
		pw, tg, tail = m[1], m[2], m[3]
	} else {
		return false
	}
	var kws, removeTypes []string
	tail = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(tail), ","))
	if tail != "" {
		parts := strings.Split(strings.ReplaceAll(tail, ", and ", ", "), ", ")
		if len(parts) == 1 {
			parts = strings.Split(tail, " and ")
		}
		for _, part := range parts {
			part = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(part), "and "))
			switch {
			case strings.HasPrefix(part, "gains "):
				ks := parseGrantableKeywords(strings.TrimPrefix(part, "gains "))
				if len(ks) == 0 {
					return false
				}
				kws = append(kws, ks...)
			case reSelfIsntA.MatchString(part):
				removeTypes = append(removeTypes, reSelfIsntA.FindStringSubmatch(part)[1])
			default:
				return false
			}
		}
	}
	p, _ := strconv.Atoi(pw)
	t, _ := strconv.Atoi(tg)
	name := sourceName(src)
	RegisterSetPT(gs, src, p, t, DurationEndOfTurn, name, "self_base_pt")
	for _, kw := range kws {
		if !permHasGranted(src, kw) {
			src.GrantedAbilities = append(src.GrantedAbilities, kw)
		}
	}
	for _, ty := range removeTypes {
		registerRemoveTypeEOT(gs, src, ty, name)
	}
	gs.InvalidateCharacteristicsCache()
	gs.LogEvent(Event{
		Kind:   "set_base_pt",
		Seat:   src.Controller,
		Source: name,
		Details: map[string]interface{}{
			"power":     p,
			"toughness": t,
			"keywords":  kws,
			"loses":     removeTypes,
			"duration":  DurationEndOfTurn,
		},
	})
	return true
}

// registerRemoveTypeEOT removes one type from target until end of turn
// (layer 4, CR 613.1d).
func registerRemoveTypeEOT(gs *GameState, target *Permanent, typ, sourceCardName string) {
	ts := gs.NextTimestamp()
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer:          LayerType,
		Timestamp:      ts,
		SourcePerm:     target,
		SourceCardName: sourceCardName,
		ControllerSeat: target.Controller,
		HandlerID:      "removetype:" + typ + ":" + sourceCardName + ":" + itoaLayers(target.Timestamp) + ":" + itoaLayers(ts),
		Duration:       DurationEndOfTurn,
		ApplyFn: func(_ *GameState, p *Permanent, chars *Characteristics) {
			if p != target {
				return
			}
			kept := chars.Types[:0:0]
			for _, ty := range chars.Types {
				if !strings.EqualFold(ty, typ) {
					kept = append(kept, ty)
				}
			}
			chars.Types = kept
			kept = chars.Subtypes[:0:0]
			for _, ty := range chars.Subtypes {
				if !strings.EqualFold(ty, typ) {
					kept = append(kept, ty)
				}
			}
			chars.Subtypes = kept
		},
	})
}
