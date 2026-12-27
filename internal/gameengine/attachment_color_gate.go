package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// attachment_color_gate.go — "As long as enchanted creature is <X>, it
// gets +1/+1 and has <keyword>" on Auras and Equipment.
//
// Steel of the Godhead and its cycle ("... is white, it gets +1/+1 and has
// lifelink") were registered by nothing (tape r6 g502). The colour form was
// handled first; the same conditional_static carries other subjects that
// were still dropped: "is legendary" (Combat Research +1/+1, tape r18
// g1702 and r19 g1802: Lyse Hext and Ragost hit for their base power;
// Champion's Helm hexproof, Gimli's Axe menace, Hero's Heirloom trample and
// haste), "is a Human" (Sharpened Pitchfork +1/+1, Butcher's Cleaver
// lifelink, Heavy Mattock's additional +1/+1, Equestrian Skill, Hope Against
// Hope, Harvest Hand), "is a Human or an Angel" (Bladed Bracers).
//
// The subject is read from the creature's printed card data (colours,
// supertypes, subtypes): the predicate runs inside the layer computation,
// so it can't ask for layered characteristics without recursing. A clause
// this grammar doesn't fully read registers nothing.
var reAttachedGate = regexp.MustCompile(`^as long as (?:enchanted|equipped) creature is (.+?), it (.+)$`)

var reAttachedGateGets = regexp.MustCompile(`^gets (?:an additional )?([+-]\d+)/([+-]\d+)(?: and (.+))?$`)

// attachedGateSubject turns "white" / "legendary" / "a human" / "a human
// or an angel" into a predicate over the attached creature.
func attachedGateSubject(subj string) (func(t *Permanent) bool, bool) {
	subj = strings.TrimSpace(subj)
	if letter, ok := blockerColorLetter[subj]; ok {
		return func(t *Permanent) bool { return t.Card != nil && CardHasColor(t.Card, letter) }, true
	}
	if subj == "legendary" {
		return func(t *Permanent) bool { return isLegendaryPerm(t) }, true
	}
	var subs []string
	for _, part := range strings.Split(subj, " or ") {
		part = strings.TrimSpace(part)
		w, ok := strings.CutPrefix(part, "a ")
		if !ok {
			w, ok = strings.CutPrefix(part, "an ")
		}
		if !ok || w == "" || strings.Contains(w, " ") || !isCreatureTypeWord(w) {
			return nil, false
		}
		subs = append(subs, w)
	}
	if len(subs) == 0 {
		return nil, false
	}
	return func(t *Permanent) bool {
		if t.Card == nil {
			return false
		}
		for _, w := range subs {
			if permHasSubtypeLoose(t, w) || permIsChangeling(t) {
				return true
			}
		}
		return false
	}, true
}

// attachedGateGrants reads "has lifelink" / "has trample and haste" / "can't
// be blocked" into grantable keywords. ok=false for anything else.
func attachedGateGrants(s string) ([]string, bool) {
	s = strings.TrimSpace(s)
	if s == "can't be blocked" {
		return []string{"unblockable"}, true
	}
	rest, ok := strings.CutPrefix(s, "has ")
	if !ok {
		return nil, false
	}
	rest = strings.ReplaceAll(rest, ", and ", ", ")
	rest = strings.ReplaceAll(rest, " and ", ", ")
	var out []string
	for _, kw := range strings.Split(rest, ",") {
		kw = strings.TrimSpace(kw)
		if !attachmentGrantableKeywords[kw] {
			return nil, false
		}
		out = append(out, kw)
	}
	return out, len(out) > 0
}

func registerAttachedColorGates(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	for i, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil {
			continue
		}
		raw := strings.TrimRight(strings.ToLower(strings.TrimSpace(st.Raw)), ".")
		m := reAttachedGate.FindStringSubmatch(raw)
		if m == nil {
			continue
		}
		subject, ok := attachedGateSubject(m[1])
		if !ok {
			continue
		}
		pow, tough, hasPT := 0, 0, false
		var kws []string
		if g := reAttachedGateGets.FindStringSubmatch(m[2]); g != nil {
			pow, _ = strconv.Atoi(g[1])
			tough, _ = strconv.Atoi(g[2])
			hasPT = true
			if g[3] != "" {
				// "and has ward {1}": the P/T half still applies; a grant
				// this file can't confer is left off.
				kws, _ = attachedGateGrants(g[3])
			}
		} else if k, ok := attachedGateGrants(m[2]); ok {
			kws = k
		} else {
			continue
		}
		src := p
		pred := func(_ *GameState, t *Permanent) bool {
			return src.AttachedTo != nil && t == src.AttachedTo && subject(t)
		}
		disc := "ast-attach-colorgate-" + itoaLayers(i)
		if hasPT {
			registerAnthemPT(gs, p, pow, tough, disc, pred)
		}
		for _, kw := range kws {
			registerKeywordGrant(gs, p, kw, disc+"-"+kw, pred)
		}
	}
}
