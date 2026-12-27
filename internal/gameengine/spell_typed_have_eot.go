package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// spell_typed_have_eot.go — "Until end of turn, creatures you control gain
// trample and get +X/+X, where X is the greatest power among creatures you
// control." (Overwhelming Stampede; tape r20 g1904, r23 g2205: it resolved
// with no buff and no trample, three rounds running.)
//
// The exporter files the sentence as typed_you_control_have{scope:
// "until end of turn, creatures", text: "trample and get +x/+x, where x is
// ..."}, the shape of a static "<creatures> you control have <keyword>"
// anthem, and resolveModificationEffect logged it and did nothing. A
// static on a permanent is registered by the layer system
// (mod_kind_typed_you_control_have.go); a scope that starts with "until
// end of turn" only occurs on a resolving spell or ability, so it is
// applied here once: each matching creature you control gets the buff and
// keywords until end of turn. X is read once, as the effect resolves.

var reSpellTypedHaveGet = regexp.MustCompile(`^(?:(.+?) and )?get \+(\d+|x)/\+(\d+|x)(?:, where x is (.+))?$`)

func resolveSpellTypedHaveUntilEOT(gs *GameState, src *Permanent, e *gameast.ModificationEffect) bool {
	if gs == nil || src == nil || e == nil || len(e.Args) < 2 {
		return false
	}
	scope, _ := e.Args[0].(string)
	text, _ := e.Args[1].(string)
	scope = strings.ToLower(strings.TrimSpace(scope))
	text = strings.ToLower(strings.TrimSpace(text))
	scope, ok := strings.CutPrefix(scope, "until end of turn, ")
	if !ok {
		return false
	}
	match, other, ok := typedHaveScope(scope)
	if !ok {
		return false
	}
	var kws []string
	pow, tough := 0, 0
	if m := reSpellTypedHaveGet.FindStringSubmatch(text); m != nil {
		if m[1] != "" {
			if kws, ok = typedHaveKeywords(m[1]); !ok {
				return false
			}
		}
		seat := controllerSeat(src)
		x := 0
		if m[2] == "x" || m[3] == "x" {
			if m[4] == "" {
				return false
			}
			if x, ok = residualTokenCount(gs, src, seat, m[4]); !ok {
				return false
			}
		} else if m[4] != "" {
			return false
		}
		val := func(s string) int {
			if s == "x" {
				return x
			}
			n, _ := strconv.Atoi(s)
			return n
		}
		pow, tough = val(m[2]), val(m[3])
	} else if kws, ok = typedHaveKeywords(text); !ok {
		return false
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	var targets []*Permanent
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || !p.IsCreature() || (other && p == src) || !match(p) {
			continue
		}
		targets = append(targets, p)
	}
	for _, p := range targets {
		if pow != 0 || tough != 0 {
			p.Modifications = append(p.Modifications, Modification{
				Power:     pow,
				Toughness: tough,
				Duration:  "until_end_of_turn",
				Timestamp: gs.NextTimestamp(),
			})
			gs.LogEvent(Event{
				Kind:   "buff",
				Seat:   seat,
				Source: sourceName(src),
				Amount: pow,
				Details: map[string]interface{}{
					"target_card": p.Card.DisplayName(),
					"power":       pow,
					"toughness":   tough,
					"duration":    "until_end_of_turn",
				},
			})
		}
		// Granted abilities are cleared in the cleanup step (CR 514.2),
		// the same as resolveGrantAbility's until-end-of-turn grants.
		for _, kw := range kws {
			p.GrantedAbilities = append(p.GrantedAbilities, kw)
			gs.LogEvent(Event{
				Kind:   "grant_ability",
				Seat:   seat,
				Source: sourceName(src),
				Details: map[string]interface{}{
					"target_card": p.Card.DisplayName(),
					"ability":     kw,
					"duration":    "until_end_of_turn",
				},
			})
		}
	}
	gs.InvalidateCharacteristicsCache()
	return true
}
