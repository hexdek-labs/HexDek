package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// These printed abilities currently parse to residual or incomplete AST nodes.
// Observe the real event at its formation, not when a generic handler happens
// to resolve later. Queue real stack items via the existing trigger batch.
func livePayoff(gs *GameState, p *Permanent, name string) bool {
	return p != nil && p.Card != nil && strings.EqualFold(p.Card.DisplayName(), name) && !p.PhasedOut && !IsFaceDown(p) && !gs.HasLostAllAbilities(p) && !SeatHasLeftGame(gs, p.Controller)
}

func payoffSources(gs *GameState, name string) []*Permanent {
	var out []*Permanent
	for _, s := range gs.Seats {
		if s == nil || s.Lost || s.LeftGame {
			continue
		}
		for _, p := range s.Battlefield {
			if livePayoff(gs, p, name) {
				out = append(out, p)
			}
		}
	}
	return out
}

// Queue a callback on the same batch/stack path used by AST triggers. A
// non-nil empty sequence is a placeholder; resolution uses trigger_handler.
// The closure captures event-time values, including the controller.
func queuePayoff(gs *GameState, source *Permanent, f func(*GameState)) {
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	item := PushTriggeredAbility(gs, source, &gameast.Sequence{})
	if item == nil {
		return
	}
	if item.CostMeta == nil {
		item.CostMeta = map[string]interface{}{}
	}
	item.CostMeta["trigger_handler"] = &TriggerHandlerStackItem{
		SourcePerm:  source,
		HandlerFunc: func(g *GameState, _ *Permanent, _ map[string]interface{}) { f(g) },
	}
}

func payoffDraw(gs *GameState, source *Permanent, controller int, optional bool) {
	if controller < 0 || controller >= len(gs.Seats) || gs.Seats[controller] == nil || gs.Seats[controller].Lost {
		return
	}
	if optional {
		// AI policy: decline an optional draw from an empty library. Other
		// draw replacements/strategic reasons to decline are not exhaustive.
		if len(gs.Seats[controller].Library) == 0 {
			return
		}
		if h, ok := gs.Seats[controller].Hat.(interface {
			ShouldTriggerOptional(*GameState, int, gameast.Effect) bool
		}); ok && !h.ShouldTriggerOptional(gs, controller, &gameast.Draw{Count: *gameast.NumInt(1), Target: gameast.Self()}) {
			return
		}
	}
	DrawN(gs, controller, 1, source)
}

func observeCounterPlacement(gs *GameState, target *Permanent, kind string, amount int) {
	if gs == nil || target == nil || target.Card == nil || amount <= 0 {
		return
	}
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	// Keep first-placement history even if Danny arrives later in this turn.
	if target.Flags == nil {
		target.Flags = map[string]int{}
	}
	first := target.Flags["mill_draw_first_counter_turn"] != gs.Turn+1
	target.Flags["mill_draw_first_counter_turn"] = gs.Turn + 1
	seat := target.Controller
	if target.PhasedOut || !gs.IsCreatureOf(target) {
		return
	}
	if kind == "+1/+1" && livePayoff(gs, target, "Fathom Mage") {
		// Each counter (including doubled counters) is a separate trigger.
		for i := 0; i < amount; i++ {
			queuePayoff(gs, target, func(g *GameState) { payoffDraw(g, target, seat, true) })
		}
	}
	if !first || gs.HasLostAllAbilities(target) {
		return
	}
	// Danny grants the ability to the creature receiving counters. Multiple
	// instances of the grant each trigger; the creature is the source.
	for _, d := range payoffSources(gs, "Danny Pink") {
		if d.Controller == seat {
			queuePayoff(gs, target, func(g *GameState) { payoffDraw(g, target, seat, false) })
		}
	}
}

func observeMillBatchPayoffs(gs *GameState, results []MillResult, nonland int) {
	for _, z := range payoffSources(gs, "Zellix, Sanity Flayer") {
		for _, result := range results {
			for _, card := range result.Cards {
				if !CardHasTypeExact(card, "creature") {
					continue
				}
				// One Horror per PLAYER who mills any number of creatures.
				pt := [2]int{1, 1}
				PushTriggeredAbility(gs, z, &gameast.CreateToken{Count: *gameast.NumInt(1), PT: &pt, Types: []string{"creature", "horror"}, Color: []string{"B"}})
				break
			}
		}
	}
	if nonland <= 0 {
		return
	}
	for _, q := range payoffSources(gs, "Mirelurk Queen") {
		if q.Flags == nil {
			q.Flags = map[string]int{}
		}
		if q.Flags["queen_mill_trigger_turn"] == gs.Turn+1 {
			continue
		}
		q.Flags["queen_mill_trigger_turn"] = gs.Turn + 1
		seat := q.Controller
		queuePayoff(gs, q, func(g *GameState) {
			payoffDraw(g, q, seat, false)
			if permanentOnBattlefield(g, q) && !q.PhasedOut {
				PutCountersTriggered(g, q, "+1/+1", 1, q)
			}
		})
	}
}

func observeMindcrank(gs *GameState, seat, amount int) {
	if amount <= 0 {
		return
	}
	for _, p := range payoffSources(gs, "Mindcrank") {
		if p.Controller == seat {
			continue
		}
		queuePayoff(gs, p, func(g *GameState) { MillCards(g, seat, amount, p, "mindcrank_mill") })
	}
}

func observeOrbUntap(gs *GameState, untapped *Permanent) {
	if untapped == nil || untapped.PhasedOut {
		return
	}
	seat := untapped.Controller
	for _, p := range payoffSources(gs, "Mesmeric Orb") {
		queuePayoff(gs, p, func(g *GameState) { MillCards(g, seat, 1, p, "mesmeric_orb_mill") })
	}
}

func observeDreambornUpkeep(gs *GameState, seat int) {
	for _, p := range payoffSources(gs, "Dreamborn Muse") {
		queuePayoff(gs, p, func(g *GameState) {
			if seat >= 0 && seat < len(g.Seats) && g.Seats[seat] != nil {
				MillCards(g, seat, len(g.Seats[seat].Hand), p, "dreamborn_muse_mill")
			}
		})
	}
}

// Sphinx's current Oracle checks whether ANY TWO nonland cards milled in
// this instruction share a color. Count real colors, not color identity.
// Colorless isn't a color. A new mill instruction is a new batch.
func shareMilledColor(cards []*Card) bool {
	seen := map[string]bool{}
	for _, card := range cards {
		if card == nil || CardHasTypeExact(card, "land") {
			continue
		}
		current := map[string]bool{}
		for _, c := range card.Colors {
			c = strings.ToUpper(c)
			switch c {
			case "WHITE":
				c = "W"
			case "BLUE":
				c = "U"
			case "BLACK":
				c = "B"
			case "RED":
				c = "R"
			case "GREEN":
				c = "G"
			}
			if len(c) != 1 || !strings.Contains("WUBRG", c) {
				continue
			}
			if seen[c] {
				return true
			}
			current[c] = true
		}
		for c := range current {
			seen[c] = true
		}
	}
	return false
}

// Konrad observes actual zone destinations. "Dies" includes creature
// tokens; the other two clauses require creature cards, not tokens.
func observeKonradZone(gs *GameState, perm *Permanent, card *Card, from, to string) {
	if card == nil || from == to {
		return
	}
	dies := from == "battlefield" && to == "graveyard" && perm != nil && perm.IsCreature()
	creatureCard := CardHasTypeExact(card, "creature") && !CardHasTypeExact(card, "token")
	enters := creatureCard && from != "battlefield" && to == "graveyard"
	leaves := creatureCard && from == "graveyard" && to != "graveyard"
	if !dies && !enters && !leaves {
		return
	}
	for _, k := range payoffSources(gs, "Syr Konrad, the Grim") {
		if !(dies && k != perm || enters || leaves && card.Owner == k.Controller) {
			continue
		}
		seat := k.Controller
		queuePayoff(gs, k, func(g *GameState) {
			for _, opp := range g.Opponents(seat) {
				applyDamage(g, k, Target{Kind: TargetKindSeat, Seat: opp}, 1)
			}
		})
	}
}

// Mindskinner's ordinary player-damage prevention: when the source's
// controller is known, prevent damage to its opponents and mill all of
// that controller's opponents by the prevented amount in a single batch.
// Competing prevention effects retain the engine's existing ordering policy.
func applyMindskinner(gs *GameState, ctx *DamageContext) {
	if ctx == nil || ctx.Source == nil || ctx.Amount <= 0 || ctx.Prevented || ctx.TargetPerm != nil || ctx.TargetSeat == ctx.Source.Controller {
		return
	}
	if ctx.Kind != DamageCombatPlayer && ctx.Kind != DamageNonCombatPlayer {
		return
	}
	for _, m := range payoffSources(gs, "The Mindskinner") {
		if m.Controller != ctx.Source.Controller {
			continue
		}
		amount := ctx.Amount
		ctx.Prevented = true
		ctx.Amount = 0
		requests := []MillRequest{}
		for _, seat := range gs.Opponents(m.Controller) {
			requests = append(requests, MillRequest{Seat: seat, Count: amount})
		}
		gs.LogEvent(Event{Kind: "damage_prevented", Seat: m.Controller, Target: ctx.TargetSeat, Source: sourceName(m), Amount: amount, Details: map[string]interface{}{"reason": "mindskinner"}})
		MillBatch(gs, requests, m, "mindskinner_mill")
		return
	}
}
