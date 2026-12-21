package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// MillRequest is one affected player's part of a single mill instruction.
// For "each opponent mills N", pass all opponents in ONE MillBatch call.
// Different instructions (even in the same spell) must use separate calls.
type MillRequest struct{ Seat, Count int }

// MillResult includes actual moved cards, including cards redirected to exile.
type MillResult struct {
	Seat  int
	Cards []*Card
}

// MillCards is the single-player form of MillBatch.
func MillCards(gs *GameState, seat, count int, src *Permanent, reason string) []*Card {
	r := MillBatch(gs, []MillRequest{{Seat: seat, Count: count}}, src, reason)
	if len(r) == 0 {
		return nil
	}
	return r[0].Cards
}

// MillBatch publishes one cards_milled event per instruction, after the
// existing zone move and count replacement paths. Do not use it for reveal,
// surveil, discard, or other non-mill moves. The existing zone-move engine
// still processes individual cards serially; this batches mill observers,
// not every kind of zone-change observer.
func MillBatch(gs *GameState, requests []MillRequest, src *Permanent, reason string) []MillResult {
	if gs == nil {
		return nil
	}
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	// Record Mothman observers before the event, not creatures entering as
	// a consequence of an individual legacy zone-change handler.
	var mothmen []*Permanent
	for _, s := range gs.Seats {
		if s == nil || s.Lost || s.LeftGame {
			continue
		}
		for _, p := range s.Battlefield {
			if p != nil && p.Card != nil && !p.PhasedOut && !IsFaceDown(p) && strings.EqualFold(p.Card.DisplayName(), "The Wise Mothman") && !gs.HasLostAllAbilities(p) {
				mothmen = append(mothmen, p)
			}
		}
	}
	results := make([]MillResult, 0, len(requests))
	total, nonland := 0, 0
	seats := make([]int, 0, len(requests))
	names := make([][]string, 0, len(requests))
	seen := map[int]bool{}
	for _, req := range requests {
		if seen[req.Seat] {
			continue
		}
		seen[req.Seat] = true
		cards := millCardsWithoutBatch(gs, req.Seat, req.Count, src, reason)
		results = append(results, MillResult{Seat: req.Seat, Cards: cards})
		if len(cards) == 0 {
			continue
		}
		seats = append(seats, req.Seat)
		group := make([]string, 0, len(cards))
		for _, card := range cards {
			total++
			if !CardHasTypeExact(card, "land") {
				nonland++
			}
			group = append(group, card.DisplayName())
		}
		names = append(names, group)
	}
	if total == 0 {
		return results
	}
	gs.LogEvent(Event{Kind: "mill_batch", Seat: controllerSeat(src), Target: -1, Source: sourceName(src), Amount: total, Details: map[string]interface{}{"seats": seats, "cards_by_seat": names, "nonland_count": nonland, "reason": reason}})
	if nonland > 0 {
		for _, p := range mothmen {
			if !permanentOnBattlefield(gs, p) || p.PhasedOut || IsFaceDown(p) || gs.HasLostAllAbilities(p) {
				continue
			}
			queueCounterSpread(gs, p, nonland)
		}
	}
	observeMillBatchPayoffs(gs, results, nonland)
	FireCardTrigger(gs, "cards_milled", map[string]interface{}{"results": results, "total": total, "nonland_count": nonland, "source_perm": src})
	return results
}

// queueCounterSpread uses the AST trigger queue for deferral and APNAP.
// Store the cap before the batch drains. At stack placement a separate
// chooser selects distinct legal targets; no lazy re-target on resolution.
func queueCounterSpread(gs *GameState, src *Permanent, limit int) {
	if limit <= 0 {
		return
	}
	item := PushTriggeredAbility(gs, src, &gameast.CounterMod{Op: "put", Count: *gameast.NumInt(1), CounterKind: "+1/+1", Target: gameast.Filter{Base: "creature", Quantifier: "up_to_n", Count: gameast.NumInt(limit), Targeted: true}})
	if item == nil {
		return
	}
	if item.CostMeta == nil {
		item.CostMeta = map[string]interface{}{}
	}
	item.CostMeta["counter_spread_limit"] = limit
}

func isCounterSpread(item *StackItem) bool {
	if item == nil {
		return false
	}
	n, _ := item.CostMeta["counter_spread_limit"].(int)
	return n > 0
}

// The initial AI policy chooses up to the cap among its own legal creatures;
// the Oracle restriction is any creature, so controller changes do not
// invalidate a target on resolution. A Hat selects among beneficial targets.
func prepareCounterSpread(gs *GameState, item *StackItem) {
	if !isCounterSpread(item) {
		return
	}
	limit, _ := item.CostMeta["counter_spread_limit"].(int)
	seat := item.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil || gs.Seats[seat].Lost || gs.Seats[seat].LeftGame {
		return
	}
	s := gs.Seats[seat]
	legal := make([]Target, 0, len(s.Battlefield))
	for _, p := range s.Battlefield {
		if p != nil && p.Card != nil && !p.PhasedOut && gs.IsCreatureOf(p) && CanBeTargetedByCombat(gs, p, seat, item.Card) {
			legal = append(legal, Target{Kind: TargetKindPermanent, Permanent: p, Seat: p.Controller})
		}
	}
	for len(legal) > 0 && len(item.Targets) < limit {
		idx := 0
		if s.Hat != nil {
			chosen := s.Hat.ChooseTarget(gs, seat, gameast.Filter{Base: "creature", Targeted: true, YouControl: true}, legal)
			for i, t := range legal {
				if t.Permanent == chosen.Permanent {
					idx = i
					break
				}
			}
		}
		item.Targets = append(item.Targets, legal[idx])
		legal = append(legal[:idx], legal[idx+1:]...)
	}
	gs.LogEvent(Event{Kind: "mill_counter_targets", Seat: seat, Target: -1, Source: sourceName(item.Source), Amount: len(item.Targets), Details: map[string]interface{}{"limit": limit}})
}

func resolveCounterSpread(gs *GameState, item *StackItem) {
	// The generic stack gate has already removed vanished, phased-out,
	// shrouded, hexproof and protected targets. Recheck actual creature type.
	src := item.Source
	if src != nil && src.Controller != item.Controller {
		copySrc := *src
		copySrc.Controller = item.Controller
		src = &copySrc
	}
	for _, t := range item.Targets {
		if t.Permanent == nil || !gs.IsCreatureOf(t.Permanent) {
			continue
		}
		if n := PutCountersTriggered(gs, t.Permanent, "+1/+1", 1, src); n > 0 {
			gs.LogEvent(Event{Kind: "counter_mod", Seat: item.Controller, Target: t.Permanent.Controller, Source: sourceName(src), Amount: n, Details: map[string]interface{}{"target_card": t.Permanent.Card.DisplayName(), "op": "put", "counter_kind": "+1/+1"}})
		}
	}
}
