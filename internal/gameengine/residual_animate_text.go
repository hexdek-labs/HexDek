package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// residual_animate_text.go — "<subject> becomes a 4/4 Elemental creature
// with haste until end of turn" (Clan Guildmage, Elemental Uprising,
// Llanowar Loamspeaker), "until end of turn, ~ becomes a 5/5 Werewolf
// creature with trample, indestructible, and haste" (Arlinn), "target
// artifact or creature becomes an artifact creature with base power and
// toughness 4/4 until end of turn" (I Am Iron Man, Suit Up): animations the
// exporter left as text. The subject (this permanent, "it", or the
// announced target) becomes a creature of that size with those types and
// keywords until end of turn (CR 611.2, layer 4 / 7b; the existing
// applyAnimateUntilEOT). Only an explicit "until end of turn" duration is
// read; "for as long as ..." and permanent animations stay unread.

var (
	reAnimTextNN = regexp.MustCompile(`^(~|this [a-z]+|target [a-z ]+?|it|that creature|that land) becomes (?:an? )?(\d+)/(\d+) ([a-z ,]*?)creature(?: with ([a-z ,]+?))?(?: in addition to its other types)?(?: that's still a land)?$`)
	reAnimTextBase = regexp.MustCompile(`^(~|this [a-z]+|target [a-z ]+?|it|that creature) becomes (?:an? )?([a-z ,]*?)creature with base power and toughness (\d+)/(\d+)(?: in addition to its other types)?(?:,? and gains ([a-z ,]+?)| with ([a-z ,]+?))?$`)
)

func resolveAnimateText(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil {
		return false
	}
	low := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	body, eot := low, false
	if r, ok := strings.CutPrefix(body, "until end of turn, "); ok {
		body, eot = r, true
	} else if r, ok := strings.CutSuffix(body, " until end of turn"); ok {
		body, eot = r, true
	}
	if !eot || strings.Contains(body, "until end of turn") {
		return false
	}
	var subj, desc, kwText string
	var pow, tough int
	if m := reAnimTextNN.FindStringSubmatch(body); m != nil {
		subj, desc, kwText = m[1], m[4], m[5]
		pow, _ = strconv.Atoi(m[2])
		tough, _ = strconv.Atoi(m[3])
	} else if m := reAnimTextBase.FindStringSubmatch(body); m != nil {
		subj, desc = m[1], m[2]
		pow, _ = strconv.Atoi(m[3])
		tough, _ = strconv.Atoi(m[4])
		kwText = m[5]
		if kwText == "" {
			kwText = m[6]
		}
	} else {
		return false
	}
	target := animateTextSubject(gs, src, subj)
	if target == nil || target.Card == nil {
		return false
	}
	var kws []string
	if kwText != "" {
		for _, part := range strings.Split(strings.ReplaceAll(kwText, " and ", ","), ",") {
			kw := strings.TrimSpace(part)
			if kw == "" {
				continue
			}
			if !grantableKeywordVocab[kw] {
				return false // a keyword this reader cannot grant: leave the sentence unread
			}
			kws = append(kws, kw)
		}
	}
	skip := map[string]bool{"white": true, "blue": true, "black": true, "red": true, "green": true,
		"colorless": true, "and": true, "a": true, "an": true, "creature": true, "legendary": true}
	var types []string
	for _, w := range strings.Fields(strings.ReplaceAll(desc, ",", " ")) {
		if !skip[w] {
			types = append(types, w)
		}
	}
	applyAnimateUntilEOT(gs, target, pow, tough, types)
	target.GrantedAbilities = append(target.GrantedAbilities, kws...)
	gs.InvalidateCharacteristicsCache()
	gs.LogEvent(Event{Kind: "animate", Seat: controllerSeat(src), Source: sourceName(src),
		Details: map[string]interface{}{"power": pow, "toughness": tough, "types": types, "keywords": kws, "shape": "text"}})
	return true
}

func animateTextSubject(gs *GameState, src *Permanent, subj string) *Permanent {
	switch {
	case subj == "~" || strings.HasPrefix(subj, "this "):
		if src != nil && permanentOnBattlefield(gs, src) {
			return src
		}
		return nil
	case subj == "it" || subj == "that creature" || subj == "that land":
		if p := chainReferentPermanent(gs); p != nil {
			return p
		}
		if p := resolvingTriggerEventObject(gs); p != nil && permanentOnBattlefield(gs, p) {
			return p
		}
		return nil
	case strings.HasPrefix(subj, "target "):
		for _, t := range gs.announcedTargets {
			if t.Kind == TargetKindPermanent && t.Permanent != nil && permanentOnBattlefield(gs, t.Permanent) {
				return t.Permanent
			}
		}
	}
	return nil
}
