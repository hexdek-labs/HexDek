package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// granted_land_types.go — tape r15 (g1402 Urborg, g1406 Yavimaya).
//
// "Each land is a Forest in addition to its other land types" (Yavimaya,
// Cradle of Growth, Blanket of Night, Stormtide Leviathan), "Lands you
// control are every basic land type in addition to their other types"
// (Prismatic Omen, Dryad of the Ilysian Grove, Swampbenders). A basic land
// type carries its intrinsic mana ability (CR 305.6), so these statics are
// where such lands' mana comes from — Yavimaya itself has no other mana
// ability. Only Urborg had a named layer-4 handler, and the land tapper read
// only the printed type line, so Urborg and Yavimaya never produced mana.

var grantedLandTypeRE = regexp.MustCompile(`^(each land|all lands|lands you control) (?:is|are) (?:a |an )?(plains|islands?|swamps?|mountains?|forests?|every basic land type) in addition to (?:its|their) other (?:land )?types\.?$`)

// registerGrantedLandTypes registers the layer-4 subtype grant for a
// permanent carrying one of the statics above.
func registerGrantedLandTypes(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	if p.Card.DisplayName() == "Urborg, Tomb of Yawgmoth" {
		return // RegisterUrborg
	}
	for i, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st == nil {
			continue
		}
		m := grantedLandTypeRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(st.Raw)))
		if m == nil {
			continue
		}
		var add []string
		if m[2] == "every basic land type" {
			add = []string{"plains", "island", "swamp", "mountain", "forest"}
		} else {
			add = []string{strings.TrimSuffix(m[2], "s")}
			if m[2] == "plains" {
				add = []string{"plains"}
			}
		}
		yours := m[1] == "lands you control"
		source := p
		gs.RegisterContinuousEffect(&ContinuousEffect{
			Layer: LayerType, Timestamp: gs.NextTimestamp(),
			SourcePerm: source, SourceCardName: p.Card.DisplayName(),
			ControllerSeat: source.Controller,
			HandlerID:      layerHandlerKey("granted_land_types_"+string(rune('a'+i)), source),
			Predicate: func(gs *GameState, t *Permanent) bool {
				if t == nil || t.Card == nil || !charsHaveType(t.Card.Types, "land") {
					return false
				}
				// CR 613.8a: a moon removes a nonbasic land source's
				// abilities first, and this effect with them.
				if landAbilityStrippedByMoon(gs, source) {
					return false
				}
				return !yours || t.Controller == source.Controller
			},
			ApplyFn: func(_ *GameState, _ *Permanent, chars *Characteristics) {
				for _, a := range add {
					if !charsHaveType(chars.Subtypes, a) {
						chars.Subtypes = append(chars.Subtypes, a)
					}
				}
			},
		})
	}
}

// landEffectiveTypeColorBits: colours a battlefield land's current basic
// land types give it (CR 305.6), including types granted by a continuous
// effect (Urborg makes every land a Swamp).
func landEffectiveTypeColorBits(gs *GameState, land *Permanent) uint8 {
	if gs == nil || land == nil || land.Card == nil {
		return 0
	}
	chars := GetEffectiveCharacteristics(gs, land)
	if chars == nil {
		return 0
	}
	var mask uint8
	for _, st := range chars.Subtypes {
		for _, lt := range engineLandColorTypes {
			if strings.EqualFold(st, lt.typeName) {
				mask |= lt.bit
			}
		}
	}
	return mask
}
