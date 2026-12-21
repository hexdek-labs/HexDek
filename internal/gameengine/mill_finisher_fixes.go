package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Resolve the printed half-library instructions that currently parse as
// residual text (or, for Kitsune, as an incorrect constant of one).
// All destinations share one mill batch, including when amounts differ.
func resolveMillFinisher(gs *GameState, item *StackItem) bool {
	if item == nil || item.Card == nil || item.Source != nil {
		return false
	}
	name := item.Card.DisplayName()
	src := &Permanent{Card: item.Card, Controller: item.Controller, Owner: item.Card.Owner}
	requests := []MillRequest{}
	switch name {
	case "Maddening Cacophony":
		kicked := false
		switch v := item.CostMeta["kicked"].(type) {
		case bool:
			kicked = v
		case int:
			kicked = v > 0
		}
		for _, seat := range gs.Opponents(item.Controller) {
			n := 8
			if kicked {
				n = (len(gs.Seats[seat].Library) + 1) / 2
			}
			requests = append(requests, MillRequest{Seat: seat, Count: n})
		}
	case "Kitsune's Technique":
		// Announcement has locked the target. A missing target is not
		// permission to mill a different opponent.
		for _, t := range item.Targets {
			if t.Kind == TargetKindSeat && t.Seat != item.Controller && isTargetStillLegal(gs, item, t) {
				requests = append(requests, MillRequest{Seat: t.Seat, Count: (len(gs.Seats[t.Seat].Library) + 1) / 2})
				break
			}
		}
	case "Singularity Rupture":
		// Destruction is first. Mill multipliers on destroyed creatures
		// no longer apply. Trigger resolution remains deferred by stack.go.
		resolveDestroy(gs, src, &gameast.Destroy{Target: gameast.Filter{Base: "creature", Quantifier: "all"}})
		for _, t := range item.Targets {
			if t.Kind == TargetKindSeat && isTargetStillLegal(gs, item, t) {
				requests = append(requests, MillRequest{Seat: t.Seat, Count: len(gs.Seats[t.Seat].Library) / 2})
			}
		}
	default:
		return false
	}
	MillBatch(gs, requests, src, strings.ToLower(name))
	return true
}

// Announce targets for the two printed targeted mill spells whose parsed
// effects do not expose the complete targeting instruction. AI selects all
// living opponents for Rupture; explicit targets (including zero) are kept.
func announceMillFinisherTargets(gs *GameState, item *StackItem) {
	if item == nil || item.Card == nil || item.Targets != nil {
		return
	}
	src := &Permanent{Card: item.Card, Controller: item.Controller, Owner: item.Card.Owner}
	switch item.Card.DisplayName() {
	case "Kitsune's Technique":
		item.Targets = AnnounceTargets(gs, src, item.Controller, gameast.Filter{Base: "opponent", Quantifier: "one", Targeted: true})
	case "Singularity Rupture":
		item.Targets = []Target{}
		for _, s := range gs.Opponents(item.Controller) {
			item.Targets = append(item.Targets, Target{Kind: TargetKindSeat, Seat: s})
		}
	}
}

// Fleet Swallower is an attack trigger, not a combat-damage trigger.
func queueFleetSwallower(gs *GameState, p *Permanent) {
	f := gameast.Filter{Base: "player", Quantifier: "one", Targeted: true}
	ts := AnnounceTargets(gs, p, p.Controller, f)
	if len(ts) == 0 {
		return
	}
	seat := ts[0].Seat
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	before := len(gs.pendingTriggers)
	queuePayoff(gs, p, func(g *GameState) {
		if seat >= 0 && seat < len(g.Seats) && !SeatHasLeftGame(g, seat) {
			MillCards(g, seat, (len(g.Seats[seat].Library)+1)/2, p, "fleet_swallower")
		}
	})
	if len(gs.pendingTriggers) > before {
		gs.pendingTriggers[len(gs.pendingTriggers)-1].Targets = ts
	}
}

// The Water Crystal has one nonmana activated ability; the stack item
// locks its controller and the hand size is measured at resolution.
func resolveWaterCrystalActivation(gs *GameState, item *StackItem) bool {
	if item == nil || item.Source == nil || item.Source.Card == nil || item.Source.Card.DisplayName() != "The Water Crystal" || item.Controller < 0 || item.Controller >= len(gs.Seats) || gs.Seats[item.Controller] == nil {
		return false
	}
	n := len(gs.Seats[item.Controller].Hand)
	requests := make([]MillRequest, 0, len(gs.Seats)-1)
	for _, seat := range gs.Opponents(item.Controller) {
		requests = append(requests, MillRequest{Seat: seat, Count: n})
	}
	// The ability's controller can differ from the source's current controller.
	src := *item.Source
	src.Controller = item.Controller
	MillBatch(gs, requests, &src, "water_crystal_activation")
	return true
}
