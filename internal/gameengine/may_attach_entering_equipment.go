package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// may_attach_entering_equipment.go — "Whenever an Equipment you control
// enters, you may attach it to target creature you control" (Sigarda's
// Aid) and "Whenever Hammer of Nazahn or another Equipment you control
// enters, you may attach that Equipment to target creature you control".
//
// The effect exports as optional_effect{"you may attach it / that
// equipment to target creature you control"}, which no text resolver
// read, so every trigger logged optional_effect resolved=false and the
// Equipment stayed unattached (tape r15 g1402 #452, #539, #567: Hammer of
// Nazahn; tape r16 g1502 #1041, #1226: Sigarda's Aid, after which the AI
// paid the equip cost by hand). The attach is free and never worse than
// leaving the Equipment unattached, so the controller always takes it,
// onto its highest-power creature (the same pick as an Equipment's own
// "when this enters, attach it to target creature you control").

var reMayAttachEntering = regexp.MustCompile(`^you may attach (it|that equipment|this equipment) to (?:target|a) creature you control$`)

// resolveMayAttachEntering handles the text; false when it doesn't match.
func resolveMayAttachEntering(gs *GameState, src *Permanent, raw string) bool {
	r := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(raw), ".")))
	m := reMayAttachEntering.FindStringSubmatch(r)
	if m == nil || gs == nil || src == nil {
		return false
	}
	equip := src
	if m[1] != "this equipment" {
		picked := PickTarget(gs, src, gameast.Filter{Base: "it", Quantifier: "one"})
		if len(picked) != 1 || picked[0].Permanent == nil {
			return true
		}
		equip = picked[0].Permanent
	}
	if equip.Card == nil || !cardHasType(equip.Card, "equipment") || equip.Controller != controllerSeat(src) {
		return true
	}
	target := pickAttachTarget(gs, equip, equip.Controller, "creature you control")
	if target == nil {
		return true
	}
	equip.AttachedTo = target
	gs.LogEvent(Event{
		Kind:   "attach",
		Seat:   equip.Controller,
		Source: sourceName(src),
		Details: map[string]interface{}{
			"sub_kind":    "may_attach_entering_equipment",
			"equipment":   equip.Card.DisplayName(),
			"attached_to": target.Card.DisplayName(),
		},
	})
	return true
}
