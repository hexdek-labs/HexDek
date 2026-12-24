package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// modified_creatures_grant.go — "Modified creatures you control have
// lifelink" (Envoy of the Ancestors; also Temperamental Oozewagg,
// Invigorating Hot Spring, Kodama of the West Tree).
//
// The clause exports as a raw parsed_tail static that nothing read, so a
// modified creature never got the keyword (tape r3 g201 #472-#473: Envoy
// with a +1/+1 counter dealt damage and its controller gained no life).
//
// CR 700.9: a permanent is modified if it has one or more counters on it,
// if it is equipped, or if it is enchanted by an Aura that is controlled
// by that permanent's controller.

var modifiedCreaturesGrantRE = regexp.MustCompile(`^modified creatures you control have (.+)$`)

// permanentIsModified reports CR 700.9 "modified".
func permanentIsModified(gs *GameState, p *Permanent) bool {
	if p == nil {
		return false
	}
	for _, n := range p.Counters {
		if n > 0 {
			return true
		}
	}
	for _, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		for _, a := range seat.Battlefield {
			if a == nil || a.AttachedTo != p {
				continue
			}
			if a.hasType("equipment") {
				return true
			}
			if a.hasType("aura") && a.Controller == p.Controller {
				return true
			}
		}
	}
	return false
}

// registerModifiedCreaturesGrant registers the keyword grant. Called from
// RegisterContinuousEffectsForPermanent.
func registerModifiedCreaturesGrant(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	src := p
	pred := func(gs *GameState, t *Permanent) bool {
		return t != nil && t.Controller == src.Controller && permanentIsModified(gs, t)
	}
	for i, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "parsed_tail" {
			continue
		}
		m := modifiedCreaturesGrantRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(st.Raw)))
		if m == nil {
			continue
		}
		for _, kw := range parseAttachmentKeywords(m[1]) {
			registerKeywordGrant(gs, p, kw, "modified-grant-"+itoaLayers(i)+"-"+kw, pred)
		}
	}
}
