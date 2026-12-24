package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// attachment_buff_for_each.go — "Enchanted creature gets +1/+1 for each
// enchantment you control and has first strike."
//
// The exporter keeps only the per-unit bonus in an aura_buff node's args
// ([1, 1]) and drops both "for each <X>" and the "and has <keyword>" tail,
// so Ethereal Armor gave a flat +1/+1 and no first strike however many
// enchantments its controller had (tape r3 g202 #1073). 27 aura_buff nodes
// in the 2026-10 export say "for each"; this handles the 13 whose count
// is "<type> you control" or "<type> and/or <type> you control" (Ethereal
// Armor, Blanchwood Armor, Granite Grip, Hope Against Hope, Armored
// Ascension, Crystalline Armor, Claws of Valakut, All That Glitters, ...).
// Other counts ("each of its colors", "each other creature", "each Aura
// attached to it") keep the old flat bonus.
//
// The count is read when characteristics are computed, from printed types
// (CountPermanentsByType), so it follows the board without re-entering the
// layer system.

var attachmentForEachRE = regexp.MustCompile(
	`^(?:enchanted|equipped) creature gets \+(\d+)/\+(\d+) for each ([a-z]+)(?: and/or ([a-z]+))? you control(?: and (?:has|gains) (.+))?$`)

func singularType(w string) string {
	if strings.HasSuffix(w, "ies") {
		return strings.TrimSuffix(w, "ies") + "y"
	}
	return strings.TrimSuffix(w, "s")
}

// registerAttachmentBuffForEach registers the scaled bonus and keyword tail
// for a recognised "for each <type> you control" attachment buff. Returns
// false (nothing registered) for any other wording.
func registerAttachmentBuffForEach(gs *GameState, src *Permanent, raw, disc string,
	pred func(*GameState, *Permanent) bool) bool {
	m := attachmentForEachRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(raw)))
	if m == nil {
		return false
	}
	pow, _ := strconv.Atoi(m[1])
	tough, _ := strconv.Atoi(m[2])
	typeA := singularType(m[3])
	typeB := ""
	if m[4] != "" {
		typeB = singularType(m[4])
	}
	count := func(gs *GameState) int {
		seat := src.Controller
		if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
			return 0
		}
		if typeB == "" {
			return CountPermanentsByType(gs, seat, typeA)
		}
		n := 0
		for _, p := range gs.Seats[seat].Battlefield {
			if p != nil && p.Card != nil && (permanentHasTypeLower(p, typeA) || permanentHasTypeLower(p, typeB)) {
				n++
			}
		}
		return n
	}
	applyFn := func(gs *GameState, _ *Permanent, chars *Characteristics) {
		if !charsHaveType(chars.Types, "creature") {
			return
		}
		n := count(gs)
		chars.Power += pow * n
		chars.Toughness += tough * n
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "c",
		Timestamp:      src.Timestamp,
		SourcePerm:     src,
		SourceCardName: src.Card.DisplayName(),
		ControllerSeat: src.Controller,
		HandlerID:      layerHandlerKey("ast-attach-foreach-"+disc, src),
		Predicate:      pred,
		ApplyFn:        applyFn,
	})
	if m[5] != "" {
		for _, kw := range parseAttachmentKeywords(m[5]) {
			registerKeywordGrant(gs, src, kw, "ast-attach-kw-"+disc+"-"+kw, pred)
		}
	}
	return true
}
