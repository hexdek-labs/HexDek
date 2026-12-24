package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// anthem_riders.go — anthems with a scaling or conditional rider (#1220).
//
// "Creatures you control get +1/+1 for each unity counter on this
// enchantment" and "Other creatures you control get +1/+0 as long as you
// control an Equipment" are exported as plain anthem statics: args carry
// only the per-step P/T and scope, the rider lives in the raw text. The
// layer-less gate (staticAllowedLayerless) keeps them off rather than
// apply them flat and unconditionally. This file reads the rider from the
// raw sentence and registers the anthem with a live multiplier or
// condition. Only riders listed here are understood; any other rider stays
// inert, exactly as before.
//
// The multiplier and condition read printed card data (types, subtypes,
// colours, counters, attachments) rather than layer-computed
// characteristics. They run inside layer evaluation, and asking the layer
// system for a characteristic from there would recurse.

// anthemRiderMult returns the "for each ..." multiplier reader for raw, or
// nil when raw has no understood scaling rider.
var counterOnSourceRE = regexp.MustCompile(`for each ([a-z]+) counter on (?:this [a-z]+|~)`)

func anthemRiderMult(raw string) func(gs *GameState, src *Permanent) int {
	if m := counterOnSourceRE.FindStringSubmatch(raw); m != nil {
		kind := m[1]
		return func(_ *GameState, src *Permanent) int {
			if src == nil || src.Counters == nil {
				return 0
			}
			return src.Counters[kind]
		}
	}
	switch {
	case strings.Contains(raw, "for each experience counter you have"):
		return func(gs *GameState, src *Permanent) int {
			s := riderSeat(gs, src)
			if s == nil || s.Flags == nil {
				return 0
			}
			return s.Flags["experience_counters"]
		}
	case strings.Contains(raw, "for each time you've cast your commander from the command zone this game"):
		return func(gs *GameState, src *Permanent) int {
			s := riderSeat(gs, src)
			if s == nil {
				return 0
			}
			n := 0
			for _, v := range s.CommanderCastCounts {
				n += v
			}
			return n
		}
	case strings.Contains(raw, "for each gate you control"):
		return func(gs *GameState, src *Permanent) int {
			return countSeatPermanents(gs, src.Controller, func(p *Permanent) bool {
				return permHasSubtypeLoose(p, "gate")
			})
		}
	case strings.Contains(raw, "for each aura and equipment attached to this creature"):
		return func(gs *GameState, src *Permanent) int {
			n := 0
			for _, s := range gs.Seats {
				if s == nil {
					continue
				}
				for _, p := range s.Battlefield {
					if p != nil && p.AttachedTo == src && (permHasSubtypeLoose(p, "aura") || permHasSubtypeLoose(p, "equipment")) {
						n++
					}
				}
			}
			return n
		}
	}
	return nil
}

// anthemRiderCond returns the "as long as ..." condition for raw, or nil
// when raw has no understood conditional rider.
func anthemRiderCond(raw string) func(gs *GameState, src *Permanent) bool {
	switch {
	case strings.Contains(raw, "as long as you've completed a dungeon"):
		return func(gs *GameState, src *Permanent) bool {
			s := riderSeat(gs, src)
			return s != nil && s.Flags != nil && s.Flags["dungeon_completed"] > 0
		}
	case strings.Contains(raw, "as long as you control an equipment"):
		return func(gs *GameState, src *Permanent) bool {
			return countSeatPermanents(gs, src.Controller, func(p *Permanent) bool {
				return permHasSubtypeLoose(p, "equipment")
			}) > 0
		}
	case strings.Contains(raw, "as long as you control no nonartifact, nonwhite creatures"):
		return func(gs *GameState, src *Permanent) bool {
			return countSeatPermanents(gs, src.Controller, func(p *Permanent) bool {
				c := p.Card
				return cardHasType(c, "creature") && !cardHasType(c, "artifact") && !cardHasColor(c, "W")
			}) == 0
		}
	}
	return nil
}

func riderSeat(gs *GameState, src *Permanent) *Seat {
	if gs == nil || src == nil || src.Controller < 0 || src.Controller >= len(gs.Seats) {
		return nil
	}
	return gs.Seats[src.Controller]
}

// anthemRiderClauseRE strips the understood rider so the keyword tail
// ("... for each Gate you control and have vigilance") can be read.
var anthemRiderClauseRE = regexp.MustCompile(` (?:for each [^,]+?|as long as [^,]+?)( and (?:have|gain) |$)`)

// registerRiderAnthem registers a layer-less anthem static whose raw text
// carries an understood scaling or conditional rider. It returns false,
// registering nothing, for any other static.
func registerRiderAnthem(gs *GameState, p *Permanent, st *gameast.Static) bool {
	if gs == nil || p == nil || p.Card == nil || st == nil || st.Modification == nil {
		return false
	}
	if st.Modification.ModKind != "anthem" || st.Modification.Layer != "" {
		return false
	}
	raw := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(st.Raw)), ".")
	if strings.Contains(raw, "until end of turn") || strings.Contains(raw, "this turn") {
		return false
	}
	mult := anthemRiderMult(raw)
	cond := anthemRiderCond(raw)
	if mult == nil && cond == nil {
		return false
	}
	pow, tough := extractPT(st.Modification.Args, 1, 1)
	scope := anthemPredicate(p.Controller, p, st.Modification.Args)
	src := p
	pred := scope
	if cond != nil {
		pred = func(gs *GameState, t *Permanent) bool {
			return cond(gs, src) && scope(gs, t)
		}
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "c",
		Timestamp:      src.Timestamp,
		SourcePerm:     src,
		SourceCardName: src.Card.DisplayName(),
		ControllerSeat: src.Controller,
		HandlerID:      layerHandlerKey("ast-rider-anthem", src),
		Predicate:      pred,
		ApplyFn: func(gs *GameState, _ *Permanent, chars *Characteristics) {
			if !charsHaveType(chars.Types, "creature") {
				return
			}
			n := 1
			if mult != nil {
				n = mult(gs, src)
			}
			chars.Power += pow * n
			chars.Toughness += tough * n
		},
	})
	// Keyword tail ("... and have vigilance"), granted for as long as the
	// condition holds (a scaling rider never gates the keyword).
	stripped := anthemRiderClauseRE.ReplaceAllString(raw, "$1")
	if kwScope, kws, ok := anthemKeywordTail(stripped); ok {
		for _, kw := range kws {
			registerKeywordGrant(gs, p, kw, "ast-rider-anthem-kw-"+kw, func(gs *GameState, t *Permanent) bool {
				if cond != nil && !cond(gs, src) {
					return false
				}
				switch kwScope {
				case "all":
					return true
				case "other_you_control":
					return t.Controller == src.Controller && t != src
				default:
					return t.Controller == src.Controller
				}
			})
		}
	}
	return true
}
