package gameengine

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"strings"
)

// A card's printed Types/TypeLine must not change when a zone-specific
// characteristic is queried: the same physical *Card crosses zones. This
// read-only view is only for card-side characteristic checks, never for
// selecting an object identity, moving a card, or entering a battlefield.
func outsideBattlefieldCardRule(c *Card) (gameast.OutsideBattlefieldCreatureRule, bool) {
	if c == nil || c.FaceDown || c.CastingBackFace {
		return gameast.OutsideBattlefieldCreatureRule{}, false
	}
	return gameast.OutsideBattlefieldCreatureFromAST(c.AST)
}

func outsideBattlefieldCardView(c *Card) *Card {
	rule, ok := outsideBattlefieldCardRule(c)
	if !ok {
		return c
	}
	view := *c
	view.Types = append([]string(nil), c.Types...)
	for _, typ := range []string{"creature", rule.Subtype} {
		if !CardHasTypeExact(&view, typ) {
			view.Types = append(view.Types, typ)
		}
	}
	view.BasePower = rule.Power
	view.BaseToughness = rule.Toughness
	return &view
}

func isOutsideBattlefieldCharacteristicZone(zone string) bool {
	switch zone {
	case "hand", "library", "graveyard", "exile", "command_zone", "stack":
		return true
	}
	return false // battlefield, unknown, and unsupported zone shapes
}

func cardForZoneCharacteristics(c *Card, zone string) *Card {
	if isOutsideBattlefieldCharacteristicZone(zone) {
		return outsideBattlefieldCardView(c)
	}
	return c
}

// CardHasTypeInZone is the strict card-type reader for explicit zones.
// Existing printed-type helpers are deliberately unchanged: callers that
// need current battlefield types must use the layer-aware permanent API.
func CardHasTypeInZone(c *Card, zone, typeName string) bool {
	return CardHasTypeExact(cardForZoneCharacteristics(c, zone), typeName)
}

// Preserve the existing looser matcher only where an existing caller used
// it. This patch does not widen its substring behavior.
func cardHasTypeInZone(c *Card, zone, typeName string) bool {
	return cardHasType(cardForZoneCharacteristics(c, zone), typeName)
}

// Keep the printed planeswalker subtype distinct from a creature subtype.
// Do not send the synthetic view through a TypeLine-based subtype splitter.
func CardHasCreatureSubtypeInZone(c *Card, zone, subtype string) bool {
	if isOutsideBattlefieldCharacteristicZone(zone) {
		if rule, ok := outsideBattlefieldCardRule(c); ok && strings.EqualFold(rule.Subtype, subtype) {
			return true
		}
	}
	return cardHasCreatureType(c, subtype)
}
