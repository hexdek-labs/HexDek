package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// token_replacements.go — would_create_token replacements that are not a
// plain "twice that many" doubler.
//
// Chatterfang, Squirrel General: "If one or more tokens would be created
// under your control, those tokens plus that many 1/1 green Squirrel
// creature tokens are created instead." It was a token_created TRIGGER:
// the Squirrels came later, on the stack, could be responded to, and
// were made by CreateCreatureToken once per trigger with a re-entrancy
// guard bounding it. As a replacement (CR 614.1a) the Squirrels are
// created in the same event as the tokens.
//
// Ojer Taq, Deepest Foundation: "If one or more creature tokens would be
// created under your control, three times that many of those tokens are
// created instead." It had no handler at all.

const (
	chatterfangText = "those tokens plus that many 1/1 green squirrel creature tokens are created instead"
	ojerTaqText     = "if one or more creature tokens would be created under your control, three times that many of those tokens are created instead"
)

// permStaticSays reports whether p has a static ability whose text
// contains phrase.
func permStaticSays(p *Permanent, phrase string) bool {
	if p == nil || p.Card == nil || p.Card.AST == nil || p.PhasedOut || IsFaceDown(p) {
		return false
	}
	for _, ab := range p.Card.AST.Abilities {
		if st, ok := ab.(*gameast.Static); ok && strings.Contains(strings.ToLower(st.Raw), phrase) {
			return true
		}
	}
	return false
}

// createChatterfangSquirrels creates the Squirrels each Chatterfang its
// controller controls adds to a token-creation event that is creating n
// tokens (after the replacement chain). k Chatterfangs make (2^k - 1)*n
// Squirrels: each adds "that many" of everything the event already makes.
// The doublers already scaled n; the Squirrels are part of the same event
// (they are not created again through the chain). When the original
// tokens are not creatures, an Ojer Taq (creature tokens only) is applied
// to the Squirrels: the controller orders Chatterfang first.
func createChatterfangSquirrels(gs *GameState, seat, n int, kind TokenKind) {
	if gs == nil || n <= 0 || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	fangs, taqs := 0, 0
	for _, p := range gs.Seats[seat].Battlefield {
		switch {
		case permStaticSays(p, chatterfangText):
			fangs++
		case permStaticSays(p, ojerTaqText):
			taqs++
		}
	}
	if fangs == 0 {
		return
	}
	squirrels := 0
	total := n
	for i := 0; i < fangs; i++ {
		squirrels += total
		total *= 2
	}
	if kind == TokenKindNoncreature {
		for i := 0; i < taqs; i++ {
			squirrels *= 3
		}
	}
	for i := 0; i < squirrels; i++ {
		if p := CreateCreatureToken(gs, seat, "Squirrel Token", []string{"creature", "squirrel"}, 1, 1); p != nil && p.Card != nil {
			p.Card.Colors = []string{"G"}
		}
	}
	gs.LogEvent(Event{
		Kind:   "replacement_applied",
		Seat:   seat,
		Source: "Chatterfang, Squirrel General",
		Amount: squirrels,
		Details: map[string]interface{}{
			"rule":   "614.1a",
			"effect": "plus_that_many_squirrels",
		},
	})
}

// RegisterOjerTaq registers Ojer Taq's creature-token tripler.
func RegisterOjerTaq(gs *GameState, p *Permanent) {
	if gs == nil || p == nil {
		return
	}
	gs.RegisterReplacement(&ReplacementEffect{
		EventType:      "would_create_token",
		HandlerID:      handlerKey("Ojer Taq, Deepest Foundation", "creature_token_triple", p),
		SourcePerm:     p,
		ControllerSeat: p.Controller,
		Timestamp:      p.Timestamp,
		Category:       CategoryOther,
		Applies: func(gs *GameState, ev *ReplEvent) bool {
			if ev.TargetSeat != p.Controller || ev.Count() <= 0 {
				return false
			}
			k, _ := ev.Payload["token_kind"].(int)
			return TokenKind(k) == TokenKindCreature
		},
		ApplyFn: func(gs *GameState, ev *ReplEvent) {
			ev.SetCount(ev.Count() * 3)
			gs.LogEvent(Event{
				Kind: "replacement_applied", Seat: p.Controller,
				Source:  "Ojer Taq, Deepest Foundation",
				Amount:  ev.Count(),
				Details: map[string]interface{}{"rule": "614.1a", "effect": "creature_tokens_tripled"},
			})
		},
	})
}
