package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// group_lose_all_abilities.go — "Creatures lose all abilities." (Dress
// Down), "All creatures lose all abilities and have base power and
// toughness 1/1." (Humility), "Other creatures lose all abilities"
// (CR 613.1f layer 6, 613.4b layer 7b).
//
// Humility was registered by name and every other card with the same
// static did nothing. The static's text now registers the shared effect:
// creatures in scope have no abilities (so a creature entering has no
// enters ability to trigger, CR 603.6d) and, when printed, a set base
// power and toughness.

var reGroupLoseAll = regexp.MustCompile(`^(all |other )?creatures( you control| your opponents control)? lose all abilities(?: and have base power and toughness (\d+)/(\d+))?\.?$`)

func registerGroupLoseAllAbilities(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	for i, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Condition != nil {
			continue
		}
		// A placeholder static reads its printed line (Dress Down).
		m := reGroupLoseAll.FindStringSubmatch(strings.ToLower(strings.TrimSpace(abilityTextOrPrinted(p.Card, i, st.Raw))))
		if m == nil {
			continue
		}
		pow, tough := -1, -1
		if m[3] != "" {
			pow, _ = strconv.Atoi(m[3])
			tough, _ = strconv.Atoi(m[4])
		}
		registerLoseAllAbilities(gs, p, p.Card.DisplayName(), m[1] == "other ", strings.TrimSpace(m[2]), pow, tough)
		return
	}
}

// registerLoseAllAbilities registers the layer-6 strip (and the layer-7b
// base size when pow >= 0) over creatures in scope: "" every creature,
// "you control" / "your opponents control" by p's controller; other
// excludes p itself.
func registerLoseAllAbilities(gs *GameState, p *Permanent, name string, other bool, scope string, pow, tough int) {
	inScope := func(t *Permanent, chars *Characteristics) bool {
		if !charsHaveType(chars.Types, "creature") || (other && t == p) {
			return false
		}
		switch scope {
		case "you control":
			return t != nil && t.Controller == p.Controller
		case "your opponents control":
			return t != nil && t.Controller != p.Controller
		}
		return true
	}
	ts := gs.NextTimestamp()
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerAbility, Timestamp: ts,
		SourcePerm: p, SourceCardName: name,
		ControllerSeat: p.Controller,
		HandlerID:      layerHandlerKey("lose_all_abilities", p),
		Predicate:      func(*GameState, *Permanent) bool { return true },
		ApplyFn: func(_ *GameState, t *Permanent, chars *Characteristics) {
			if !inScope(t, chars) {
				return
			}
			chars.Abilities = nil
			chars.Keywords = nil
			chars.LostAllAbilities = true
		},
	})
	if pow < 0 {
		return
	}
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "b", Timestamp: ts,
		SourcePerm: p, SourceCardName: name,
		ControllerSeat: p.Controller,
		HandlerID:      layerHandlerKey("lose_all_abilities_pt", p),
		Predicate:      func(*GameState, *Permanent) bool { return true },
		ApplyFn: func(_ *GameState, t *Permanent, chars *Characteristics) {
			if !inScope(t, chars) {
				return
			}
			chars.Power, chars.Toughness = pow, tough
			chars.BasePower, chars.BaseToughness = pow, tough
		},
	})
}
