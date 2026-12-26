package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// prowess_instances.go — how many times a creature's prowess triggers.
//
// CR 702.108b: multiple instances of prowess each trigger. The layer
// keyword list holds "prowess" once however many sources grant it, so a
// creature with its own prowess equipped with Wizard's Staff ("Equipped
// creature has prowess") triggered once. Wizard's Staff also says "If a
// triggered ability of equipped creature triggers, that ability triggers
// an additional time." (tape r7 g602: Lyse Hext got +1/+1 per noncreature
// spell; with her own prowess and the Staff it is +4/+4.)

// prowessInstances counts p's prowess: printed instances plus one per
// attached Aura or Equipment granting it; at least 1 when p has prowess
// from elsewhere (an anthem-style grant).
func prowessInstances(gs *GameState, p *Permanent) int {
	n := 0
	if p.Card != nil && p.Card.AST != nil {
		for _, ab := range p.Card.AST.Abilities {
			if kw, ok := ab.(*gameast.Keyword); ok && strings.EqualFold(strings.TrimSpace(kw.Name), "prowess") {
				n++
			}
		}
	}
	forEachAttachment(gs, p, func(a *Permanent) {
		for _, ab := range a.Card.AST.Abilities {
			st, ok := ab.(*gameast.Static)
			if !ok || st.Modification == nil || !attachmentGrantKinds[st.Modification.ModKind] {
				continue
			}
			if strings.Contains(strings.ToLower(firstStringArg(st.Modification.Args)), "prowess") {
				n++
			}
		}
	})
	if n == 0 {
		n = 1
	}
	return n
}

// attachedTriggerMultiplier: 1 plus one for each attached permanent saying
// "if a triggered ability of equipped/enchanted creature triggers, that
// ability triggers an additional time" (Wizard's Staff).
func attachedTriggerMultiplier(gs *GameState, p *Permanent) int {
	m := 1
	forEachAttachment(gs, p, func(a *Permanent) {
		for _, ab := range a.Card.AST.Abilities {
			st, ok := ab.(*gameast.Static)
			if !ok {
				continue
			}
			raw := strings.ToLower(st.Raw)
			if strings.Contains(raw, "triggered ability of equipped creature triggers") ||
				strings.Contains(raw, "triggered ability of enchanted creature triggers") {
				if strings.Contains(raw, "additional time") {
					m++
				}
			}
		}
	})
	return m
}

func forEachAttachment(gs *GameState, p *Permanent, fn func(*Permanent)) {
	if gs == nil || p == nil {
		return
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, a := range s.Battlefield {
			if a == nil || a.AttachedTo != p || a.PhasedOut || a.Card == nil || a.Card.AST == nil {
				continue
			}
			fn(a)
		}
	}
}
