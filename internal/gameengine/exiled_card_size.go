package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// exiled_card_size.go — a permanent whose size reads the creature card its
// own ability exiled (CR 607.2a linked abilities):
//
//   - Duplicant: "As long as a card exiled with this creature is a creature
//     card, this creature has the power, toughness, and creature types of
//     the last creature card exiled with it." (layer 7b base size, layer 4
//     creature types; CR 613.4b, 613.1d)
//   - Phyrexian Ingester: "This creature gets +X/+Y, where X is the exiled
//     creature card's power and Y is its toughness." (layer 7c)
//
// Both statics were text the engine never read, so Duplicant stayed a 2/4
// and Ingester a 3/3 whatever they exiled. The exiled card comes from the
// permanent's exiled-with record (exiled_with.go).

const (
	duplicantSizeText = "as long as a card exiled with this creature is a creature card, this creature has the power, toughness, and creature types of the last creature card exiled with it"
	ingesterSizeText  = "this creature gets +x/+y, where x is the exiled creature card's power and y is its toughness"
)

// lastCreatureExiledWith is the last creature card p's abilities exiled
// that is still in exile, or nil.
func lastCreatureExiledWith(gs *GameState, p *Permanent) *Card {
	cards := CardsExiledWith(gs, p)
	for i := len(cards) - 1; i >= 0; i-- {
		if cardHasType(cards[i], "creature") {
			return cards[i]
		}
	}
	return nil
}

func registerExiledCardSize(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	for _, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok {
			continue
		}
		switch strings.TrimSuffix(strings.ToLower(strings.TrimSpace(st.Raw)), ".") {
		case duplicantSizeText:
			registerTakesExiledSize(gs, p)
		case ingesterSizeText:
			registerGetsExiledSize(gs, p)
		}
	}
}

func registerTakesExiledSize(gs *GameState, p *Permanent) {
	self := func(_ *GameState, t *Permanent) bool { return t == p }
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerType, Timestamp: p.Timestamp,
		SourcePerm: p, SourceCardName: p.Card.DisplayName(), ControllerSeat: p.Controller,
		HandlerID: layerHandlerKey("exiled_card_types", p),
		Predicate: self,
		ApplyFn: func(gs *GameState, _ *Permanent, chars *Characteristics) {
			c := lastCreatureExiledWith(gs, p)
			if c == nil {
				return
			}
			for sub := range creatureSubtypesOf(c) {
				if !charsHaveType(chars.Types, sub) {
					chars.Types = append(chars.Types, sub)
				}
			}
		},
	})
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "b", Timestamp: p.Timestamp,
		SourcePerm: p, SourceCardName: p.Card.DisplayName(), ControllerSeat: p.Controller,
		HandlerID: layerHandlerKey("exiled_card_size", p),
		Predicate: self,
		ApplyFn: func(gs *GameState, _ *Permanent, chars *Characteristics) {
			c := lastCreatureExiledWith(gs, p)
			if c == nil {
				return
			}
			chars.Power, chars.Toughness = c.BasePower, c.BaseToughness
			chars.BasePower, chars.BaseToughness = c.BasePower, c.BaseToughness
		},
	})
}

func registerGetsExiledSize(gs *GameState, p *Permanent) {
	gs.RegisterContinuousEffect(&ContinuousEffect{
		Layer: LayerPT, Sublayer: "c", Timestamp: p.Timestamp,
		SourcePerm: p, SourceCardName: p.Card.DisplayName(), ControllerSeat: p.Controller,
		HandlerID: layerHandlerKey("exiled_card_buff", p),
		Predicate: func(_ *GameState, t *Permanent) bool { return t == p },
		ApplyFn: func(gs *GameState, _ *Permanent, chars *Characteristics) {
			c := lastCreatureExiledWith(gs, p)
			if c == nil {
				return
			}
			chars.Power += c.BasePower
			chars.Toughness += c.BaseToughness
		},
	})
}
