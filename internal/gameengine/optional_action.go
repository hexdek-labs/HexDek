package gameengine

import (
	"github.com/hexdek/hexdek/internal/gameast"
)

// optional_action.go — the decision "do you take this optional action?"
// for every "you may <action>" a player is offered: the Optional_ AST node
// (~1,700 corpus cards: "you may draw a card", "you may sacrifice a
// creature. If you do, ...", "you may search your library ...") and the
// per_card optional draws (Fathom Mage, Sylvan Library).
//
// resolveOptional used to accept every "may" for every player. The choice
// belongs to the player, so the engine now asks that player's Hat through
// OfferOptionalAction. A Hat without the decision gets
// DefaultOptionalActionDecision.

// OptionalActionOffer is one "you may <action>" choice.
type OptionalActionOffer struct {
	// Source is the name of the card offering the action.
	Source string
	// Kind classifies the action: "draw", "sacrifice", "discard", "mill",
	// "exile", "bounce", "destroy", "pay", "tutor", "reanimate", "recurse",
	// "counter", "token", "life", "tap", "untap", "damage", "other".
	Kind string
	// Effect is the optional action itself (nil for a per_card offer).
	Effect gameast.Effect
	// Reward is the "if you do, ..." sentence that follows, when known.
	Reward gameast.Effect
}

// OptionalActionChooser is the optional Hat decision for an
// OptionalActionOffer. Every Hat in internal/hat and the benchmark's
// scripted player implement it.
//
// Implementations MUST NOT mutate gs.
type OptionalActionChooser interface {
	ChooseOptionalAction(gs *GameState, seatIdx int, offer OptionalActionOffer) bool
}

// DefaultOptionalActionDecision is the baseline answer: take the action.
func DefaultOptionalActionDecision(gs *GameState, seatIdx int, offer OptionalActionOffer) bool {
	return true
}

// OfferOptionalAction asks seatIdx whether to take the offered action and
// logs the answer.
func OfferOptionalAction(gs *GameState, seatIdx int, offer OptionalActionOffer) bool {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return false
	}
	var yes bool
	if c, ok := gs.Seats[seatIdx].Hat.(OptionalActionChooser); ok && c != nil {
		yes = c.ChooseOptionalAction(gs, seatIdx, offer)
	} else {
		yes = DefaultOptionalActionDecision(gs, seatIdx, offer)
	}
	gs.LogEvent(Event{
		Kind:   "optional_action_choice",
		Seat:   seatIdx,
		Source: offer.Source,
		Details: map[string]interface{}{
			"kind":  offer.Kind,
			"taken": yes,
		},
	})
	return yes
}

// optionalActionKind classifies an optional body.
func optionalActionKind(e gameast.Effect) string {
	switch b := e.(type) {
	case *gameast.Draw:
		return "draw"
	case *gameast.Sacrifice:
		return "sacrifice"
	case *gameast.Discard:
		return "discard"
	case *gameast.Mill:
		return "mill"
	case *gameast.Exile:
		return "exile"
	case *gameast.Bounce:
		return "bounce"
	case *gameast.Destroy:
		return "destroy"
	case *gameast.Tutor:
		return "tutor"
	case *gameast.Reanimate:
		return "reanimate"
	case *gameast.Recurse:
		return "recurse"
	case *gameast.CounterMod:
		return "counter"
	case *gameast.CreateToken:
		return "token"
	case *gameast.GainLife:
		return "life"
	case *gameast.LoseLife:
		return "pay"
	case *gameast.TapEffect:
		return "tap"
	case *gameast.UntapEffect:
		return "untap"
	case *gameast.Damage:
		return "damage"
	case *gameast.Conditional:
		if b != nil && b.Body != nil {
			return optionalActionKind(b.Body)
		}
	case *gameast.ModificationEffect:
		if b != nil {
			switch b.ModKind {
			case "pay_mana_typed", "energy_pay", "may_pay_generic", "may_pay_amount":
				return "pay"
			case "tap_or_untap":
				return "tap"
			}
		}
	}
	return "other"
}
