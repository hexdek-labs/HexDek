package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// draw_doubler_static.go — "If you would draw a card, draw two cards
// instead" and its qualified forms, read from the card's own static
// (if_intervening_tail ["<when>", "draw two cards instead"]):
//
//	Thought Reflection        (would_event_check draw_card)
//	Teferi's Ageless Insight,
//	Alhammarret's Archive     "... except the first one you draw in each of
//	                          your draw steps"
//	Phial of Galadriel        "... while you have no cards in hand"
//
// Before, Thought Reflection and Alhammarret's Archive were registered by
// name (the Archive without its draw-step exception) and Teferi's Ageless
// Insight did nothing. The would_draw event now says when a draw is the
// first one of its player's own draw step (drawCards), which the exception
// reads.

type drawDoublerCond int

const (
	drawDoubleAlways drawDoublerCond = iota
	drawDoubleExceptFirstInDrawStep
	drawDoubleEmptyHand
)

func drawDoublerConds(p *Permanent) []drawDoublerCond {
	if p == nil || p.Card == nil || p.Card.AST == nil {
		return nil
	}
	var out []drawDoublerCond
	for _, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "if_intervening_tail" || len(st.Modification.Args) < 2 {
			continue
		}
		if tail, _ := st.Modification.Args[1].(string); strings.TrimSpace(strings.ToLower(tail)) != "draw two cards instead" {
			continue
		}
		switch a := st.Modification.Args[0].(type) {
		case *gameast.Modification:
			if a.ModKind == "would_event_check" && len(a.Args) > 0 {
				if ev, _ := a.Args[0].(string); ev == "draw_card" {
					out = append(out, drawDoubleAlways)
				}
			}
		case string:
			switch strings.TrimSpace(strings.ToLower(a)) {
			case "you would draw a card":
				out = append(out, drawDoubleAlways)
			case "you would draw a card except the first one you draw in each of your draw steps":
				out = append(out, drawDoubleExceptFirstInDrawStep)
			case "you would draw a card while you have no cards in hand":
				out = append(out, drawDoubleEmptyHand)
			}
		}
	}
	return out
}

func registerDrawDoublers(gs *GameState, p *Permanent) {
	for i, cond := range drawDoublerConds(p) {
		cond := cond
		controller := p.Controller
		gs.RegisterReplacement(&ReplacementEffect{
			EventType:      "would_draw",
			HandlerID:      handlerKey(p.Card.DisplayName(), "draw_dbl_"+itoaLayers(i), p),
			SourcePerm:     p,
			ControllerSeat: controller,
			Timestamp:      p.Timestamp,
			Category:       CategoryOther,
			Applies: func(gs *GameState, ev *ReplEvent) bool {
				if ev.TargetSeat != p.Controller || ev.Count() <= 0 {
					return false
				}
				switch cond {
				case drawDoubleExceptFirstInDrawStep:
					first, _ := ev.Payload["first_in_own_draw_step"].(bool)
					return !first
				case drawDoubleEmptyHand:
					return len(gs.Seats[p.Controller].Hand) == 0
				}
				return true
			},
			ApplyFn: func(gs *GameState, ev *ReplEvent) {
				ev.SetCount(ev.Count() * 2)
				gs.LogEvent(Event{
					Kind: "replacement_applied", Seat: controller,
					Source:  p.Card.DisplayName(),
					Amount:  ev.Count(),
					Details: map[string]interface{}{"rule": "614", "effect": "draw_doubler"},
				})
			},
		})
	}
}
