package gameengine

import "github.com/hexdek/hexdek/internal/gameast"

// counter_move_remove.go — target choice and the move itself for
// "remove a <kind> counter from target creature" and "move a <kind>
// counter from this <permanent> onto target creature".

// harmfulCounterKind: a counter its holder wants gone.
func harmfulCounterKind(kind string) bool {
	switch kind {
	case "-1/-1", "stun", "rot", "bribery", "doom", "slime", "corruption":
		return true
	}
	return false
}

// preferCounterHolder replaces a remove target that has no counter of
// kind with a matching permanent that has one: the controller's own when
// the counter is harmful, an opponent's otherwise. The picked targets are
// kept when they already hold the counter.
func preferCounterHolder(gs *GameState, src *Permanent, f gameast.Filter, kind string, targets []Target) []Target {
	for _, t := range targets {
		if t.Kind == TargetKindPermanent && t.Permanent != nil && t.Permanent.Counters != nil && t.Permanent.Counters[kind] > 0 {
			return targets
		}
	}
	seat := controllerSeat(src)
	var best *Permanent
	for i, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.Counters == nil || p.Counters[kind] <= 0 || !matchesPermanentIn(gs, f, p) || !matchesControl(f, i, seat) {
				continue
			}
			mine := p.Controller == seat
			if best == nil || (mine == harmfulCounterKind(kind) && (best.Controller == seat) != harmfulCounterKind(kind)) {
				best = p
			}
		}
	}
	if best == nil {
		return targets
	}
	return []Target{{Kind: TargetKindPermanent, Permanent: best, Seat: best.Controller}}
}

// moveFromSelfTargets: the permanent a counter moves onto is another
// permanent; prefer the controller's own (a +1/+1 or shield counter is a
// gift).
func moveFromSelfTargets(gs *GameState, src *Permanent, f gameast.Filter, targets []Target) []Target {
	seat := controllerSeat(src)
	var keep []Target
	for _, t := range targets {
		if t.Kind == TargetKindPermanent && t.Permanent != nil && t.Permanent != src && t.Permanent.Controller == seat {
			keep = append(keep, t)
		}
	}
	if len(keep) > 0 {
		return keep
	}
	if seat >= 0 && seat < len(gs.Seats) && gs.Seats[seat] != nil {
		for _, p := range gs.Seats[seat].Battlefield {
			if p != nil && p != src && matchesPermanentIn(gs, f, p) {
				return []Target{{Kind: TargetKindPermanent, Permanent: p, Seat: seat}}
			}
		}
	}
	var other []Target
	for _, t := range targets {
		if t.Kind == TargetKindPermanent && t.Permanent != nil && t.Permanent != src {
			other = append(other, t)
		}
	}
	return other
}

// moveCounterFromSource moves up to n counters of kind from src onto dst
// (CR 122.5: removed from one, put onto the other — the put goes through
// the replacement chain). Returns how many dst received.
func moveCounterFromSource(gs *GameState, src, dst *Permanent, kind string, n int) int {
	if src == nil || dst == nil || src == dst || !permanentOnBattlefield(gs, src) || src.Counters == nil {
		return 0
	}
	if have := src.Counters[kind]; have < n {
		n = have
	}
	if n <= 0 {
		return 0
	}
	src.AddCounter(kind, -n)
	modified, cancelled := FirePutCounterEvent(gs, dst, kind, n, src)
	if cancelled || modified <= 0 {
		return 0
	}
	dst.AddCounter(kind, modified)
	return modified
}
