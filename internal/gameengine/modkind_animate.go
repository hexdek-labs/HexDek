package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// modkind_animate.go — manland / creature-land animation (CR §706).
//
// Two parser shapes reach here:
//
//   animate          args = [power, toughness, (type)]  — the "Restless"
//                    cycle and newer becomes-a-N/N lands. (was already
//                    handled inline in resolve_helpers.go; now routed
//                    through applyAnimateUntilEOT so the added creature
//                    type is reverted at cleanup.)
//
//   animate_subject  args = [["subj","this land"],["pt","2/1"],
//                    ["descr","blue faerie"],["type","creature"]] —
//                    24 iconic manlands (Mutavault, Mishra's Factory,
//                    Inkmoth/Blinkmoth Nexus, Treetop Village, Faerie
//                    Conclave, Ghitu Encampment, …). This shape had NO
//                    handler and fell through the switch default — every
//                    one of these lands was INERT (activating did
//                    nothing). This file makes them animate.
//
// Scope / known limitations (documented in the audit report):
//   - Keywords printed on the manland ("with flying/trample/first
//     strike/vigilance") are not in the structured args (raw-only), so
//     they are not granted — same pre-existing limitation as the plain
//     `animate` case.
//   - Subtypes from the description are not added (only the core
//     creature / artifact types) to avoid parsing noise from truncated
//     descr text.
//   - Summoning sickness: lands enter with SummoningSick unset, so a
//     manland played AND animated on the same turn is not prevented from
//     attacking. This pre-dates the fix (affects the plain `animate`
//     cards too) and needs a land-ETB sickness change to close.

var reAnimatePT = regexp.MustCompile(`(\d+)/(\d+)`)

// applyAnimateUntilEOT turns src into a creature with the given P/T and
// extra card types until end of turn (CR §706/§613 layer 7b for P/T,
// layer 4 for the type-add). The P/T is an until-EOT Modification (auto-
// reverted by the §514.2 cleanup); the added types are recorded in
// src.AnimatedAddedTypes and stripped by the same cleanup so the land
// does not remain a creature once the turn ends. SummoningSick is left
// untouched — animation does not change how long the permanent has been
// under its controller's control.
func applyAnimateUntilEOT(gs *GameState, src *Permanent, pow, tough int, addTypes []string) {
	if gs == nil || src == nil || src.Card == nil {
		return
	}
	src.Modifications = append(src.Modifications, Modification{
		Power:     pow - src.Card.BasePower,
		Toughness: tough - src.Card.BaseToughness,
		Duration:  "until_end_of_turn",
		Timestamp: gs.NextTimestamp(),
	})
	addType := func(t string) {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" || src.hasType(t) {
			return
		}
		src.Card.Types = append(src.Card.Types, t)
		src.AnimatedAddedTypes = append(src.AnimatedAddedTypes, t)
	}
	for _, t := range addTypes {
		addType(t)
	}
	// A becomes-a-creature animation always grants the creature type.
	addType("creature")
	gs.InvalidateCharacteristicsCache()
}

// resolveAnimateSubject parses the `animate_subject` key/value arg pairs
// and animates the source land (CR §706). Targeted variants (Mech Hangar
// "target vehicle") are not self-animations and are left for a per_card
// handler — logged as a gap rather than mis-animating the land itself.
func resolveAnimateSubject(gs *GameState, src *Permanent, e *gameast.ModificationEffect) {
	if gs == nil || src == nil || src.Card == nil {
		return
	}
	fields := map[string]string{}
	for _, a := range e.Args {
		pair, ok := a.([]interface{})
		if !ok || len(pair) != 2 {
			continue
		}
		k, _ := pair[0].(string)
		v, _ := pair[1].(string)
		fields[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
	}

	subj := strings.ToLower(fields["subj"])
	if resolveTargetBecomesType(gs, src, subj, fields) {
		return
	}
	if subj != "" && !animateSelfSubject(subj) {
		gs.LogEvent(Event{
			Kind:   "animate_subject_skipped",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"subj":   subj,
				"reason": "non_self_subject_needs_per_card",
			},
		})
		return
	}

	pow, tough, ok := parseAnimatePT(fields["pt"])
	if !ok {
		// Mutavault / Soulstone Sanctuary / Faceless Haven carry the P/T
		// in the description ("2/2", "3/3", "4/3") with an empty pt arg.
		pow, tough, ok = parseAnimatePT(fields["descr"])
	}
	if !ok {
		gs.LogEvent(Event{
			Kind:   "animate_subject_skipped",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{"reason": "no_power_toughness"},
		})
		return
	}

	types := []string{}
	blob := strings.ToLower(fields["type"] + " " + fields["descr"])
	if strings.Contains(blob, "artifact") {
		types = append(types, "artifact")
	}
	types = append(types, "creature")

	applyAnimateUntilEOT(gs, src, pow, tough, types)
	gs.LogEvent(Event{
		Kind:   "animate",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Details: map[string]interface{}{
			"power":     pow,
			"toughness": tough,
			"types":     types,
			"shape":     "animate_subject",
		},
	})
}

// animateSelfSubject reports whether the animate subject phrase refers to
// the source permanent itself.
func animateSelfSubject(subj string) bool {
	switch subj {
	case "this land", "this permanent", "this creature", "~", "it", "this":
		return true
	}
	return strings.HasPrefix(subj, "this ")
}

// parseAnimatePT extracts an "N/M" power/toughness from a string.
func parseAnimatePT(s string) (int, int, bool) {
	m := reAnimatePT.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return 0, 0, false
	}
	pow, err1 := strconv.Atoi(m[1])
	tough, err2 := strconv.Atoi(m[2])
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	return pow, tough, true
}

// resolveBecomesCreatureSubject handles the parser's
// `becomes_creature_subject` shape for the SELF-animating artifacts:
//
//	{4}: this artifact becomes a 4/4 artifact creature until end of turn
//	    → [["type","artifact creature"],["pt","4/4"]]          (Firdoch Core)
//	{W}{U}: this artifact becomes a 2/2 white and blue bird artifact
//	    creature with flying until end of turn                  (Azorius Keyrune)
//
// The node carries no subject; the self-animations are exactly the ones
// with a concrete printed "N/M" P/T. Targeted animations ("target artifact
// becomes an artifact creature with power and toughness each equal to its
// mana value" — Karn, Sydri, Tezzeret), "becomes the creature type of your
// choice" (Mistform) and "becomes a copy of …" (Mirage Mirror) carry no
// P/T and are left unhandled (they stay visible as gaps). Returns true when
// it animated src.
func resolveBecomesCreatureSubject(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	if gs == nil || src == nil || src.Card == nil || e == nil {
		return false
	}
	fields := map[string]string{}
	for _, a := range e.Args {
		pair, ok := a.([]interface{})
		if !ok || len(pair) != 2 {
			continue
		}
		k, _ := pair[0].(string)
		v, _ := pair[1].(string)
		fields[strings.ToLower(strings.TrimSpace(k))] = strings.ToLower(strings.TrimSpace(v))
	}
	if strings.Contains(fields["type"], "power and toughness each equal to its mana value") && fields["pt"] == "" {
		return animateTargetArtifactByManaValue(gs, src)
	}
	pow, tough, ok := parseAnimatePT(fields["pt"])
	if !ok {
		return false
	}
	typeText := fields["type"]
	desc := typeText
	if i := strings.Index(desc, " until "); i >= 0 {
		desc = desc[:i]
	}
	kwText := ""
	if i := strings.Index(desc, " with "); i >= 0 {
		kwText = desc[i+len(" with "):]
		desc = desc[:i]
	}
	// Card types + creature subtypes from "<colors> <subtypes> artifact
	// creature". Colors and connectives are dropped.
	skip := map[string]bool{"white": true, "blue": true, "black": true, "red": true,
		"green": true, "colorless": true, "and": true, "a": true, "an": true, "creature": true}
	var types []string
	for _, w := range strings.Fields(desc) {
		if !skip[w] {
			types = append(types, w)
		}
	}
	applyAnimateUntilEOT(gs, src, pow, tough, types)
	// "with flying and first strike" — until-EOT grants (GrantedAbilities
	// is cleared by the cleanup sweep, like the animation itself).
	var kws []string
	if kwText != "" {
		for _, part := range strings.Split(strings.ReplaceAll(kwText, " and ", ","), ",") {
			if kw := strings.TrimSpace(part); grantableKeywordVocab[kw] {
				kws = append(kws, kw)
			}
		}
	}
	src.GrantedAbilities = append(src.GrantedAbilities, kws...)
	// Dimir Keyrune: "... until end of turn and can't be blocked this turn".
	if strings.Contains(typeText, "can't be blocked this turn") {
		kws = append(kws, "unblockable")
		src.GrantedAbilities = append(src.GrantedAbilities, "unblockable")
	}
	gs.InvalidateCharacteristicsCache()
	gs.LogEvent(Event{
		Kind:   "animate",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Details: map[string]interface{}{
			"power":     pow,
			"toughness": tough,
			"types":     types,
			"keywords":  kws,
			"shape":     "becomes_creature_subject",
		},
	})
	return true
}

// resolveModificationGap records an unhandled Modification exactly as
// resolveModificationEffect's default arm does (modification_effect event,
// parser_gap flag on the source, parser_gap event), for cases that handle
// SOME shapes of a kind and must keep the rest visible.
func resolveModificationGap(gs *GameState, src *Permanent, e *gameast.ModificationEffect) {
	if gs == nil || e == nil {
		return
	}
	gs.LogEvent(Event{
		Kind:   "modification_effect",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Details: map[string]interface{}{
			"mod_kind": e.ModKind,
			"args":     e.Args,
		},
	})
	if src != nil {
		if src.Flags == nil {
			src.Flags = map[string]int{}
		}
		src.Flags["parser_gap"]++
	}
	gs.LogEvent(Event{
		Kind:   "parser_gap",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Details: map[string]interface{}{
			"snippet": e.ModKind,
			"reason":  "unhandled_modification_effect",
		},
	})
}

// resolveTargetBecomesType handles "{T}: Target nonland permanent becomes an
// artifact in addition to its other types until end of turn" (Liquimetal
// Torque) and "target land becomes an artifact ..." (Myr Landshaper): a
// type is added to a target, with no power/toughness. It used to be
// skipped as a non-self animation, so nothing happened (#1399). Your own
// permanents that lack the type are preferred (metalcraft / affinity).
func resolveTargetBecomesType(gs *GameState, src *Permanent, subj string, fields map[string]string) bool {
	if fields["pt"] != "" {
		return false
	}
	descr := strings.ToLower(fields["descr"])
	if descr != "a" && descr != "an" {
		return false
	}
	typ := strings.ToLower(strings.TrimSpace(fields["type"]))
	switch typ {
	case "artifact", "enchantment", "land":
	default:
		return false
	}
	var ok func(*Permanent) bool
	switch subj {
	case "target nonland permanent":
		ok = func(p *Permanent) bool { return !p.IsLand() }
	case "target land":
		ok = func(p *Permanent) bool { return p.IsLand() }
	case "target permanent":
		ok = func(*Permanent) bool { return true }
	default:
		return false
	}
	var pick *Permanent
	for _, own := range []bool{true, false} {
		for i, seat := range gs.Seats {
			if seat == nil || (i == src.Controller) != own {
				continue
			}
			for _, p := range seat.Battlefield {
				if p == nil || p.Card == nil || p.PhasedOut || p.hasType(typ) || !ok(p) {
					continue
				}
				if !own && !CanBeTargetedBy(gs, p, src.Controller) {
					continue
				}
				pick = p
				break
			}
			if pick != nil {
				break
			}
		}
		if pick != nil {
			break
		}
	}
	if pick == nil {
		return true
	}
	pick.Card.Types = append(pick.Card.Types, typ)
	pick.AnimatedAddedTypes = append(pick.AnimatedAddedTypes, typ)
	gs.InvalidateCharacteristicsCache()
	gs.LogEvent(Event{
		Kind:   "type_added",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Details: map[string]interface{}{
			"target":   pick.Card.DisplayName(),
			"type":     typ,
			"duration": "until_end_of_turn",
		},
	})
	return true
}

// animateTargetArtifactByManaValue: "target noncreature artifact becomes
// an artifact creature with power and toughness each equal to its mana
// value until end of turn" (Sydri, Galvanic Genius; Karn's Touch; Karn,
// Silver Golem). The node carries no target, so the target is chosen at
// resolution: the controller's own noncreature artifact with the greatest
// mana value (a mana value 0 artifact would die as a 0/0, so it is never
// picked). Returns false when there is no such artifact.
func animateTargetArtifactByManaValue(gs *GameState, src *Permanent) bool {
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	var pick *Permanent
	best := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.Card == nil || p.PhasedOut || !p.IsArtifact() || p.IsCreature() {
			continue
		}
		if mv := manaCostOf(p.Card); mv > best {
			pick, best = p, mv
		}
	}
	if pick == nil {
		return false
	}
	applyAnimateUntilEOT(gs, pick, best, best, []string{"artifact"})
	gs.LogEvent(Event{
		Kind:   "animate",
		Seat:   seat,
		Source: sourceName(src),
		Details: map[string]interface{}{
			"target":    pick.Card.DisplayName(),
			"power":     best,
			"toughness": best,
			"shape":     "becomes_creature_subject_mana_value",
		},
	})
	return true
}
