package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// mod_kind_opp_lose_kw.go — "Creatures your opponents control lose <kw>
// and can't have or gain <kw>." (the Archetype cycle: Courage, Finality,
// Imagination, Endurance, Aggression).
//
// The exporter emits opp_lose_kw{kw, kw} and nothing registered it, so an
// opponent's first striker kept first strike (tape r16 g1502 #1833, #1880:
// a Construct with Daybreak Coronet's first strike still dealt damage in
// the first-strike step after Archetype of Courage resolved).
//
// "Can't have or gain" beats every grant whatever its timestamp, so the
// removal runs in its own pass at the end of layer 6 (sublayer
// layerAbilityCantHave in GetEffectiveCharacteristics), after the grants,
// including those applied in APNAP / timestamp order after this one.

const layerAbilityCantHave = "cant_have"

func registerOppLoseKeyword(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	src := p
	for i, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "opp_lose_kw" || st.Condition != nil {
			continue
		}
		kw := strings.ToLower(strings.TrimSpace(modArgString(st.Modification.Args, 0)))
		if kw == "" {
			continue
		}
		gs.RegisterContinuousEffect(&ContinuousEffect{
			Layer:          LayerAbility,
			Sublayer:       layerAbilityCantHave,
			Timestamp:      src.Timestamp,
			SourcePerm:     src,
			SourceCardName: src.Card.DisplayName(),
			ControllerSeat: src.Controller,
			HandlerID:      layerHandlerKey("ast-opp-lose-kw-"+itoaLayers(i)+"-"+kw, src),
			Predicate: func(gs *GameState, t *Permanent) bool {
				return t != nil && t.Controller != src.Controller && !SeatHasLeftGame(gs, src.Controller)
			},
			ApplyFn: func(_ *GameState, _ *Permanent, chars *Characteristics) {
				if !charsHaveType(chars.Types, "creature") {
					return
				}
				// A fresh slice: chars.Keywords may share its array with
				// a cached base.
				kept := make([]string, 0, len(chars.Keywords))
				for _, k := range chars.Keywords {
					if !strings.EqualFold(k, kw) {
						kept = append(kept, k)
					}
				}
				chars.Keywords = kept
			},
		})
	}
}
