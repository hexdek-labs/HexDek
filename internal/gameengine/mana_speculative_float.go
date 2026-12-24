package gameengine

// Speculative mana floats.
//
// The tournament pilot funds spells by tapping its whole mana base into
// the pool up front (tapAllManaSources) and paying from the float. That
// is a planning shortcut, not a rules action a real player would take:
// a player taps what they spend. While the pool only emptied at the end
// step the shortcut was harmless, but CR 106.4 empties every player's
// pool at the end of each step and phase, so the unspent part of a
// speculative tap would be thrown away and its lands left tapped for the
// rest of the turn (and through every opponent's turn).
//
// SpeculativeManaTap records, on the permanent, exactly what a pure tap
// added to the pool. ReleaseSpeculativeMana runs just before a pool
// empties: for every recorded tap whose mana is still unspent it removes
// that mana and untaps the source, which is the same game state as never
// having tapped it. Only taps with no other effect are recorded (life,
// stack, hand, library and restricted mana unchanged; no mana consumed),
// so undoing one can never undo anything but the mana itself.

var speculativeTapFlagKeys = [7]string{
	"spec_float_W", "spec_float_U", "spec_float_B", "spec_float_R",
	"spec_float_G", "spec_float_C", "spec_float_Any",
}

func poolBuckets(p *ColoredManaPool) [7]int {
	return [7]int{p.W, p.U, p.B, p.R, p.G, p.C, p.Any}
}

func clearSpeculativeTap(p *Permanent) {
	if p == nil || p.Flags == nil {
		return
	}
	for _, k := range speculativeTapFlagKeys {
		delete(p.Flags, k)
	}
}

func hasSpeculativeTap(p *Permanent) bool {
	if p == nil || p.Flags == nil {
		return false
	}
	for _, k := range speculativeTapFlagKeys {
		if p.Flags[k] > 0 {
			return true
		}
	}
	return false
}

// SpeculativeManaTap runs tap (a mana-ability resolution for permanent p,
// which seat controls) and, when it was a pure mana tap, records what it
// added so ReleaseSpeculativeMana can undo it if the mana goes unspent.
// Returns tap's result.
func SpeculativeManaTap(gs *GameState, seat *Seat, p *Permanent, tap func() bool) bool {
	if gs == nil || seat == nil || p == nil {
		return tap()
	}
	pool := EnsureTypedPool(seat)
	before := poolBuckets(pool)
	restricted := len(pool.Restricted)
	life, hand, lib := seat.Life, len(seat.Hand), len(seat.Library)
	stack := len(gs.Stack)
	gs.speculativeTapDepth++
	ok := tap()
	gs.speculativeTapDepth--
	clearSpeculativeTap(p)
	recorded := false
	// #1280 — a painful land tap defers its life/damage while speculative
	// (chargeLandTapPain). If this tap is not recorded as undoable, the
	// mana is committed: charge it now.
	defer func() {
		if !recorded {
			settlePendingTapPain(gs, seat, p, true)
		}
	}()
	if !ok || !p.Tapped || p.Controller != seat.Idx {
		return ok
	}
	pool = EnsureTypedPool(seat)
	if len(pool.Restricted) != restricted || seat.Life != life ||
		len(seat.Hand) != hand || len(seat.Library) != lib || len(gs.Stack) != stack {
		return ok
	}
	after := poolBuckets(pool)
	var delta [7]int
	added := 0
	for i := range after {
		delta[i] = after[i] - before[i]
		if delta[i] < 0 {
			return ok
		}
		added += delta[i]
	}
	if added == 0 || !onSeatBattlefield(seat, p) {
		return ok
	}
	if p.Flags == nil {
		p.Flags = map[string]int{}
	}
	for i, n := range delta {
		if n > 0 {
			p.Flags[speculativeTapFlagKeys[i]] = n
		}
	}
	recorded = true
	return ok
}

func onSeatBattlefield(seat *Seat, p *Permanent) bool {
	for _, q := range seat.Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

// ReleaseSpeculativeMana untaps every recorded speculative mana source
// whose mana is still unspent in its controller's pool, removing that
// mana, and forgets every record. Called as a step or phase ends, just
// before the pool empties (CR 106.4).
func ReleaseSpeculativeMana(gs *GameState) {
	if gs == nil {
		return
	}
	for _, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		for i := len(seat.Battlefield) - 1; i >= 0; i-- {
			// Settling pain can remove permanents (a land-tap damage
			// rider can kill creatures), shrinking the slice mid-walk.
			if i >= len(seat.Battlefield) {
				i = len(seat.Battlefield)
				continue
			}
			p := seat.Battlefield[i]
			if !hasSpeculativeTap(p) {
				continue
			}
			var want [7]int
			released := 0
			for k, key := range speculativeTapFlagKeys {
				want[k] = p.Flags[key]
				released += want[k]
			}
			clearSpeculativeTap(p)
			if !p.Tapped || p.Controller != seat.Idx || seat.Mana == nil {
				settlePendingTapPain(gs, seat, p, true)
				continue
			}
			pool := seat.Mana
			have := poolBuckets(pool)
			covered := true
			for k := range want {
				if have[k] < want[k] {
					covered = false
					break
				}
			}
			if !covered {
				// The mana was spent: the deferred pain is due.
				settlePendingTapPain(gs, seat, p, true)
				continue
			}
			settlePendingTapPain(gs, seat, p, false)
			pool.W -= want[0]
			pool.U -= want[1]
			pool.B -= want[2]
			pool.R -= want[3]
			pool.G -= want[4]
			pool.C -= want[5]
			pool.Any -= want[6]
			seat.ManaPool = pool.Total()
			p.Tapped = false
			name := ""
			if p.Card != nil {
				name = p.Card.DisplayName()
			}
			gs.LogEvent(Event{
				Kind:   "unspent_mana_untapped",
				Seat:   seat.Idx,
				Source: name,
				Amount: released,
				Details: map[string]interface{}{
					"reason": "speculative float released before the pool empties",
				},
			})
		}
	}
}
