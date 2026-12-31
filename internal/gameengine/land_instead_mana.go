package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// land_instead_mana.go — the Tron lands and Planar Nexus.
//
//	Urza's Tower  "{T}: Add {C}. If you control an Urza's Mine and an
//	               Urza's Power-Plant, add {C}{C}{C} instead."
//	Urza's Mine / Power-Plant: "... add {C}{C} instead."
//	Planar Nexus  "This land is every nonbasic land type."
//
// The "instead" sentence exported as an if-tail static nothing read, so
// assembled Tron tapped for one each; Planar Nexus's text is a placeholder,
// so it was no Mine, Power-Plant or Tower for those checks.

var reLandInsteadMana = regexp.MustCompile(`^add ((?:\{[wubrgc]\})+) instead$`)

// landOwnInsteadAmount is how much mana of color the land's own "If you
// control ..., add <more> instead" makes when its condition holds, or 0.
func landOwnInsteadAmount(gs *GameState, land *Permanent, color string) int {
	if gs == nil || land == nil || land.Card == nil || land.Card.AST == nil || gs.HasLostAllAbilities(land) ||
		landAbilityStrippedByMoon(gs, land) {
		return 0
	}
	for _, ab := range land.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "if_intervening_tail" || len(st.Modification.Args) < 2 {
			continue
		}
		text, _ := st.Modification.Args[1].(string)
		m := reLandInsteadMana.FindStringSubmatch(strings.ToLower(strings.TrimSpace(text)))
		if m == nil {
			continue
		}
		syms := regexp.MustCompile(`\{([wubrgc])\}`).FindAllStringSubmatch(m[1], -1)
		if len(syms) == 0 || !strings.EqualFold(syms[0][1], color) {
			continue
		}
		kind, args, ok := modShape(st.Modification.Args[0])
		if !ok || kind != "controls_permanent" || len(args) < 2 {
			continue
		}
		need, _ := args[1].(string)
		if controlsEachNamedPermanent(gs, land.Controller, need) {
			return len(syms)
		}
	}
	return 0
}

// controlsEachNamedPermanent: "urza's mine and an urza's power-plant" —
// seat controls, for each part, a permanent with all of its type words.
func controlsEachNamedPermanent(gs *GameState, seat int, need string) bool {
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	for _, part := range strings.Split(need, " and ") {
		part = strings.TrimSpace(part)
		for _, art := range []string{"an ", "a "} {
			part = strings.TrimPrefix(part, art)
		}
		words := strings.Fields(part)
		if len(words) == 0 {
			return false
		}
		found := false
		for _, q := range gs.Seats[seat].Battlefield {
			if q == nil || q.PhasedOut {
				continue
			}
			all := true
			for _, w := range words {
				if !gs.HasSubtypeOf(q, w) && !gs.HasTypeOf(q, w) {
					all = false
					break
				}
			}
			if all {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// nonbasicLandTypes are the nonbasic land types (CR 205.3i).
var nonbasicLandTypes = []string{"cave", "desert", "gate", "lair", "locus", "mine", "planet", "power-plant", "sphere", "tower", "town", "urza's"}

// registerEveryNonbasicLandType: "This land is every nonbasic land type"
// (Planar Nexus; a placeholder in the export, read from the kept oracle
// text) as a layer-4 subtype grant.
func registerEveryNonbasicLandType(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	text := strings.ToLower(p.Card.AST.OracleText)
	has := strings.Contains(text, "is every nonbasic land type")
	for _, ab := range p.Card.AST.Abilities {
		if strings.Contains(strings.ToLower(abilityRaw(ab)), "every_nonbasic_land_type") {
			has = true
		}
	}
	if !has {
		return
	}
	source := p
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerType, Timestamp: p.Timestamp,
		SourcePerm: source, SourceCardName: p.Card.DisplayName(),
		ControllerSeat: source.Controller,
		HandlerID:      layerHandlerKey("every_nonbasic_land_type", source),
		Predicate: func(gs *GameState, t *Permanent) bool {
			return t == source && !landAbilityStrippedByMoon(gs, source)
		},
		ApplyFn: func(_ *GameState, _ *Permanent, chars *Characteristics) {
			for _, a := range nonbasicLandTypes {
				if !charsHaveType(chars.Subtypes, a) {
					chars.Subtypes = append(chars.Subtypes, a)
				}
			}
		},
	})
}
