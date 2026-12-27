package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// attachment_scaling_buff.go — "Equipped creature gets +1/+1 for each Aura
// and Equipment attached to it" (Thran Power Suit), "... for each artifact
// you control" (Cranial Plating, Improvised Arsenal, Adaptive Omnitool),
// "... for each Swamp you control" (Lashwrithe, Nightmare Lash), "... for
// each charge counter on this Equipment" (Banshee's Blade, Mace of the
// Valiant, Lion Sash), "... for each creature you control" (Pennon Blade,
// Kemba's Banner, Crown of Gondor) and ~25 more.
//
// These export either as a typed_spell_effect wrapping a one-shot
// "until end of turn" Buff of the equipped creature, or as
// pt_scale_by_counters, which nothing handled. Neither registered, so the
// equipped creature got nothing at all: Lyse Hext wearing Thran Power
// Suit, Buster Sword and Swiftfoot Boots dealt 6 where 9 was due, every
// combat (tape r21 g2002). The bonus is read from the raw sentence and
// counted live by the shared rider reader (self_buff_riders.go
// ptRiderCount); "attached to it" / "its" counts on the creature the
// attachment is on. A keyword tail ("and has vigilance and menace") is
// granted too. A count it doesn't read registers nothing.

var attachmentScalingRE = regexp.MustCompile(
	`^(?:equipped|enchanted) creature gets \+(\d+)/\+(\d+) for each (.+?)(?: and (has .+|can't be blocked))?$`)

var attachmentScalingKinds = map[string]bool{
	"typed_spell_effect": true, "pt_scale_by_counters": true,
}

// registerAttachmentScalingBuff registers st when it is a recognised
// scaling attachment buff. Returns false (nothing registered) otherwise.
func registerAttachmentScalingBuff(gs *GameState, p *Permanent, st *gameast.Static, disc string,
	attachedPred func(*GameState, *Permanent) bool) bool {
	if st == nil || st.Modification == nil || !attachmentScalingKinds[st.Modification.ModKind] || st.Condition != nil {
		return false
	}
	raw := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(st.Raw)), ".")
	m := attachmentScalingRE.FindStringSubmatch(raw)
	if m == nil {
		// "This creature gets +1/+1 for each oil counter on it"
		// (Necrosquito, Trawler Drake, Earthen Goo, Rose Tyler): the same
		// unhandled kind on the creature itself.
		if st.Modification.ModKind == "pt_scale_by_counters" {
			pow, tough := extractPT(st.Modification.Args, 0, 0)
			if (pow != 0 || tough != 0) && registerSelfBuffRider(gs, p, pow, tough, st.Raw) {
				return true
			}
		}
		return false
	}
	clause := strings.TrimSpace(m[3])
	// "counter on this equipment" (Gavel of the Righteous) counts every
	// counter: not a shape the shared reader names.
	onBearer := ptAttachedRE.MatchString(clause)
	mult := ptRiderCount(gs, p, clause)
	if mult == nil {
		return false
	}
	pow, _ := strconv.Atoi(m[1])
	tough, _ := strconv.Atoi(m[2])
	src := p
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "c",
		Timestamp:      src.Timestamp,
		SourcePerm:     src,
		SourceCardName: src.Card.DisplayName(),
		ControllerSeat: src.Controller,
		HandlerID:      layerHandlerKey("ast-attach-scaling-"+disc, src),
		Predicate:      attachedPred,
		ApplyFn: func(gs *GameState, bearer *Permanent, chars *Characteristics) {
			if !charsHaveType(chars.Types, "creature") {
				return
			}
			counted := src
			if onBearer {
				counted = bearer
			}
			n := mult(gs, counted)
			chars.Power += pow * n
			chars.Toughness += tough * n
		},
	})
	if m[4] != "" {
		if kws, ok := attachedGateGrants(m[4]); ok {
			for _, kw := range kws {
				registerKeywordGrant(gs, p, kw, "ast-attach-scaling-kw-"+disc+"-"+kw, attachedPred)
			}
		}
	}
	return true
}
