package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Vindictive Lich — {3}{B} Creature — Zombie Wizard 4/1.
//
//	When this creature dies, choose one or more. Each mode must target a
//	different player.
//	• Target opponent sacrifices a creature of their choice.
//	• Target opponent discards two cards.
//	• Target opponent loses 5 life.
//
// The parser leaves the trigger body as a "choose one or more" residual
// and the three modes as stray statics, so the death trigger went on the
// stack and did nothing (tape r6 g503 #640-644).
//
// Mode policy: every mode is upside, so take as many as there are
// opponents, each on a different opponent: 5 life at an opponent it
// kills, then the sacrifice at an opponent with a creature, then the
// discard at the opponent with the most cards in hand, then any mode
// left that still does something at whoever remains.
func init() {
	registerVindictiveLich(Global())
	AddResetHook(registerVindictiveLich)
}

func registerVindictiveLich(r *Registry) {
	r.OnTriggerIf("Vindictive Lich", "dies", vindictiveLichDies, vindictiveLichSelfDeath)
}

func vindictiveLichSelfDeath(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
	p, _ := ctx["perm"].(*gameengine.Permanent)
	return perm != nil && p == perm
}

type vindictiveLichPick struct {
	mode string
	opp  int
}

func vindictiveLichPlan(gs *gameengine.GameState, seat int) []vindictiveLichPick {
	var opps []int
	for _, o := range gs.Opponents(seat) {
		if s := gs.Seats[o]; s != nil && !s.Lost {
			opps = append(opps, o)
		}
	}
	used := map[int]bool{}
	done := map[string]bool{}
	var plan []vindictiveLichPick
	take := func(mode string, ok func(o int) bool, better func(a, b int) bool) {
		if done[mode] {
			return
		}
		best := -1
		for _, o := range opps {
			if used[o] || !ok(o) {
				continue
			}
			if best < 0 || better(o, best) {
				best = o
			}
		}
		if best >= 0 {
			used[best], done[mode] = true, true
			plan = append(plan, vindictiveLichPick{mode, best})
		}
	}
	lowerLife := func(a, b int) bool { return gs.Seats[a].Life < gs.Seats[b].Life }
	biggerHand := func(a, b int) bool { return len(gs.Seats[a].Hand) > len(gs.Seats[b].Hand) }
	hasCreature := func(o int) bool { return len(creatureCandidates(gs, o)) > 0 }
	hasHand := func(o int) bool { return len(gs.Seats[o].Hand) > 0 }
	always := func(int) bool { return true }

	take("lose_life", func(o int) bool { return gs.Seats[o].Life <= 5 }, lowerLife)
	take("sacrifice", hasCreature, func(a, b int) bool { return len(creatureCandidates(gs, a)) < len(creatureCandidates(gs, b)) })
	take("discard", hasHand, biggerHand)
	take("lose_life", always, lowerLife)
	return plan
}

func vindictiveLichDies(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "vindictive_lich"
	if gs == nil || perm == nil {
		return
	}
	seat := perm.Controller
	plan := vindictiveLichPlan(gs, seat)
	if len(plan) == 0 {
		emitFail(gs, slug, "Vindictive Lich", "no_opponent", nil)
		return
	}
	// Modes resolve in printed order: sacrifice, discard, life loss.
	for _, mode := range []string{"sacrifice", "discard", "lose_life"} {
		for _, pk := range plan {
			if pk.mode != mode {
				continue
			}
			s := gs.Seats[pk.opp]
			if s == nil || s.Lost {
				continue
			}
			details := map[string]interface{}{"seat": seat, "mode": mode, "target": pk.opp}
			switch mode {
			case "sacrifice":
				if v := gameengine.ChooseForcedSacrifice(gs, pk.opp, creatureCandidates(gs, pk.opp), slug); v != nil {
					details["sacrificed"] = v.Card.DisplayName()
					gameengine.SacrificePermanent(gs, v, slug)
				}
			case "discard":
				n := 2
				if len(s.Hand) < n {
					n = len(s.Hand)
				}
				var picks []*gameengine.Card
				if s.Hat != nil {
					picks = s.Hat.ChooseDiscard(gs, pk.opp, s.Hand, n)
				}
				discarded := 0
				for _, c := range picks {
					if discarded < n && c != nil {
						gameengine.DiscardCard(gs, c, pk.opp)
						discarded++
					}
				}
				if discarded < n {
					discarded += gameengine.DiscardN(gs, pk.opp, n-discarded, "")
				}
				details["discarded"] = discarded
			case "lose_life":
				gameengine.LoseLife(gs, pk.opp, 5, "Vindictive Lich")
			}
			emit(gs, slug, "Vindictive Lich", details)
		}
	}
	_ = gs.CheckEnd()
}
