package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// conditional_static_self_buff.go — "As long as <condition>, this creature
// gets +X/+Y [and has <keywords>]."
//
//	Gaelicat            "As long as you control two or more artifacts, this
//	                     creature gets +2/+0."
//	Scorpion Sentinel   "As long as you control seven or more lands, this
//	                     creature gets +3/+0."
//	Aerial Engineer     "As long as you control an artifact, this creature
//	                     gets +2/+0 and has flying."
//	Magmatic Channeler  "As long as there are four or more instant and/or
//	                     sorcery cards in your graveyard, this creature gets
//	                     +3/+1."
//
// The exporter files the sentence whole as a conditional_static Static with
// the same text as its Condition. staticGateFor knows how to read the
// condition, but no registrar ever read the effect: the bonus was never
// applied, whatever the board. 67 corpus statics have this shape.
//
// The condition goes through parsePTRider's "as long as" grammar (the one
// self_buff "gets +X/+Y as long as ..." riders already use); a condition it
// cannot answer leaves the static inert, as before. The P/T bonus is a
// layer 7c effect on the source; the keywords after "and has" are layer 6
// grants under the same condition. Any other tail ("and is all creature
// types", "can't be blocked", a quoted ability) is left alone — only the
// parts this file can read are applied.

var reCondStaticSelfBuff = regexp.MustCompile(`^as long as (.+?), (?:this creature|~|this permanent|this artifact|this vehicle|this enchantment) gets ([+-]\d+)/([+-]\d+)(.*)$`)

func registerConditionalStaticSelfBuffs(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	for i, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "conditional_static" {
			continue
		}
		m := reCondStaticSelfBuff.FindStringSubmatch(strings.ToLower(strings.TrimSpace(st.Raw)))
		if m == nil {
			continue
		}
		pow, _ := strconv.Atoi(m[2])
		tough, _ := strconv.Atoi(m[3])
		r, ok := parsePTRider(gs, p, "as long as "+m[1])
		if !ok || r.mult != nil {
			continue
		}
		var kws []string
		if tail, ok := strings.CutPrefix(strings.TrimSpace(m[4]), "and has "); ok {
			kws = parseAttachmentKeywords(tail)
		}
		registerConditionalStaticSelfBuff(gs, p, i, pow, tough, kws, r)
	}
}

func registerConditionalStaticSelfBuff(gs *GameState, p *Permanent, idx, pow, tough int, kws []string, r ptRider) {
	src := p
	// The gate is evaluated here rather than through the r178 static gate:
	// a condition such as "you control a red permanent" reads layered
	// characteristics, and asking the layer system from inside its own
	// predicate would recurse without end. While this effect's gate is
	// being answered, the effect itself counts as absent — it only ever
	// changes P/T and keywords, never what such a condition reads.
	evaluating := false
	pred := func(gs *GameState, t *Permanent) bool {
		if t != src || evaluating {
			return false
		}
		evaluating = true
		defer func() { evaluating = false }()
		if r.cond != nil && !r.cond(gs, src) {
			return false
		}
		return r.gate == nil || evalCondition(gs, src, r.gate)
	}
	disc := "ast-cond-static-buff-" + itoaLayers(idx)
	if pow != 0 || tough != 0 {
		registerAnthemPT(gs, p, pow, tough, disc, pred)
	}
	for _, kw := range kws {
		registerKeywordGrant(gs, p, kw, disc+"-"+kw, pred)
	}
}
