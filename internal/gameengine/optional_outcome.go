package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// optional_outcome.go — "you may <action>. If you do, <effect>" when the
// "you may" half is an Optional_ node.
//
//	Markov Purifier      "… if you gained life this turn, you may pay {2}.
//	                      If you do, draw a card."
//	Death-Priest of Myrkul "… if a creature died this turn, you may pay {1}.
//	                      If you do, create a 1/1 black Skeleton …"
//	Sanguine Spy         "… you may pay 2 life. If you do, draw a card."
//	Lamplighter of Selhoff "… you may draw a card. If you do, discard a card."
//
// The exporter writes the first sentence as Conditional{gate,
// Optional_{action}} (or a bare Optional_) and the second as a
// did_prior_action Conditional. The did_prior_action gate reads the
// verdict its predecessor reports (prior_action_r179.go), but Optional_
// was not on the reporting allowlist, so every one of these read Unknown
// and the "if you do" half never happened even when the payment was made
// (Sanguine Spy paid 2 life and drew nothing).
//
// An Optional_ now reports exactly what its body reports: the controller
// is asked (optional_action.go); a taken body's own verdict — paid or not,
// drew or not — is the Optional_'s, a declined one reports not done. The life-payment form is
// decided here because LoseLife does not report: "you may pay N life"
// succeeds when the controller's life actually went down, and is not
// offered at all when their life total is below N (CR 119.4).

// resolveOptional runs an Optional_ node and, for the reporting forms,
// reports whether the optional action happened.
func resolveOptional(gs *GameState, src *Permanent, e *gameast.Optional_) {
	if e == nil || e.Body == nil {
		return
	}
	// "You may": the controller decides (optional_action.go). A declined
	// action did not happen, for the "if you do" after it.
	if seat := controllerSeat(src); seat >= 0 {
		reward := gs.pendingOptionalReward
		gs.pendingOptionalReward = nil
		if !OfferOptionalAction(gs, seat, OptionalActionOffer{
			Source: sourceName(src), Kind: optionalActionKind(e.Body), Effect: e.Body, Reward: reward, Src: src,
		}) {
			if priorActionReportingKind(e) {
				reportEffectOutcome(gs, false)
			}
			return
		}
	}
	if ll, ok := e.Body.(*gameast.LoseLife); ok {
		resolveOptionalLifePayment(gs, src, ll)
		return
	}
	ResolveEffect(gs, src, e.Body)
}

// optionalLifePayment reports whether ll is "[you may] pay/lose N life"
// for the controller with a fixed N.
func optionalLifePayment(ll *gameast.LoseLife) (int, bool) {
	if ll == nil || strings.ToLower(strings.TrimSpace(ll.Target.Base)) != "self" {
		return 0, false
	}
	n, ok := ll.Amount.IntVal()
	if !ok || n <= 0 {
		return 0, false
	}
	return n, true
}

func resolveOptionalLifePayment(gs *GameState, src *Permanent, ll *gameast.LoseLife) {
	n, fixed := optionalLifePayment(ll)
	seat := controllerSeat(src)
	if !fixed || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		// Not the controller paying a fixed amount: resolve as before,
		// without a verdict.
		ResolveEffect(gs, src, ll)
		return
	}
	s := gs.Seats[seat]
	// CR 119.4: life can be paid only if the life total is at least the
	// payment. The greedy policy also never pays itself to 0.
	if s.Life < n || s.Life-n <= 0 {
		gs.LogEvent(Event{
			Kind:    "may_pay_life",
			Seat:    seat,
			Source:  sourceName(src),
			Amount:  n,
			Details: map[string]interface{}{"paid": false, "rule": "119.4"},
		})
		reportEffectOutcome(gs, false)
		return
	}
	before := s.Life
	ResolveEffect(gs, src, ll)
	reportEffectOutcome(gs, s.Life < before)
}
