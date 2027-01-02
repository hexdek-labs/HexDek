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
	// Filter taps first: undoing one refunds the mana that paid it, which
	// is what lets the paying land's own record untap it below.
	releaseFilterTaps(gs)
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

// Filter-land floats (tape r15 g1401 Shadowblood Ridge, g1405 Mossfire
// Valley). A filter tap ("{B/R}, {T}: Add {B}{B}, {B}{R}, or {R}{R}")
// consumes floating mana, so it is never a pure tap and SpeculativeManaTap
// cannot record it. When the pilot floated its mana base in upkeep and
// spent nothing, the release untapped the land that paid the filter cost
// only if its own colour happened to be among the filter's output, and the
// filter land always stayed tapped: the player lost two lands' worth of
// mana every turn. TapFilterLand now records what it paid and added;
// while both outputs are still unspent, the release removes them, refunds
// the payment and untaps the filter land (the state before the filter
// tap), and the paying land's speculative record then releases as usual.

const flagFilterPaid = "spec_filter_paid"

var filterPaidCodes = map[string]int{"W": 1, "U": 2, "B": 3, "R": 4, "G": 5, "C": 6, "any": 7}

func recordFilterTap(land *Permanent, paid string, added []string) {
	code, ok := filterPaidCodes[paid]
	if land == nil || !ok || len(added) == 0 {
		return
	}
	if land.Flags == nil {
		land.Flags = map[string]int{}
	}
	land.Flags[flagFilterPaid] = code
	for _, c := range added {
		if slot := letterToColorSlot(c); slot >= 0 && slot < 6 {
			land.Flags["spec_filter_out_"+speculativeTapFlagKeys[slot][len("spec_float_"):]]++
		}
	}
}

func clearFilterTap(p *Permanent) (paid int, out [6]int) {
	if p == nil || p.Flags == nil {
		return 0, out
	}
	paid = p.Flags[flagFilterPaid]
	delete(p.Flags, flagFilterPaid)
	for i := 0; i < 6; i++ {
		k := "spec_filter_out_" + speculativeTapFlagKeys[i][len("spec_float_"):]
		out[i] = p.Flags[k]
		delete(p.Flags, k)
	}
	return paid, out
}

func releaseFilterTaps(gs *GameState) {
	for _, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		for _, p := range seat.Battlefield {
			if p == nil || p.Flags == nil || p.Flags[flagFilterPaid] == 0 {
				continue
			}
			paid, out := clearFilterTap(p)
			if !p.Tapped || p.Controller != seat.Idx || seat.Mana == nil {
				continue
			}
			pool := seat.Mana
			have := poolBuckets(pool)
			covered := true
			for k := 0; k < 6; k++ {
				if have[k] < out[k] {
					covered = false
				}
			}
			if !covered {
				continue // the filtered mana was spent
			}
			pool.W -= out[0]
			pool.U -= out[1]
			pool.B -= out[2]
			pool.R -= out[3]
			pool.G -= out[4]
			pool.C -= out[5]
			switch paid {
			case 1:
				pool.W++
			case 2:
				pool.U++
			case 3:
				pool.B++
			case 4:
				pool.R++
			case 5:
				pool.G++
			case 6:
				pool.C++
			case 7:
				pool.Any++
			}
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
				Amount: 2,
				Details: map[string]interface{}{
					"reason": "unspent filter-land float released before the pool empties",
				},
			})
		}
	}
}

// HasSpeculativeTap: p is tapped only for a speculative float, which is
// undone (p untaps) if the mana goes unspent.
func HasSpeculativeTap(p *Permanent) bool { return hasSpeculativeTap(p) }
