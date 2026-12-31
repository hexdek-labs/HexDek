package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// aura_becomes_land.go — Auras that turn the enchanted permanent into a
// colorless land (tape r5 g403):
//
//	Song of the Dryads     "Enchanted permanent is a colorless Forest land."
//	Imprisoned in the Moon "Enchanted permanent is a colorless land with
//	                        "{T}: Add {C}" and loses all other card types
//	                        and abilities."
//
// Song exports as an aura_state static that nothing read; Imprisoned's
// sentence is mis-exported as an Activated ability whose cost carries the
// text. Either way the enchanted creature kept attacking, blocking and
// triggering. Both are modelled as layer effects scoped through the Aura's
// AttachedTo, like Lignify:
//
//	Layer 4 — the permanent's card types become just land, its subtypes
//	          just the named basic land type (or none). Supertypes stay.
//	Layer 5 — colorless.
//	Layer 6 — it loses its abilities: Imprisoned says so; for Song, rule
//	          305.7 says a land whose subtype is set to a basic land type
//	          loses the abilities from its rules text.
//
// The intrinsic mana ability (Forest's {G}, Imprisoned's {C}) is not
// granted here.

var reAuraBecomesLand = regexp.MustCompile(`^enchanted (?:permanent|creature|land) is a colorless (?:(forest|island|swamp|mountain|plains) )?land(?: with "\{t\}: add \{c\}" and loses all other card types and abilities)?$`)

// auraBecomesLandSubtype reports whether p's Aura text turns the enchanted
// permanent into a colorless land, and the basic land type it gets ("" for
// none).
func auraBecomesLandSubtype(p *Permanent) (string, bool) {
	if p == nil || p.Card == nil || p.Card.AST == nil {
		return "", false
	}
	for _, ab := range p.Card.AST.Abilities {
		var raw string
		switch n := ab.(type) {
		case *gameast.Static:
			raw = n.Raw
		case *gameast.Activated:
			raw = n.Raw
		default:
			continue
		}
		raw = strings.TrimRight(strings.ToLower(strings.TrimSpace(raw)), ".")
		if m := reAuraBecomesLand.FindStringSubmatch(raw); m != nil {
			return m[1], true
		}
	}
	return "", false
}

func registerAuraBecomesLand(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil {
		return
	}
	sub, ok := auraBecomesLandSubtype(p)
	if !ok {
		return
	}
	source := p
	attached := func(_ *GameState, t *Permanent) bool {
		return source.AttachedTo != nil && t == source.AttachedTo
	}
	ts := gs.NextTimestamp()
	name := p.Card.DisplayName()
	subtype := ""
	if sub != "" {
		subtype = strings.ToUpper(sub[:1]) + sub[1:]
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerType, Timestamp: ts,
		SourcePerm: source, SourceCardName: name,
		ControllerSeat: source.Controller,
		HandlerID:      layerHandlerKey("aura_becomes_land_type", source),
		Predicate:      attached,
		ApplyFn: func(_ *GameState, _ *Permanent, chars *Characteristics) {
			chars.Types = []string{"land"}
			if subtype != "" {
				chars.Subtypes = []string{subtype}
			} else {
				chars.Subtypes = nil
			}
		},
	})
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerColor, Timestamp: ts,
		SourcePerm: source, SourceCardName: name,
		ControllerSeat: source.Controller,
		HandlerID:      layerHandlerKey("aura_becomes_land_color", source),
		Predicate:      attached,
		ApplyFn: func(_ *GameState, _ *Permanent, chars *Characteristics) {
			chars.Colors = nil
		},
	})
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerAbility, Timestamp: ts,
		SourcePerm: source, SourceCardName: name,
		ControllerSeat: source.Controller,
		HandlerID:      layerHandlerKey("aura_becomes_land_strip", source),
		Predicate:      attached,
		ApplyFn: func(_ *GameState, _ *Permanent, chars *Characteristics) {
			chars.Abilities = nil
			chars.Keywords = nil
			chars.LostAllAbilities = true
		},
	})
}

// landLostAbilitiesMana (tape r13): what a land whose abilities are gone
// taps for. Imprisoned in the Moon on Steam Vents and Song of the Dryads on
// Castle Doom stripped the land's abilities in layer 6, but the land tapper
// reads the printed card, so Steam Vents kept making {U} and Castle Doom
// kept making blue. The land now makes only what its current basic land
// types give (CR 305.6: Song's Forest gives {G}) plus Imprisoned's
// "{T}: Add {C}". ok=false when the land still has its abilities.
func landLostAbilitiesMana(gs *GameState, land *Permanent) (mask uint8, colorless, ok bool) {
	if gs == nil || land == nil || land.Card == nil {
		return 0, false, false
	}
	chars := GetEffectiveCharacteristics(gs, land)
	// A nonbasic land under Blood Moon / Magus of the Moon has lost its
	// own abilities too (CR 305.7, 613.8a): it makes only the mana of the
	// land types it has after the layers (a Mountain, or more when a newer
	// effect such as Dryad of the Ilysian Grove adds types).
	if chars == nil || !chars.LostAllAbilities && !landAbilityStrippedByMoon(gs, land) {
		return 0, false, false
	}
	for _, st := range chars.Subtypes {
		for _, lt := range engineLandColorTypes {
			if strings.EqualFold(st, lt.typeName) {
				mask |= lt.bit
			}
		}
	}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.AttachedTo != land || p.Card == nil || p.Card.AST == nil {
				continue
			}
			if _, isLandAura := auraBecomesLandSubtype(p); !isLandAura {
				continue
			}
			for _, ab := range p.Card.AST.Abilities {
				var raw string
				switch n := ab.(type) {
				case *gameast.Static:
					raw = n.Raw
				case *gameast.Activated:
					raw = n.Raw
				}
				if strings.Contains(strings.ToLower(raw), `"{t}: add {c}"`) {
					colorless = true
				}
			}
		}
	}
	return mask, colorless, true
}

// LandManaOverridden: the land has lost its printed abilities, so its
// card-level mana profile does not describe what it taps for.
func LandManaOverridden(gs *GameState, land *Permanent) bool {
	_, _, ok := landLostAbilitiesMana(gs, land)
	return ok
}
