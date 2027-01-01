package gameengine

import (
	"fmt"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// type_change_subject.go — "<subject> becomes <color / land type / creature
// type> [until end of turn | until this creature leaves the battlefield]":
// Ancient Kavu ("this creature becomes colorless until end of turn"),
// Kavu Chameleon ("becomes the color of your choice"), Dream Thrush and
// Jinx ("target land becomes the basic land type of your choice until end
// of turn"), Gaea's Liege ("target land becomes a Forest until this
// creature leaves the battlefield"), Ageless Sentinels ("it becomes a Bird
// Giant"). The exporter types these as type_change_subject [["subj", S],
// ["to", T]] and nothing read the kind.
//
// Color is a layer-5 effect (CR 613.1e). A land that becomes a basic land
// type loses its other land types and the abilities of its rules text
// (CR 305.7), a layer-4 and a layer-6 effect; it then taps for what its
// new type gives. "Becomes a <creature types>" sets its creature types
// (CR 205.1b). "Prepared" / "saddled" and other words stay unread.

const typeChangeSubjectKind = "type_change_subject"

var basicLandTypes = map[string]string{"plains": "W", "island": "U", "swamp": "B", "mountain": "R", "forest": "G"}

// basicLandOrder is basicLandTypes in a fixed order (map iteration is not).
var basicLandOrder = []string{"plains", "island", "swamp", "mountain", "forest"}

var colorWordLetter = map[string]string{"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G"}

func typeChangeArg(args []interface{}, key string) string {
	for _, a := range args {
		pair, ok := a.([]interface{})
		if !ok || len(pair) < 2 {
			continue
		}
		if k, _ := pair[0].(string); k == key {
			v, _ := pair[1].(string)
			return strings.ToLower(strings.TrimSpace(v))
		}
	}
	return ""
}

// typeChangeDuration reads the duration from the printed ability that
// carries this change.
func typeChangeDuration(src *Permanent, to string) string {
	if src == nil || src.Card == nil || src.Card.AST == nil {
		return DurationPermanent
	}
	for _, ab := range src.Card.AST.Abilities {
		raw := strings.ToLower(abilityRaw(ab))
		if !strings.Contains(raw, "becomes") || !strings.Contains(raw, to) {
			continue
		}
		switch {
		case strings.Contains(raw, "until end of turn"):
			return DurationEndOfTurn
		case strings.Contains(raw, "until your next turn"):
			return DurationUntilYourNextTurn
		case strings.Contains(raw, "leaves the battlefield"):
			return DurationUntilSourceLeaves
		}
		return DurationPermanent
	}
	return DurationPermanent
}

func typeChangeSubjectPerm(gs *GameState, src *Permanent, subj string) *Permanent {
	switch subj {
	case "this creature", "~", "this land", "this artifact", "this permanent", "this enchantment":
		return src
	case "it":
		if p := resolvingTriggerEventObject(gs); p != nil && permanentOnBattlefield(gs, p) {
			return p
		}
		return src
	case "enchanted creature", "enchanted land", "enchanted permanent", "equipped creature":
		if src != nil {
			return src.AttachedTo
		}
		return nil
	}
	if strings.HasPrefix(subj, "target ") {
		for _, t := range gs.announcedTargets {
			if t.Kind == TargetKindPermanent && t.Permanent != nil && permanentOnBattlefield(gs, t.Permanent) {
				return t.Permanent
			}
		}
	}
	return nil
}

func resolveTypeChangeSubject(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	if gs == nil || e == nil {
		return false
	}
	subj, to := typeChangeArg(e.Args, "subj"), typeChangeArg(e.Args, "to")
	target := typeChangeSubjectPerm(gs, src, subj)
	if target == nil || to == "" {
		return false
	}
	seat := controllerSeat(src)
	dur := typeChangeDuration(src, to)
	ts := gs.NextTimestamp()
	name := sourceName(src)
	var owner *Permanent
	if dur == DurationUntilSourceLeaves {
		owner = src
	}
	reg := func(layer int, tag string, fn func(*Characteristics)) {
		gs.RegisterContinuousEffect(&ContinuousEffect{
			Layer: layer, Timestamp: ts, SourcePerm: owner, SourceCardName: name, ControllerSeat: seat,
			HandlerID: fmt.Sprintf("type_change:%s:%d:%p", tag, ts, target),
			Predicate: func(_ *GameState, p *Permanent) bool { return p == target },
			ApplyFn:   func(_ *GameState, _ *Permanent, chars *Characteristics) { fn(chars) },
			Duration:  dur,
		})
	}
	// Colors.
	color := ""
	switch {
	case to == "colorless":
		reg(LayerColor, "colorless", func(c *Characteristics) { c.Colors = nil })
		gs.InvalidateCharacteristicsCache()
		return true
	case to == "the color of your choice":
		color = ChooseColorForSeat(gs, seat, "")
	case colorWordLetter[to] != "":
		color = colorWordLetter[to]
	}
	if color != "" {
		reg(LayerColor, "color", func(c *Characteristics) { c.Colors = []string{color} })
		gs.InvalidateCharacteristicsCache()
		return true
	}
	// Basic land types (CR 305.7).
	land := ""
	switch {
	case to == "the basic land type of your choice":
		pick := ChooseColorForSeat(gs, seat, "")
		if target.Controller != seat {
			// An opponent's land: a type whose color its controller needs least.
			pick = ChooseColorForSeat(gs, target.Controller, "")
			for _, t := range basicLandOrder {
				if basicLandTypes[t] != pick {
					land = t
					break
				}
			}
		}
		if land == "" {
			for _, t := range basicLandOrder {
				if basicLandTypes[t] == pick {
					land = t
				}
			}
		}
	default:
		w := strings.TrimPrefix(strings.TrimPrefix(to, "a "), "an ")
		if basicLandTypes[w] != "" {
			land = w
		}
	}
	if land != "" {
		if !gs.HasTypeOf(target, "land") {
			return false
		}
		sub := land
		if typeChangeAddition(src, to) {
			// "... becomes an Island in addition to its other types": the
			// type is added; nothing is lost (CR 305.7 is for set effects).
			reg(LayerType, "land_type_add", func(c *Characteristics) {
				for _, s := range c.Subtypes {
					if strings.EqualFold(s, sub) {
						return
					}
				}
				c.Subtypes = append(c.Subtypes, sub)
			})
			gs.InvalidateCharacteristicsCache()
			return true
		}
		reg(LayerType, "land_type", func(c *Characteristics) {
			var keep []string
			for _, s := range c.Subtypes {
				if basicLandTypes[strings.ToLower(s)] == "" {
					keep = append(keep, s)
				}
			}
			c.Subtypes = append(keep, sub)
		})
		reg(LayerAbility, "land_strip", func(c *Characteristics) {
			c.Abilities = nil
			c.Keywords = nil
			c.LostAllAbilities = true
		})
		gs.InvalidateCharacteristicsCache()
		return true
	}
	// Creature types: "a bird giant", "a werewolf".
	words := strings.Fields(strings.TrimPrefix(strings.TrimPrefix(to, "a "), "an "))
	if len(words) == 0 || len(words) > 3 || !gs.IsCreatureOf(target) {
		return false
	}
	for _, w := range words {
		if !isCreatureTypeWord(w) {
			return false
		}
	}
	reg(LayerType, "creature_types", func(c *Characteristics) {
		var keep []string
		for _, s := range c.Subtypes {
			if !isCreatureTypeWord(strings.ToLower(s)) {
				keep = append(keep, s)
			}
		}
		for _, w := range words {
			keep = append(keep, strings.ToUpper(w[:1])+w[1:])
		}
		c.Subtypes = keep
	})
	gs.InvalidateCharacteristicsCache()
	return true
}

// typeChangeAddition: the printed sentence adds the type ("in addition to
// its other types") instead of setting it.
func typeChangeAddition(src *Permanent, to string) bool {
	if src == nil || src.Card == nil || src.Card.AST == nil {
		return false
	}
	for _, ab := range src.Card.AST.Abilities {
		raw := strings.ToLower(abilityRaw(ab))
		if strings.Contains(raw, "becomes") && strings.Contains(raw, to) {
			return strings.Contains(raw, "in addition to its other types")
		}
	}
	return false
}

// resolveBecomeBasicLand: become_basic_land [["subj", S], ["type", T]]
// ("target land becomes an Island until end of turn" — Kavu Recluse,
// Dreamwinder, Floodchaser; Sealock Monster's "in addition to its other
// types"): the land-type arm of type_change_subject.
func resolveBecomeBasicLand(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	if e == nil {
		return false
	}
	t := typeChangeArg(e.Args, "type")
	if basicLandTypes[t] == "" {
		return false
	}
	art := "a "
	if strings.IndexByte("aeiou", t[0]) >= 0 {
		art = "an "
	}
	return resolveTypeChangeSubject(gs, src, &gameast.ModificationEffect{ModKind: typeChangeSubjectKind, Args: []interface{}{
		[]interface{}{"subj", typeChangeArg(e.Args, "subj")}, []interface{}{"to", art + t}}})
}
