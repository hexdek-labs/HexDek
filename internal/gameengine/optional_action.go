package gameengine

import (
	"strings"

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
	// Src is the permanent offering the action (nil when unknown); a
	// sacrifice of "another" creature excludes it.
	Src *Permanent
}

// OptionalActionChooser is the optional Hat decision for an
// OptionalActionOffer. Every Hat in internal/hat and the benchmark's
// scripted player implement it.
//
// Implementations MUST NOT mutate gs.
type OptionalActionChooser interface {
	ChooseOptionalAction(gs *GameState, seatIdx int, offer OptionalActionOffer) bool
}

// DefaultOptionalActionDecision is the baseline answer. Actions that only
// help are taken. An action that costs the chooser is weighed against the
// "if you do" reward after it:
//
//   - sacrifice: taken when a cheap permanent can go (a token, or a
//     creature of mana value and power 2 or less), or when the reward is
//     worth at least a card and something other than the commander can go;
//   - discard: taken with a spare card in hand (five or more cards, or a
//     land while five lands are out), or for a reward worth a card when
//     the hand has two or more cards;
//   - mill yourself: taken while the library holds more than ten cards;
//   - draw: taken unless the library is too small for it.
func DefaultOptionalActionDecision(gs *GameState, seatIdx int, offer OptionalActionOffer) bool {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return true
	}
	seat := gs.Seats[seatIdx]
	reward := optionalRewardValue(offer.Reward)
	switch offer.Kind {
	case "sacrifice":
		return optionalSacrificeWorth(gs, seatIdx, offer, reward)
	case "discard":
		if len(seat.Hand) >= 5 {
			return true
		}
		if optionalLandsInHand(seat) > 0 && optionalLandsOut(seat) >= 5 {
			return true
		}
		return reward >= 2 && len(seat.Hand) >= 2
	case "mill":
		return len(seat.Library) > 10
	case "draw":
		// Drawing from a library too small for the draw loses the game.
		n := 1
		if d, ok := offer.Effect.(*gameast.Draw); ok && d != nil && d.Count.IsInt && d.Count.Int > 0 {
			n = d.Count.Int
		}
		return len(seat.Library) >= n
	}
	return true
}

// optionalRewardValue rates an "if you do" reward in rough mana.
func optionalRewardValue(e gameast.Effect) int {
	switch r := e.(type) {
	case nil:
		return 0
	case *gameast.ModificationEffect:
		if r != nil && len(r.Args) > 0 {
			if txt, ok := r.Args[0].(string); ok {
				return optionalRewardTextValue(txt)
			}
		}
		return 2
	case *gameast.Draw, *gameast.Destroy, *gameast.Exile, *gameast.Tutor, *gameast.Reanimate:
		return 3
	case *gameast.Sequence:
		v := 0
		for _, it := range r.Items {
			v += optionalRewardValue(it)
		}
		return v
	}
	return 2
}

// optionalSacrificeWorth decides an optional sacrifice.
func optionalSacrificeWorth(gs *GameState, seatIdx int, offer OptionalActionOffer, reward int) bool {
	sac, _ := offer.Effect.(*gameast.Sacrifice)
	if c, ok := offer.Effect.(*gameast.Conditional); ok && c != nil {
		sac, _ = c.Body.(*gameast.Sacrifice)
	}
	if sac == nil {
		return true
	}
	another := filterHasExtra(sac.Query, "another")
	cheap, other := false, false
	for _, p := range gs.Seats[seatIdx].Battlefield {
		if p == nil || p.PhasedOut || (another && p == offer.Src) || !matchesPermanentIn(gs, sac.Query, p) {
			continue
		}
		if p.IsToken() || (p.IsCreature() && p.ManaValue() <= 2 && p.Power() <= 2) ||
			(!p.IsCreature() && p.ManaValue() == 0) {
			cheap = true
		}
		if p.Card == nil || !IsCommanderCard(gs, seatIdx, p.Card) {
			other = true
		}
	}
	return cheap || (reward >= 3 && other)
}

func optionalLandsInHand(s *Seat) int {
	n := 0
	for _, c := range s.Hand {
		if c != nil && cardHasType(c, "land") {
			n++
		}
	}
	return n
}

func optionalLandsOut(s *Seat) int {
	n := 0
	for _, p := range s.Battlefield {
		if p != nil && p.IsLand() {
			n++
		}
	}
	return n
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

// optionalRewardTextValue rates a residual reward sentence.
func optionalRewardTextValue(txt string) int {
	t := strings.ToLower(txt)
	switch {
	case strings.Contains(t, "gain control"):
		return 5
	case strings.Contains(t, "draw"), strings.Contains(t, "destroy target"), strings.Contains(t, "exile target"),
		strings.Contains(t, "search your library"):
		return 3
	}
	return 2
}
