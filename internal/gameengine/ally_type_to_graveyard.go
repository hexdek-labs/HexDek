package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// ally_type_to_graveyard.go — "Whenever an enchantment / artifact / land
// you control is put into a graveyard from the battlefield, ..."
// (Starfield Mystic, Ashiok's Reaper, Warehouse Tabby, Knight of Doves,
// Marionette Master, Titania, Protector of Argoth; 12 prod rows, event
// ally_type_to_gy_from_bf).
//
// The event was aliased to "die" with no actor, so it ran as a SELF death
// trigger: it fired when the bearer itself died whatever its type, and
// never when another permanent of the named type went to the graveyard
// (tape r14 g1306 #1072, r15: Starfield Mystic, a creature, put a counter
// on itself in the graveyard on its own death).
//
// It is an observer of the controller's permanents of that type. The
// bearer's own move counts only when it has that type itself (leaves-the-
// battlefield abilities look back, CR 603.10a).

const allyTypeToGraveyardEvent = "ally_type_to_gy_from_bf"

var allyTypeToGraveyardRE = regexp.MustCompile(`^whenever an? (enchantment|artifact|land|creature) you control is put into a graveyard from the battlefield\b`)

func allyTypeToGraveyardType(trig *gameast.Triggered) (string, bool) {
	if trig == nil || !strings.EqualFold(strings.TrimSpace(trig.Trigger.Event), allyTypeToGraveyardEvent) {
		return "", false
	}
	m := allyTypeToGraveyardRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(trig.Raw)))
	if m == nil {
		return "", false
	}
	return m[1], true
}

// fireAllyTypeToGraveyardTriggers runs on a battlefield -> graveyard move
// of moved (card is its last-known card).
func fireAllyTypeToGraveyardTriggers(gs *GameState, moved *Permanent, card *Card) {
	if gs == nil || moved == nil || card == nil {
		return
	}
	seat := moved.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	bearers := []*Permanent{moved}
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p != moved {
			bearers = append(bearers, p)
		}
	}
	for _, b := range bearers {
		if b.Card == nil || b.Card.AST == nil {
			continue
		}
		for _, ab := range b.Card.AST.Abilities {
			trig, ok := ab.(*gameast.Triggered)
			if !ok || trig.Effect == nil {
				continue
			}
			typ, ok := allyTypeToGraveyardType(trig)
			if !ok || !cardHasType(card, typ) {
				continue
			}
			withTriggerEventObject(gs, moved, func() {
				PushTriggeredAbilityNode(gs, b, trig)
			})
			if gs.CheckEnd() {
				return
			}
		}
	}
}
