package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// attachment_restriction.go — #1292 (Whispersilk Cloak).
//
// "Enchanted creature can't attack or block" (Pacifism and ~25 siblings),
// "Enchanted creature can't block", "Equipped creature can't be blocked and
// has shroud" (Whispersilk Cloak, Protective Bubble), "… can't be blocked"
// (Aqueous Form, Hot Soup, Silver Shroud Costume) parse to
// aura_restriction / equip_restriction statics with the restriction as
// text. Both kinds were only logged, so every one of these Auras and
// Equipment did nothing. The plain wordings are applied here: attack and
// block restrictions are read by the combat legality checks, and "can't be
// blocked" / "has shroud" are layer-6 grants to the attached creature.
// Conditional or narrower wordings ("can't be blocked by black creatures",
// "as long as …", "can't attack you or planeswalkers you control") are left
// as before.

type attachmentRestriction struct {
	cantAttack, cantBlock, unblockable, shroud bool
}

func parseAttachmentRestriction(st *gameast.Static) (attachmentRestriction, bool) {
	var r attachmentRestriction
	if st == nil || st.Modification == nil {
		return r, false
	}
	switch st.Modification.ModKind {
	case "aura_restriction", "equip_restriction":
	default:
		return r, false
	}
	switch strings.ToLower(strings.TrimSpace(modArgString(st.Modification.Args, 0))) {
	case "attack":
		r.cantAttack = true
	case "block":
		r.cantBlock = true
	case "attack or block":
		r.cantAttack, r.cantBlock = true, true
	case "be blocked":
		r.unblockable = true
	case "be blocked and has shroud":
		r.unblockable, r.shroud = true, true
	default:
		return r, false
	}
	return r, true
}

// attachmentRestrictionsOn folds the restrictions of every Aura/Equipment
// attached to p.
func attachmentRestrictionsOn(gs *GameState, p *Permanent) attachmentRestriction {
	var out attachmentRestriction
	if gs == nil || p == nil {
		return out
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, a := range s.Battlefield {
			if a == nil || a.AttachedTo != p || a.PhasedOut || a.Card == nil || a.Card.AST == nil {
				continue
			}
			for _, ab := range a.Card.AST.Abilities {
				st, ok := ab.(*gameast.Static)
				if !ok {
					continue
				}
				if r, ok := parseAttachmentRestriction(st); ok {
					out.cantAttack = out.cantAttack || r.cantAttack
					out.cantBlock = out.cantBlock || r.cantBlock
				}
			}
		}
	}
	return out
}

// registerAttachmentRestrictionGrants registers the keyword halves ("can't
// be blocked" → unblockable, "has shroud" → shroud) for p's own
// aura_restriction / equip_restriction statics, scoped to whatever p is
// attached to.
func registerAttachmentRestrictionGrants(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	for _, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok {
			continue
		}
		r, ok := parseAttachmentRestriction(st)
		if !ok {
			continue
		}
		src := p
		attached := func(_ *GameState, t *Permanent) bool { return src.AttachedTo != nil && t == src.AttachedTo }
		if r.unblockable {
			registerKeywordGrant(gs, p, "unblockable", "ast-attach-restrict-unblockable", attached)
		}
		if r.shroud {
			registerKeywordGrant(gs, p, "shroud", "ast-attach-restrict-shroud", attached)
		}
	}
}

// reAttachedUnblockableTail: "Enchanted creature gets +1/+0 and can't be
// blocked" (Aether Tunnel), "Equipped creature has ward {2}, is an Assassin
// in addition to its other types, and can't be blocked" (Brotherhood
// Regalia), "Equipped creature has hexproof and can't be blocked". The
// buff / grant halves are exported as aura_buff / equip_grant, which carry
// the "can't be blocked" only in the sentence, so it was dropped (tape r6
// g502: Lyse Hext carried both and was blocked). Only the bare tail is
// read; "can't be blocked by ..." / "except by ..." / "as long as ..." are
// left alone.
var reAttachedUnblockableTail = regexp.MustCompile(`^(?:enchanted|equipped) creature .+,? and can't be blocked$`)

// registerAttachedUnblockableTail grants unblockable to whatever p is
// attached to when one of p's attachment statics ends in "and can't be
// blocked". Restriction kinds are registered by
// registerAttachmentRestrictionGrants.
func registerAttachedUnblockableTail(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	for _, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Condition != nil {
			continue
		}
		if k := st.Modification.ModKind; k == "aura_restriction" || k == "equip_restriction" {
			continue
		}
		raw := strings.TrimRight(strings.ToLower(strings.TrimSpace(st.Raw)), ".")
		if !reAttachedUnblockableTail.MatchString(raw) {
			continue
		}
		src := p
		attached := func(_ *GameState, t *Permanent) bool { return src.AttachedTo != nil && t == src.AttachedTo }
		registerKeywordGrant(gs, p, "unblockable", "ast-attach-tail-unblockable", attached)
		return
	}
}
