package gameengine

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine/counters"
	"github.com/hexdek/hexdek/internal/judge"
)

// Phase 6 — State-based actions (CR §704).
//
// Per the 2026-02-27 comp-rules file (`data/rules/MagicCompRules-20260819.txt`)
// §704.3: "Whenever a player would get priority (see rule 117, 'Timing and
// Priority'), the game first performs all applicable state-based actions as
// a single event (see rule 704.3), then repeats this process until no state-
// based actions are performed."
//
// The 2026-02-27 file lists sub-letters §704.5a–§704.5aa (skipping l/o per
// the note in the preamble at line 7). Commander-variant SBAs live at
// §704.6c (21-commander-damage loss) and §704.6d (commander return from
// graveyard/exile).
//
// Ordering: CR §704.3 specifies SBAs happen simultaneously within a pass;
// we call helpers sequentially and re-loop until a pass reports no change.
// Cap of 40 passes matches the Python reference.
//
// Each helper returns true iff it mutated state. StateBasedActions (the
// entry point) returns true iff ANY helper reported a mutation.

// StateBasedActions runs every applicable §704.5 / §704.6 state-based action
// in a loop until no further changes occur (CR §704.3), capped at 40 passes
// as a safety net against malformed card interactions.
//
// Returns true iff at least one SBA fired during the call. Caller (Phase 5
// priority pump) is expected to invoke this whenever a player would get
// priority.
func StateBasedActions(gs *GameState) bool {
	if gs == nil {
		return false
	}
	if gs.Flags != nil && gs.Flags["ended"] == 1 {
		return false
	}
	// Triggered abilities group grants give (granted_group_activated.go).
	refreshGrantedTriggers(gs)
	// Stack trace: log SBA check for CR audit.
	GlobalStackTrace.Log("sba_check", "", -1, len(gs.Stack), "checking_sbas")
	const maxPasses = 40 // CR §704.3 safety cap (matches Python).
	anyChange := false
	passes := 0
	for passes < maxPasses {
		passes++
		changed := false
		// CR 704.3: one check's state-based actions are a single event.
		beginLeaveGroup(gs)

		// Theros God creature-toggle (CR 711.2): re-evaluate each god's
		// devotion-gated creature-ness BEFORE the death/zone SBAs so a god
		// that just stopped being a creature (devotion dropped) isn't treated
		// as one this pass, and one that just became a creature is. Runs first
		// because it mutates Card.Types, which the §704.5f-i checks read.
		if RefreshDevotionCreatureToggles(gs) {
			changed = true
		}

		// Player-loss SBAs (§704.5a–§704.5c).
		if sba704_5a(gs) {
			changed = true
		}
		if sba704_5b(gs) {
			changed = true
		}
		if sba704_5c(gs) {
			changed = true
		}

		// Zone-existence / copy SBAs (§704.5d–§704.5e).
		if sba704_5d(gs) {
			changed = true
		}
		if sba704_5e(gs) {
			changed = true
		}

		// Counter DB Phase 3 — pair-removal (§704.5q) MUST run before the
		// §704.5f / §704.5g death SBAs within a pass so that a creature
		// stacked with N +1/+1 and N -1/-1 cancels cleanly instead of
		// momentarily reading as toughness ≤ 0 (CR §704.3 simultaneity is
		// preserved by the outer 40-pass loop, but ordering within a pass
		// makes the canonical "counters cancel, creature survives" outcome
		// visible in a single pass — and matches the spec ordering at
		// docs/counter-db-implementation-plan-r60.md §6).
		if sba704_5q(gs) {
			changed = true
		}

		// Creature / planeswalker death SBAs (§704.5f–§704.5i).
		if applyCreatureDeathSBAs(gs) {
			changed = true
		}
		// Per CR §704.3 every SBA that mutates state in this pass must
		// keep the outer "repeat until quiescent" loop alive. The
		// `// stub — ...` comments below were authored when these
		// helpers really were no-ops; the helpers were later wired to
		// real implementations (sba704_5h deathtouch tracking, sba704_5t
		// dungeon-completion, sba704_5x battle-protector assignment,
		// sba704_5y siege protector reset, sba704_5aa start-your-engines
		// speed init) but the call sites still dropped their bool
		// returns, so a pass in which ONLY one of these helpers mutated
		// state would terminate the SBA loop early — missing cascading
		// SBAs that depend on the post-mutation state (e.g. a deathtouch
		// kill freeing up a same-name legendary, an aura falling off the
		// destroyed creature, a Saga sacrificing because its chapter
		// ability finally left the stack). Capture the result of every
		// helper so the loop matches CR §704.3 semantics.
		if sba704_5i(gs) {
			changed = true
		}

		// Duplicate / supertype SBAs (§704.5j–§704.5k).
		if sba704_5j(gs) {
			changed = true
		}
		if sba704_5k(gs) {
			changed = true
		}

		// CR §702.103e — bestow falloff. A bestow permanent whose enchanted
		// creature has left the battlefield stops being an Aura and becomes
		// a creature (it stays on the battlefield, unattached). This MUST
		// run before the §704.5m Aura SBA: otherwise the bestow permanent —
		// which still reads as an Aura via the layer-4 type effect with a
		// now-illegal (gone) attachment — would be put into the graveyard
		// by §704.5m instead of surviving as a creature. Before r63 this was
		// never wired into the SBA loop, so every bestow aura died with its
		// host.
		if CheckBestowFalloffs(gs) {
			changed = true
		}

		// Attachment SBAs (§704.5m–§704.5p).
		if sba704_5m(gs) {
			changed = true
		}
		if sba704_5n(gs) {
			changed = true
		}
		if sba704_5p(gs) {
			changed = true
		}

		// Counter SBAs (§704.5r). §704.5q is hoisted above §704.5f — see
		// the comment block before sba704_5f's first call site.
		if sba704_5r(gs) {
			changed = true
		}

		// Saga / Dungeon / Battle / Role / Speed (§704.5s–§704.5aa).
		if sba704_5s(gs) {
			changed = true
		}
		if sba704_5t(gs) {
			changed = true
		}
		sba704_5u(gs) // genuine stub — space sculptor / sector designation not modeled, always returns false.
		if sba704_5v(gs) {
			changed = true
		}
		if sba704_5w(gs) {
			changed = true
		}
		if sba704_5x(gs) {
			changed = true
		}
		if sba704_5y(gs) {
			changed = true
		}
		if sba704_5z(gs) {
			changed = true
		}
		if sba704_5aa(gs) {
			changed = true
		}

		// Variant-specific SBAs (§704.6). Commander clauses are gated on
		// gs.CommanderFormat; non-commander games short-circuit at helper
		// entry.
		if sba704_6c(gs) {
			changed = true
		}
		if sba704_6d(gs) {
			changed = true
		}

		endLeaveGroup(gs)
		if !changed {
			break
		}
		anyChange = true
	}

	if passes >= maxPasses {
		LogLoopGuardFired(gs, "sba_max_passes", map[string]interface{}{"passes": passes})
		gs.LogEvent(Event{
			Kind:   "sba_cap_hit",
			Seat:   -1,
			Target: -1,
			Details: map[string]interface{}{
				"rule":   "704.3",
				"reason": "exceeded_max_passes",
				"passes": passes,
			},
		})
		// CR §104.4b: if the game detects a loop that no player can
		// break, the game is a draw. When SBAs loop at the cap, it
		// indicates a mandatory loop (e.g. Worldgorger Dragon + Animate
		// Dead with no other targets). Flag the game as a draw.
		gs.LogEvent(Event{
			Kind:   "infinite_loop_draw",
			Seat:   -1,
			Target: -1,
			Details: map[string]interface{}{
				"rule":   "104.4b",
				"reason": "mandatory_loop_detected_via_sba_cap",
				"passes": passes,
			},
		})
		if gs.Flags == nil {
			gs.Flags = map[string]int{}
		}
		gs.Flags["game_draw"] = 1
		gs.Flags["ended"] = 1
		// r60 loki stress / seed 1337 game 465: previously, the cap path
		// only set ended/game_draw flags and returned. The very next
		// StateBasedActions call short-circuited on the ended flag (see
		// line 41), but CheckEnd's `len(alive) > 1` gate still reported
		// "game continues" because no seats were marked Lost — so the
		// turn loop kept calling TakeTurn with SBAs permanently muted.
		// Combat damage subsequently took a seat to life=0 with no SBA
		// pass to set Lost, surfacing as "SBACompleteness — SBA 704.5a
		// missed" until the maxTurns cap.
		//
		// CR §104.4b: a mandatory loop with no break declares the game
		// a draw for every player still in it. Mark every non-Lost seat
		// as Lost with a distinct reason — that drains LivingSeats to 0
		// so CheckEnd returns true on the next call (simultaneous-elim
		// draw branch), and invariant scans see no alive-at-life-≤-0
		// seats since all are Lost.
		for _, s := range gs.Seats {
			if s == nil || s.Lost {
				continue
			}
			markSeatLost(s, "mandatory loop draw (CR 104.4b via SBA cap)", &judge.LossReason{Category: judge.LossCategoryLoopDraw, Rule: "104.4b"})
			gs.LogEvent(Event{
				Kind:   "seat_lost",
				Seat:   s.Idx,
				Target: -1,
				Details: map[string]interface{}{
					"rule":   "104.4b",
					"reason": "mandatory_loop_draw",
				},
			})
		}
	}
	if anyChange {
		gs.LogEvent(Event{
			Kind:   "sba_cycle_complete",
			Seat:   -1,
			Target: -1,
			Details: map[string]interface{}{
				"passes": passes,
			},
		})
	}
	// Sync legacy ManaPool with typed pool. Many code paths deduct from
	// ManaPool directly (seat.ManaPool -= cost) without updating the typed
	// pool. Reconcile: if ManaPool < Mana.Total(), drain the difference
	// from the typed pool's generic/any buckets.
	for _, s := range gs.Seats {
		if s == nil || s.Mana == nil {
			continue
		}
		typed := s.Mana.Total()
		if s.ManaPool < typed {
			deficit := typed - s.ManaPool
			// Drain from any → colorless → colors
			for deficit > 0 && s.Mana.Any > 0 {
				s.Mana.Any--
				deficit--
			}
			for deficit > 0 && s.Mana.C > 0 {
				s.Mana.C--
				deficit--
			}
			for deficit > 0 && s.Mana.R > 0 {
				s.Mana.R--
				deficit--
			}
			for deficit > 0 && s.Mana.G > 0 {
				s.Mana.G--
				deficit--
			}
			for deficit > 0 && s.Mana.B > 0 {
				s.Mana.B--
				deficit--
			}
			for deficit > 0 && s.Mana.U > 0 {
				s.Mana.U--
				deficit--
			}
			for deficit > 0 && s.Mana.W > 0 {
				s.Mana.W--
				deficit--
			}
		} else if s.ManaPool > typed {
			// ManaPool was added to directly — sync typed to match
			s.ManaPool = typed
		}
	}

	// "When ~ has no <kind> counters on it, ..." state triggers (CR 603.8;
	// state_trigger_no_counters.go), checked with the state-based actions.
	checkNoCountersStateTriggers(gs)

	// r63 seat-outcome self-checker: consistency snapshot after the
	// loss sweeps settle (nil-safe no-op when the checker is off).
	gs.SeatOutcome.CheckConsistency(gs, "sba")
	return anyChange
}

// -----------------------------------------------------------------------------
// §704.5a — life ≤ 0 → loss.
// -----------------------------------------------------------------------------

// sba704_5a: "If a player has 0 or less life, that player loses the game."
// (CR §704.5a, rules file line 5453.)
//
// CR §704.3 mandates the SBA be re-evaluated every priority pass until no
// change. The previous implementation gated on `!SBA704_5a_emitted`, which
// short-circuited the check forever once the emitted flag was set — even
// when Lost was somehow still false. The flag is now used for log-spam
// suppression only; the dying gate is `!s.Lost` so the check always fires
// while the player remains alive at <=0 life. The flag resets when life
// rises back above 0 so a fresh drop produces a fresh loss_prevented entry.
func sba704_5a(gs *GameState) bool {
	changed := false
	for _, s := range gs.Seats {
		if s == nil || s.Lost {
			continue
		}
		// Reset the spam-suppression flag once life is positive again so a
		// future drop emits a new loss_prevented audit entry.
		if s.Life > 0 {
			if s.SBA704_5a_emitted {
				s.SBA704_5a_emitted = false
			}
			continue
		}
		// §614: would_lose_game — Platinum Angel etc. cancel.
		if FireLoseGameEvent(gs, s.Idx) {
			if !s.SBA704_5a_emitted {
				gs.LogEvent(Event{
					Kind:   "loss_prevented",
					Seat:   s.Idx,
					Target: -1,
					Amount: s.Life,
					Details: map[string]interface{}{
						"rule":   "704.5a",
						"reason": "would_lose_game_replaced",
					},
				})
				s.SBA704_5a_emitted = true
			}
			continue
		}
		s.SBA704_5a_emitted = true
		gs.LogEvent(Event{
			Kind:   "sba_704_5a",
			Seat:   s.Idx,
			Target: -1,
			Amount: s.Life,
			Details: map[string]interface{}{
				"rule":   "704.5a",
				"reason": "life_total_zero_or_less",
			},
		})
		markSeatLost(s, "life total 0 or less (CR 704.5a)", &judge.LossReason{Category: judge.LossCategoryLife, Rule: "704.5a"})
		changed = true
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.5b — drew from empty library → loss.
// -----------------------------------------------------------------------------

// sba704_5b: "If a player attempted to draw a card from a library with no
// cards in it since the last time state-based actions were checked, that
// player loses the game." (CR §704.5b, rules file line 5455.)
func sba704_5b(gs *GameState) bool {
	changed := false
	for _, s := range gs.Seats {
		if s == nil || !s.AttemptedEmptyDraw {
			continue
		}
		gs.LogEvent(Event{
			Kind:   "sba_704_5b",
			Seat:   s.Idx,
			Target: -1,
			Details: map[string]interface{}{
				"rule":   "704.5b",
				"reason": "draw_from_empty_library",
			},
		})
		if !s.Lost {
			markSeatLost(s, "drew from empty library (CR 704.5b)", &judge.LossReason{Category: judge.LossCategoryEmptyLibrary, Rule: "704.5b"})
		}
		s.AttemptedEmptyDraw = false
		changed = true
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.5c — 10+ poison counters → loss.
// -----------------------------------------------------------------------------

// sba704_5c: "If a player has ten or more poison counters, that player loses
// the game." (CR §704.5c, rules file line 5457.)
func sba704_5c(gs *GameState) bool {
	changed := false
	for _, s := range gs.Seats {
		if s == nil || s.Lost {
			continue
		}
		if s.PoisonCounters >= 10 {
			markSeatLost(s, "ten or more poison counters (CR 704.5c)", &judge.LossReason{Category: judge.LossCategoryPoison, Rule: "704.5c"})
			gs.LogEvent(Event{
				Kind:   "sba_704_5c",
				Seat:   s.Idx,
				Target: -1,
				Amount: s.PoisonCounters,
				Details: map[string]interface{}{
					"rule":   "704.5c",
					"reason": "poison_counters",
				},
			})
			changed = true
		}
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.5d — token in non-battlefield zone → ceases to exist.
// -----------------------------------------------------------------------------

// sba704_5d: "If a token is in a zone other than the battlefield, it ceases
// to exist." (CR §704.5d, rules file line 5459.)
//
// Tokens are identified via the "token" entry in Card.Types (the resolver's
// CreateToken handler tags them at spawn).
func sba704_5d(gs *GameState) bool {
	changed := false
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, zoneName := range []string{"hand", "graveyard", "exile", "library"} {
			var zone *[]*Card
			switch zoneName {
			case "hand":
				zone = &s.Hand
			case "graveyard":
				zone = &s.Graveyard
			case "exile":
				zone = &s.Exile
			case "library":
				zone = &s.Library
			}
			// r178 — find the first token before compacting anything.
			//
			// This is the r176 shape, applied to 5e's sibling. The commit
			// below was ALREADY gated on `removed > 0`, so nothing
			// observable was wrong -- but the per-element writes were not
			// gated: `kept := (*zone)[:0]` followed by an append for every
			// surviving card rewrote the whole slice over itself even when
			// no token was present, and those are pointer stores into a
			// heap-backed slice, so each takes a GC write barrier.
			//
			// 5d sweeps hand, graveyard, exile and library for all four
			// seats on every state-based-action pass, and the libraries
			// dominate -- a production profile put ~370 non-battlefield
			// cards per pass against ~28 permanents, 84-95% of them
			// library. Tokens in a hidden zone are rare, so the no-token
			// case is the one that runs constantly.
			//
			// The scan is read-only and takes no barriers. Past it, at
			// least one token exists, so `removed >= 1` is guaranteed and
			// the commit no longer needs its guard.
			src := *zone
			first := -1
			for i, c := range src {
				if cardIsToken(c) {
					first = i
					break
				}
			}
			if first < 0 {
				continue
			}

			removed := 0
			kept := src[:first] // the clean prefix is already in place
			for _, c := range src[first:] {
				if cardIsToken(c) {
					// §704.5d — the token ceases to exist. Cease its
					// InstanceID so the Phase 4 census doesn't flag the
					// ID as "minted-but-disappeared". This covers both
					// TK-provenance tokens (the normal mint path) AND
					// OG-provenance token-typed cards that may exist in
					// libraries / hands when the chaos corpus seeds
					// Scryfall token entries as deck cards.
					if c != nil && c.InstanceID != "" {
						MarkInstanceIDCeased(gs, c.InstanceID)
					}
					removed++
					continue
				}
				kept = append(kept, c)
			}
			*zone = kept
			changed = true
			gs.LogEvent(Event{
				Kind:   "sba_704_5d",
				Seat:   s.Idx,
				Target: -1,
				Amount: removed,
				Details: map[string]interface{}{
					"rule":   "704.5d",
					"reason": "token_in_nonbattlefield_zone",
					"zone":   zoneName,
				},
			})
		}
	}
	return changed
}

// cardIsToken mirrors the Permanent.IsToken check at the Card level (used
// for zone sweeps that see loose Card entries, not Permanents).
func cardIsToken(c *Card) bool {
	if c == nil {
		return false
	}
	for _, t := range c.Types {
		if t == "token" {
			return true
		}
	}
	return false
}

// -----------------------------------------------------------------------------
// §704.5e — spell/card copies outside legal zones → cease to exist.
// -----------------------------------------------------------------------------

// sba704_5e: "If a copy of a spell is in a zone other than the stack, it
// ceases to exist. If a copy of a card is in any zone other than the stack
// or the battlefield, it ceases to exist." (CR §704.5e, rules file line 5461.)
//
// Copies are flagged via Card.IsCopy (set by resolveCopySpell, storm copies,
// cascade copies, etc.). This SBA sweeps hand, graveyard, exile, and library
// for copy-flagged cards and removes them — they were never real cards in any
// deck, so zone conservation doesn't apply.
func sba704_5e(gs *GameState) bool {
	changed := false
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		// Sweep hand.
		if n := removeCopiesFromZone(gs, &s.Hand); n > 0 {
			gs.LogEvent(Event{
				Kind: "sba_704_5e", Seat: s.Idx,
				Amount: n,
				Details: map[string]interface{}{
					"zone": "hand", "rule": "704.5e",
				},
			})
			changed = true
		}
		// Sweep graveyard.
		if n := removeCopiesFromZone(gs, &s.Graveyard); n > 0 {
			gs.LogEvent(Event{
				Kind: "sba_704_5e", Seat: s.Idx,
				Amount: n,
				Details: map[string]interface{}{
					"zone": "graveyard", "rule": "704.5e",
				},
			})
			changed = true
		}
		// Sweep exile.
		if n := removeCopiesFromZone(gs, &s.Exile); n > 0 {
			gs.LogEvent(Event{
				Kind: "sba_704_5e", Seat: s.Idx,
				Amount: n,
				Details: map[string]interface{}{
					"zone": "exile", "rule": "704.5e",
				},
			})
			changed = true
		}
		// Sweep library.
		if n := removeCopiesFromZone(gs, &s.Library); n > 0 {
			gs.LogEvent(Event{
				Kind: "sba_704_5e", Seat: s.Idx,
				Amount: n,
				Details: map[string]interface{}{
					"zone": "library", "rule": "704.5e",
				},
			})
			changed = true
		}
	}
	return changed
}

// removeCopiesFromZone removes all Card entries with IsCopy==true from the
// given zone slice in-place. Returns the count removed. Used by sba704_5e.
// Per §707.10, copies cease to exist when removed — we cease their
// InstanceIDs so the Phase 4 census doesn't flag the IDs as
// "minted-but-disappeared".
func removeCopiesFromZone(gs *GameState, zone *[]*Card) int {
	if zone == nil || len(*zone) == 0 {
		return 0
	}
	// r176 — find the first copy before compacting anything.
	//
	// What stood here rebuilt the slice unconditionally: `kept :=
	// (*zone)[:0]` followed by `kept = append(kept, c)` for every card,
	// then `*zone = kept`. On a zone with no copies in it -- which is
	// nearly always -- that writes every element back over itself and
	// reassigns the slice header for no change at all.
	//
	// It is not free. These are pointer stores into a heap-backed slice,
	// so each one takes a GC write barrier. sba704_5e sweeps hand,
	// graveyard, exile and library for all four seats on every
	// state-based-action pass, and the libraries dominate: a production
	// profile put ~1,480 such stores per call and 43% of this function's
	// time in runtime.gcWriteBarrier.
	//
	// THE SIBLING WAS ALREADY FIXED AND THIS ONE WAS MISSED. sba704_5d
	// performs the same compaction for tokens and gates its commit on
	// `if removed > 0`. Nobody came back to 5e.
	//
	// The scan below is read-only, so it takes no barriers, and the
	// common case now does zero writes and leaves the slice header
	// alone. When a copy IS present the prefix is walked twice, which is
	// the trade: copies in a hidden zone are rare, the no-copy case is
	// the one that runs constantly.
	src := *zone
	first := -1
	for i, c := range src {
		if c != nil && c.IsCopy {
			first = i
			break
		}
	}
	if first < 0 {
		return 0
	}

	removed := 0
	kept := src[:first] // the clean prefix is already in place
	for _, c := range src[first:] {
		if c != nil && c.IsCopy {
			if c.InstanceID != "" {
				MarkInstanceIDCeased(gs, c.InstanceID)
			}
			removed++
			continue
		}
		kept = append(kept, c)
	}
	*zone = kept
	return removed
}

// Creature-death SBAs are selected from the same battlefield before any
// creature leaves. Changes caused by those deaths are checked on the next pass.
type creatureDeathRules uint8

const (
	zeroToughness creatureDeathRules = 1 << iota
	lethalDamage
	deathtouchDamage
)

func applyCreatureDeathSBAs(gs *GameState) bool {
	return applyCreatureDeathRules(gs, zeroToughness|lethalDamage|deathtouchDamage)
}

func sba704_5f(gs *GameState) bool { return applyCreatureDeathRules(gs, zeroToughness) }
func sba704_5g(gs *GameState) bool { return applyCreatureDeathRules(gs, lethalDamage) }
func sba704_5h(gs *GameState) bool { return applyCreatureDeathRules(gs, deathtouchDamage) }

func applyCreatureDeathRules(gs *GameState, rules creatureDeathRules) bool {
	type death struct {
		perm   *Permanent
		reason string
		rule   string
	}
	var victims []death
	for _, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		for _, perm := range seat.Battlefield {
			if perm == nil || perm.PhasedOut || !gs.IsCreatureOf(perm) {
				continue
			}
			toughness := gs.ToughnessOf(perm)
			deathtouched := perm.Flags["deathtouch_damaged"] > 0
			if rules&deathtouchDamage != 0 && deathtouched {
				delete(perm.Flags, "deathtouch_damaged")
			}
			if rules&zeroToughness != 0 && toughness <= 0 {
				victims = append(victims, death{perm, "toughness_zero_or_less", "704.5f"})
				continue
			}
			if toughness <= 0 || perm.MarkedDamage <= 0 {
				continue
			}
			lethal := rules&lethalDamage != 0 && perm.MarkedDamage >= toughness
			touched := rules&deathtouchDamage != 0 && deathtouched
			if (!lethal && !touched) || isIndestructible(gs, perm) {
				continue
			}
			if lethal {
				victims = append(victims, death{perm, "lethal_damage", "704.5g"})
			} else {
				victims = append(victims, death{perm, "deathtouch_damage", "704.5h"})
			}
		}
	}
	if len(victims) == 0 {
		return false
	}
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	beginLeaveGroup(gs)
	defer endLeaveGroup(gs)
	for _, victim := range victims {
		destroyPermSBA(gs, victim.perm, victim.reason, victim.rule)
	}
	return true
}

// -----------------------------------------------------------------------------
// §704.5i — planeswalker 0 loyalty → graveyard.
// -----------------------------------------------------------------------------

// sba704_5i: "If a planeswalker has loyalty 0, it's put into its owner's
// graveyard." (CR §704.5i, rules file line 5469.)
//
// Note: Python's implementation lazy-initializes a missing "loyalty" key
// (ETB init safety net). We replicate: a planeswalker with NO "loyalty"
// counter key is assumed to not-yet-initialized and is skipped this pass.
// A key with value ≤ 0 dies.
func sba704_5i(gs *GameState) bool {
	// CR 120.3c: damage dealt to a planeswalker removes loyalty counters.
	changed := sbaPlaneswalkerDamage(gs)
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range snapshotBattlefield(s) {
			if p.PhasedOut {
				continue
			}
			// §613.3 layer-aware — a permanent that is a planeswalker by
			// a continuous type-add (or has lost the type) is bucketed by
			// its current type, matching the engine's other §704.5 SBAs.
			if !gs.HasTypeOf(p, "planeswalker") {
				continue
			}
			if p.Counters == nil {
				continue
			}
			v, has := p.Counters["loyalty"]
			if !has {
				continue // ETB init pending; don't destroy.
			}
			if v <= 0 {
				destroyPermSBA(gs, p, "zero_loyalty", "704.5i")
				changed = true
			}
		}
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.5j — Legend Rule. Keeper = earliest timestamp (Python policy).
// -----------------------------------------------------------------------------

// sba704_5j: "If two or more legendary permanents with the same name are
// controlled by the same player, that player chooses one of them, and the
// rest are put into their owners' graveyards." (CR §704.5j, rules file line
// 5471.) Keeper policy: earliest timestamp (first-cast stays), per Python
// reference _sba_704_5j.
func sba704_5j(gs *GameState) bool {
	changed := false
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		// The Master, Multiplied: "The 'legend rule' doesn't apply to
		// creature tokens you control." If the controller has The
		// Master on the battlefield, drop their creature tokens from
		// the legend-rule grouping pass entirely.
		masterActive := false
		for _, p := range s.Battlefield {
			if p == nil || p.Card == nil {
				continue
			}
			if p.Card.DisplayName() == "The Master, Multiplied" {
				masterActive = true
				break
			}
		}
		groups := map[string][]*Permanent{}
		for _, p := range s.Battlefield {
			if p.PhasedOut {
				continue
			}
			// r60 layer-aware legend rule: read the effective supertype
			// via gs.HasSupertypeOf rather than the printed
			// p.IsLegendary. legendary is a §205.4b supertype, so the
			// query reads Characteristics.Supertypes (post-partition).
			// HasSupertypeOf catches layer-induced legendary cases
			// (Layer 1 copy effects copying a legendary's printed
			// characteristics onto a non-legendary host, hypothetical
			// future Layer 4 supertype-add effects) that the printed
			// p.IsLegendary misses. Also brings sba704_5j in line with
			// sba704_5f / 5g / 5n / checkSBACompleteness, which already
			// use layer-aware predicates.
			if !gs.HasSupertypeOf(p, "legendary") {
				continue
			}
			if masterActive && p.IsToken() && gs.IsCreatureOf(p) {
				continue
			}
			// CR §704.5j keys on the permanent's NAME — its effective name,
			// not its printed one. Read the layer-aware name (§707.2 copy
			// effects set Characteristics.Name) so it stays consistent with
			// the layer-aware HasSupertypeOf legendary check above. A
			// TEMPORARY copy of a legend (Cytoshape / Mirrorweave —
			// CopyPermanentLayered with a non-permanent duration leaves
			// p.Card untouched) is legendary with the copied name in the
			// layer system but kept its OLD printed name, so the prior
			// DisplayName grouping mis-bucketed it and the rule never fired.
			name := GetEffectiveCharacteristics(gs, p).Name
			if name == "" {
				name = p.Card.DisplayName()
			}
			groups[name] = append(groups[name], p)
		}
		for name, perms := range groups {
			if len(perms) < 2 {
				continue
			}
			// Keeper = earliest timestamp; destroy the rest.
			keeper := perms[0]
			for _, q := range perms[1:] {
				if q.Timestamp < keeper.Timestamp {
					keeper = q
				}
			}
			destroyedCount := 0
			for _, q := range perms {
				if q == keeper {
					continue
				}
				destroyPermSBA(gs, q, "legend_rule", "704.5j")
				destroyedCount++
			}
			if destroyedCount > 0 {
				changed = true
				gs.LogEvent(Event{
					Kind:   "sba_704_5j_keep",
					Seat:   s.Idx,
					Target: -1,
					Source: name,
					Amount: destroyedCount,
					Details: map[string]interface{}{
						"rule":             "704.5j",
						"keeper_timestamp": keeper.Timestamp,
						"destroyed_count":  destroyedCount,
						"card":             name,
					},
				})
			}
		}
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.5k — World Rule. Keeper = newest timestamp (Python policy).
// -----------------------------------------------------------------------------

// sba704_5k: "If two or more permanents have the supertype world, all except
// the one that has had the world supertype for the shortest amount of time
// are put into their owners' graveyards. In the event of a tie for the
// shortest amount of time, all are put into their owners' graveyards."
// (CR §704.5k, rules file line 5473.)
//
// Keeper policy: highest timestamp = shortest time as world (the Phase-3
// engine does not track gain-type effects, so ETB timestamp stands in for
// "time as world"). Mirrors Python reference _sba_704_5k.
func sba704_5k(gs *GameState) bool {
	var worlds []*Permanent
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p.PhasedOut {
				continue
			}
			if p.IsWorld() {
				worlds = append(worlds, p)
			}
		}
	}
	if len(worlds) < 2 {
		return false
	}
	newest := worlds[0].Timestamp
	newestCount := 0
	for _, w := range worlds {
		if w.Timestamp > newest {
			newest = w.Timestamp
		}
	}
	for _, w := range worlds {
		if w.Timestamp == newest {
			newestCount++
		}
	}
	changed := false
	if newestCount > 1 {
		// Ambiguous newest — all worlds die.
		for _, p := range worlds {
			destroyPermSBA(gs, p, "world_rule_tie", "704.5k")
			changed = true
		}
	} else {
		for _, p := range worlds {
			if p.Timestamp != newest {
				destroyPermSBA(gs, p, "world_rule", "704.5k")
				changed = true
			}
		}
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.5m — Aura attached illegally → graveyard.
// -----------------------------------------------------------------------------

// sba704_5m: "If an Aura is attached to an illegal object or player, or is
// not attached to an object or player, that Aura is put into its owner's
// graveyard." (CR §704.5m, rules file line 5475.)
//
// Two paths:
//  1. Gate-based (legacy): Auras with Flags["aura_expects_attach"]==1 that
//     have nil AttachedTo or whose AttachedTo left the battlefield.
//  2. Orphan detection: any Aura whose AttachedTo was non-nil but the target
//     permanent is no longer on the battlefield (attachment broken by removal).
//
// Auras that were never attached (no flag, nil AttachedTo) are still skipped
// to avoid wiping Auras before the resolver's attach path runs.
func sba704_5m(gs *GameState) bool {
	changed := false
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range snapshotBattlefield(s) {
			// §613.3 layer-aware aura check (see sba704_5n).
			if !gs.HasTypeOf(p, "aura") {
				continue
			}
			if p.PhasedOut {
				continue
			}
			if isPlayerAura(p.Card) {
				if _, ok := EnchantedPlayer(gs, p); ok {
					continue
				}
				destroyPermSBA(gs, p, "aura_illegal_attach", "704.5m")
				changed = true
				continue
			}
			// An Aura on the battlefield with no legal attachment is illegal.
			// §704.5m applies whether the Aura was explicitly wired or not.
			if p.AttachedTo == nil || !permanentOnBattlefield(gs, p.AttachedTo) {
				destroyPermSBA(gs, p, "aura_illegal_attach", "704.5m")
				changed = true
				continue
			}
			// R38: enchant-restriction check — verify the aura's
			// "Enchant <type>" clause still matches the target's current
			// types. Detached type-changing effects (target lost the
			// relevant subtype) make the aura illegal per CR §303.4f.
			if !auraTargetMatchesEnchantClause(gs, p, p.AttachedTo) {
				destroyPermSBA(gs, p, "aura_enchant_clause_violated", "704.5m")
				changed = true
			}
		}
	}
	return changed
}

// auraTargetMatchesEnchantClause returns true iff `target` currently
// satisfies `aura`'s "Enchant <kind>" clause. Unknown aura (no parseable
// enchant clause) returns true — the engine treats absent restriction as
// "any attachment was legal at attach time, leave it alone." This keeps
// behavior conservative: we only fire §704.5m when we can prove the
// restriction is violated.
//
// Recognised kinds (single-word noun after "enchant "):
//
//	creature, artifact, enchantment, land, planeswalker, battle,
//	permanent, player
//
// Restrictions with multi-word qualifiers ("enchant nonblack creature")
// are still treated as the bare noun match — complex AST-side
// restriction checks remain a future pass. The narrow "you control" /
// "an opponent controls" qualifier is handled here because control
// changes are a frequent CR §303.4f trigger (Mind Control / Threaten /
// Sower of Temptation stealing the enchanted creature) and the SBA
// gap was silently keeping illegal-controller auras attached.
func auraTargetMatchesEnchantClause(gs *GameState, aura, target *Permanent) bool {
	if aura == nil || aura.Card == nil || target == nil || target.Card == nil {
		return true
	}
	kinds := parseEnchantKinds(aura.Card)
	if len(kinds) == 0 {
		return true
	}
	if !slices.Contains(kinds, "player") && !slices.Contains(kinds, "permanent") {
		// Type-restriction check — §613.3 layer-aware. "Enchant creature"
		// must read the target's CURRENT type: an aura stays legal on a
		// permanent animated into the enchanted type, and falls off (per
		// §303.4f) when a continuous effect strips it. gs == nil falls
		// back to the printed type so the helper stays usable bare. A
		// multi-type clause ("enchant creature, land, or planeswalker":
		// Imprisoned in the Moon) is legal on any listed type (tape r11
		// g1001: the enchanted Servo became a land and the Aura was put
		// into the graveyard for not enchanting a creature).
		typeOK := false
		for _, kind := range kinds {
			if gs != nil {
				typeOK = gs.HasTypeOf(target, kind)
			} else {
				for _, t := range target.Card.Types {
					if strings.EqualFold(t, kind) {
						typeOK = true
						break
					}
				}
			}
			if typeOK {
				break
			}
		}
		if !typeOK {
			return false
		}
	}
	// "Enchant creature with another Aura attached to it" (Daybreak
	// Coronet): some other Aura must be attached to the target.
	if strings.Contains(enchantClauseText(aura.Card), " with another aura attached") && gs != nil {
		other := false
		for _, s := range gs.Seats {
			if s == nil {
				continue
			}
			for _, q := range s.Battlefield {
				if q != nil && q != aura && q.AttachedTo == target && q.Card != nil && cardHasType(q.Card, "aura") {
					other = true
				}
			}
		}
		if !other {
			return false
		}
	}
	// Controller-restriction check (CR §303.4c / §303.4f). Auras with
	// "enchant ... you control" or "enchant ... an opponent controls"
	// become illegally attached when control of the enchanted permanent
	// changes; §704.5m then sends them to their owner's graveyard.
	switch parseEnchantControllerClause(aura.Card) {
	case "you_control":
		if target.Controller != aura.Controller {
			return false
		}
	case "opponent_controls":
		if target.Controller == aura.Controller {
			return false
		}
	}
	return true
}

// parseEnchantControllerClause looks at the oracle text of an Aura card
// and returns "you_control" if the enchant restriction includes "you
// control", "opponent_controls" if it includes "an opponent controls" /
// "opponent controls", or "" if no controller qualifier is present.
//
// The scan is scoped to the first 100 characters AFTER the "enchant "
// clause boundary so unrelated later text ("when enchanted creature
// dies, you control") doesn't false-positive.
func parseEnchantControllerClause(card *Card) string {
	rest := enchantClauseText(card)
	if rest == "" {
		return ""
	}
	if strings.Contains(rest, "an opponent controls") || strings.Contains(rest, "opponent controls") {
		return "opponent_controls"
	}
	if strings.Contains(rest, "you control") {
		return "you_control"
	}
	return ""
}

// enchantClauseText returns the Aura's enchant clause, lowercased
// ("enchant creature you control"). The parsed enchant Keyword is
// authoritative: OracleTextLower joins every ability's text with spaces
// (no newlines or periods), so a scan of it ran past the enchant line —
// Sheltered by Ghosts ("Enchant creature you control" + "exile target
// nonland permanent an opponent controls") read as "an opponent controls"
// and was put on an opponent's creature (#1321). The text scan, cut at a
// clause boundary, remains the fallback.
func enchantClauseText(card *Card) string {
	if card == nil {
		return ""
	}
	if card.AST != nil {
		for _, ab := range card.AST.Abilities {
			if kw, ok := ab.(*gameast.Keyword); ok {
				n := strings.ToLower(strings.TrimSpace(kw.Name))
				if strings.HasPrefix(n, "enchant ") {
					return n
				}
			}
		}
	}
	text := OracleTextLower(card)
	idx := strings.Index(text, "enchant ")
	if idx < 0 {
		return ""
	}
	rest := text[idx:]
	// Stop the scan at the next clause boundary — newline or period —
	// so unrelated body text doesn't bleed into the enchant-clause match.
	if i := strings.IndexAny(rest, "\n."); i > 0 {
		rest = rest[:i]
	}
	return rest
}

// parseEnchantKind reads the lowercased oracle text and extracts the noun
// that follows the first "enchant " phrase. Returns "" when no enchant
// clause is found.
func parseEnchantKind(card *Card) string {
	if kinds := parseEnchantKinds(card); len(kinds) > 0 {
		return kinds[0]
	}
	return ""
}

// parseEnchantKinds returns every object type the Aura's enchant clause
// names, in order: "enchant creature, land, or planeswalker" gives
// [creature land planeswalker]. The Aura may legally enchant any of them.
func parseEnchantKinds(card *Card) []string {
	rest := strings.TrimPrefix(enchantClauseText(card), "enchant ")
	if rest == "" {
		return nil
	}
	known := map[string]bool{
		"creature": true, "artifact": true, "enchantment": true,
		"land": true, "planeswalker": true, "battle": true,
		"permanent": true, "player": true,
	}
	var kinds []string
	for _, word := range strings.Fields(rest) {
		w := strings.TrimRight(word, ".,);:")
		if !known[w] && len(w) > 1 && w[len(w)-1] == 's' && known[w[:len(w)-1]] {
			w = w[:len(w)-1]
		}
		if known[w] {
			if !slices.Contains(kinds, w) {
				kinds = append(kinds, w)
			}
			continue
		}
		// The type list ends at the first word that is neither a type
		// nor a list joiner ("enchant creature you control", or the
		// next ability's text when the clause came from the text scan).
		if len(kinds) > 0 && w != "or" && w != "and" && w != "" {
			break
		}
	}
	return kinds
}

// -----------------------------------------------------------------------------
// §704.5n — Equipment / Fortification illegally attached → unattach.
// -----------------------------------------------------------------------------

// sba704_5n: "If an Equipment or Fortification is attached to an illegal
// permanent or to a player, it becomes unattached from that permanent or
// player. It remains on the battlefield." (CR §704.5n, rules file line 5477.)
func sba704_5n(gs *GameState) bool {
	changed := false
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p.PhasedOut {
				continue // §702.26
			}
			// §613.3 layer-aware: read CURRENT (layer-applied) types, not
			// printed ones. An artifact animated into a creature (Ensoul
			// Artifact / March of the Machines) IS a legal host; a
			// creature whose type is stripped (Song of the Dryads) is NOT.
			// The printed-type reads got both wrong (the proven engine-
			// side gap, r63) — mirrors the r60 sba704_5f swap.
			if !(gs.HasTypeOf(p, "equipment") || gs.HasTypeOf(p, "fortification")) {
				continue
			}
			if p.AttachedTo == nil {
				continue
			}
			tgt := p.AttachedTo
			reason := ""
			if !permanentOnBattlefield(gs, tgt) {
				reason = "equipment_target_gone"
			} else if tgt == p {
				// CR 301.5c — an Equipment can't equip itself (#1385: a
				// Reconfigure creature-Equipment attached to itself).
				reason = "equipment_attached_to_itself"
			} else if gs.HasTypeOf(p, "equipment") && !gs.IsCreatureOf(tgt) {
				// §301.5 — Equipment attaches to creatures.
				reason = "equipment_non_creature"
			} else if gs.HasTypeOf(p, "fortification") && !gs.HasTypeOf(tgt, "land") {
				// §301.5a — Fortification attaches to lands.
				reason = "fortification_non_land"
			}
			if reason == "" {
				continue
			}
			p.AttachedTo = nil
			changed = true
			gs.LogEvent(Event{
				Kind:   "sba_704_5n",
				Seat:   p.Controller,
				Target: -1,
				Source: p.Card.DisplayName(),
				Details: map[string]interface{}{
					"rule":   "704.5n",
					"reason": reason,
					"card":   p.Card.DisplayName(),
				},
			})
		}
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.5p — creature/battle/other attached → unattach (stays on battlefield).
// -----------------------------------------------------------------------------

// sba704_5p: "If a battle or creature is attached to an object or player, it
// becomes unattached and remains on the battlefield. Similarly, if any
// nonbattle, noncreature permanent that's neither an Aura, an Equipment,
// nor a Fortification is attached to an object or player, it becomes
// unattached and remains on the battlefield." (CR §704.5p, rules file line
// 5479.)
func sba704_5p(gs *GameState) bool {
	changed := false
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p.PhasedOut {
				continue // §702.26
			}
			if p.AttachedTo == nil {
				continue
			}
			// Auras, Equipment, and Fortifications legitimately attach.
			// §613.3 layer-aware — a permanent whose attacher type was
			// granted/stripped by a continuous effect is bucketed by its
			// CURRENT type (so an enchantment animated off its Aura-ness
			// while attached unattaches; a layer-granted Aura stays).
			if gs.HasTypeOf(p, "aura") || gs.HasTypeOf(p, "equipment") || gs.HasTypeOf(p, "fortification") {
				continue
			}
			p.AttachedTo = nil
			changed = true
			gs.LogEvent(Event{
				Kind:   "sba_704_5p",
				Seat:   p.Controller,
				Target: -1,
				Source: p.Card.DisplayName(),
				Details: map[string]interface{}{
					"rule":   "704.5p",
					"reason": "non_attachable_was_attached",
					"card":   p.Card.DisplayName(),
				},
			})
		}
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.5q — +1/+1 and -1/-1 counters annihilate 1-for-1.
// -----------------------------------------------------------------------------

// sba704_5q: "If a permanent has both a +1/+1 counter and a -1/-1 counter on
// it, N +1/+1 and N -1/-1 counters are removed from it, where N is the
// smaller of the number of +1/+1 and -1/-1 counters on it." (CR §704.5q,
// rules file line 5481.)
//
// Counter DB Phase 3: drives the CounterStacks path through
// counters.PairRemoveSBA and dual-writes against the legacy Counters map
// so existing callers that touch p.Counters["+1/+1"] / p.Counters["-1/-1"]
// directly (AddCounter, per_card handlers predating the Counter DB
// migration) keep observing post-cancellation state. Whichever side has
// the larger pair count wins the log amount; both representations are
// fully drained.
func sba704_5q(gs *GameState) bool {
	changed := false
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.PhasedOut {
				continue // §702.26
			}

			// Counter DB Phase 3 — CounterStacks path.
			stackN, stackFired := counters.PairRemoveSBA(p.AsCounterTarget())

			// Legacy Counters map path. Required while per_card handlers
			// still write through AddCounter (which doesn't sync to
			// CounterStacks).
			var legacyN int
			legacyFired := false
			if p.Counters != nil {
				plus := p.Counters["+1/+1"]
				minus := p.Counters["-1/-1"]
				if plus > 0 && minus > 0 {
					legacyN = plus
					if minus < legacyN {
						legacyN = minus
					}
					p.Counters["+1/+1"] = plus - legacyN
					p.Counters["-1/-1"] = minus - legacyN
					if p.Counters["+1/+1"] == 0 {
						delete(p.Counters, "+1/+1")
					}
					if p.Counters["-1/-1"] == 0 {
						delete(p.Counters, "-1/-1")
					}
					legacyFired = true
				}
			}

			if !stackFired && !legacyFired {
				continue
			}
			changed = true
			n := legacyN
			if stackN > n {
				n = stackN
			}
			gs.LogEvent(Event{
				Kind:   "sba_704_5q",
				Seat:   p.Controller,
				Target: -1,
				Source: p.Card.DisplayName(),
				Amount: n,
				Details: map[string]interface{}{
					"rule":          "704.5q",
					"card":          p.Card.DisplayName(),
					"removed_plus":  n,
					"removed_minus": n,
					"stack_removed": stackN,
					"map_removed":   legacyN,
				},
			})
		}
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.5r — "can't have more than N counters of X" → trim excess.
// -----------------------------------------------------------------------------

// sba704_5r: "If a permanent with an ability that says it can't have more
// than N counters of a certain kind on it has more than N counters of that
// kind on it, all but N of those counters are removed from it."
// (CR §704.5r, rules file line 5483.)
func sba704_5r(gs *GameState) bool {
	changed := false
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p.PhasedOut {
				continue // §702.26
			}
			if p.Counters == nil || p.Card == nil || p.Card.AST == nil {
				continue
			}
			for _, ab := range p.Card.AST.Abilities {
				st, ok := ab.(*gameast.Static)
				if !ok || st.Raw == "" {
					continue
				}
				maxN, counterKind := parseCounterLimit(st.Raw)
				if maxN < 0 {
					continue
				}
				current := p.Counters[counterKind]
				if current > maxN {
					excess := current - maxN
					p.Counters[counterKind] = maxN
					if maxN == 0 {
						delete(p.Counters, counterKind)
					}
					changed = true
					gs.LogEvent(Event{
						Kind:   "sba_704_5r",
						Seat:   p.Controller,
						Target: -1,
						Source: p.Card.DisplayName(),
						Amount: excess,
						Details: map[string]interface{}{
							"rule":         "704.5r",
							"card":         p.Card.DisplayName(),
							"counter_kind": counterKind,
							"max":          maxN,
							"removed":      excess,
						},
					})
				}
			}
		}
	}
	return changed
}

var counterLimitWords = map[string]int{
	"one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
	"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
	"eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15,
}

// counterLimitNeedle is the only phrase parseCounterLimit can ever match.
// It must stay lowercase ASCII (containsSubstrFold's precondition).
const counterLimitNeedle = "can't have more than "

// containsSubstrFold reports whether needle occurs in haystack under exactly
// the same case folding strings.ToLower applies, WITHOUT allocating a lowered
// copy of haystack.
//
// Precondition: needle must be lowercase ASCII.
//
// Equivalence argument (r172): strings.ToLower is a one-to-one rune map --
// it applies unicode.ToLower to each rune (its ASCII fast path is the same
// map restricted to A-Z), never a multi-rune special case. So
// strings.Index(strings.ToLower(h), n) >= 0 iff there is a rune offset i in h
// such that the runes of h from i onward lower, one for one, to the runes of
// n. That is exactly what this scan tests. Invalid UTF-8 decodes to
// RuneError in both paths and RuneError lowers to itself (non-ASCII), so it
// can never match an ASCII needle byte under either implementation.
//
// Note the length guard is sound even though lowering can SHRINK the byte
// length (U+212A KELVIN SIGN is 3 bytes, 'k' is 1): runes(h) <= len(h), and
// since needle is ASCII runes(n) == len(n), so len(h) < len(n) implies
// runes(h) < runes(n) and no match is possible.
//
// NB: the package already has an unrelated containsFold([]string, string) in
// layers.go, hence the distinct name.
func containsSubstrFold(haystack, needle string) bool {
	if len(needle) == 0 {
		return true
	}
	if len(haystack) < len(needle) {
		return false
	}
	// n0 / n0u are the two ASCII bytes that can begin a match. A non-ASCII
	// lead byte is handled by the slow arm below (only U+212A and U+0130
	// lower to ASCII at all -- see TestR172_OnlyKelvinAndDotlessILowerToASCII
	// -- but the arm is written generically so the claim is not load-bearing).
	n0 := needle[0]
	n0u := n0
	if 'a' <= n0 && n0 <= 'z' {
		n0u = n0 - ('a' - 'A')
	}
	for i := 0; i < len(haystack); i++ {
		c := haystack[i]
		if c != n0 && c != n0u {
			if c < utf8.RuneSelf {
				continue // overwhelmingly the common path: one compare, next byte
			}
			// Non-ASCII lead byte (or a UTF-8 continuation byte, which
			// decodes to RuneError and so never matches).
			r, _ := utf8.DecodeRuneInString(haystack[i:])
			lr := unicode.ToLower(r)
			if lr >= utf8.RuneSelf || byte(lr) != n0 {
				continue
			}
		}
		if matchSubstrFoldAt(haystack, i, needle) {
			return true
		}
	}
	return false
}

// lowerASCIIAt lowers the rune starting at haystack[i] and returns it as a
// byte plus that rune's encoded width. A rune whose lowercase form is not
// ASCII returns 0xFF, a byte no lowercase-ASCII needle can contain.
func lowerASCIIAt(haystack string, i int) (lc byte, size int) {
	c := haystack[i]
	if c < utf8.RuneSelf {
		if 'A' <= c && c <= 'Z' {
			return c + ('a' - 'A'), 1
		}
		return c, 1
	}
	r, sz := utf8.DecodeRuneInString(haystack[i:])
	lr := unicode.ToLower(r)
	if lr < utf8.RuneSelf {
		return byte(lr), sz
	}
	return 0xFF, sz
}

// matchSubstrFoldAt reports whether the runes of haystack starting at byte
// offset i lower, one for one, to the bytes of needle.
func matchSubstrFoldAt(haystack string, i int, needle string) bool {
	for k := 0; k < len(needle); {
		if i >= len(haystack) {
			return false
		}
		lc, size := lowerASCIIAt(haystack, i)
		if lc != needle[k] {
			return false
		}
		i += size
		k++
	}
	return true
}

func parseCounterLimit(raw string) (maxN int, counterKind string) {
	// r172 perf: st.Raw is re-scanned on every SBA pass but almost never
	// matches. Skip the strings.ToLower allocation unless it can match.
	if !containsSubstrFold(raw, counterLimitNeedle) {
		return -1, ""
	}
	lower := strings.ToLower(raw)
	idx := strings.Index(lower, counterLimitNeedle)
	if idx < 0 {
		return -1, ""
	}
	rest := lower[idx+len(counterLimitNeedle):]
	parts := strings.Fields(rest)
	if len(parts) < 2 {
		return -1, ""
	}
	n, ok := counterLimitWords[parts[0]]
	if !ok {
		n64, err := strconv.Atoi(parts[0])
		if err != nil {
			return -1, ""
		}
		n = n64
	}
	kind := parts[1]
	if strings.HasSuffix(kind, "counters") || strings.HasSuffix(kind, "counter") {
		return -1, ""
	}
	return n, kind
}

// -----------------------------------------------------------------------------
// §704.5s — Saga with lore counters ≥ final chapter → sacrifice.
// -----------------------------------------------------------------------------

// sba704_5s: "If the number of lore counters on a Saga permanent with one
// or more chapter abilities is greater than or equal to its final chapter
// number and it isn't the source of a chapter ability that has triggered
// but not yet left the stack, that Saga's controller sacrifices it."
// (CR §704.5s, rules file line 5485.)
//
// Scope: we use Permanent.Counters["saga_final_chapter"] as the per-card
// final-chapter value (Phase 7 Saga ETB hook will set this; Python mines
// the oracle text). Without a final-chapter record, we skip. This
// preserves correctness: Sagas without chapter tracking simply don't fire.
func sba704_5s(gs *GameState) bool {
	changed := false
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range snapshotBattlefield(s) {
			if !p.IsSaga() {
				continue
			}
			if p.PhasedOut {
				continue // §702.26
			}
			if p.Counters == nil {
				continue
			}
			final, has := p.Counters["saga_final_chapter"]
			if !has || final <= 0 {
				// A Saga that didn't enter through the ETB path (put onto
				// the battlefield by a setup or an effect that skipped it)
				// still has a final chapter number: the greatest chapter
				// among its chapter abilities (CR 714.2d).
				final = sagaChapterNumberFromAST(p.Card.AST)
				if final <= 0 {
					continue
				}
			}
			lore := p.Counters["lore"]
			if lore < final {
				continue
			}
			// 714.4 applies to a Saga "with one or more chapter abilities":
			// one that has lost its abilities (Urza's Saga under Blood Moon,
			// a Humility'd Saga) stays.
			if ch := GetEffectiveCharacteristics(gs, p); ch != nil && ch.LostAllAbilities || landAbilityStrippedByMoon(gs, p) {
				continue
			}
			// R38: CR §704.5s clause "isn't the source of a chapter ability
			// that has triggered but not yet left the stack."
			if isSourceOfStackAbility(gs, p) {
				continue
			}
			sacrificePermSBA(gs, p, "saga_final_chapter", "704.5s",
				map[string]interface{}{
					"lore":          lore,
					"final_chapter": final,
				})
			changed = true
		}
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.5t — dungeon venture bottom → remove from game.
// -----------------------------------------------------------------------------

// sba704_5t: "If a player's venture marker is on the bottommost room of a
// dungeon card, and that dungeon card isn't the source of a room ability
// that has triggered but not yet left the stack, the dungeon card's owner
// removes it from the game." (CR §704.5t, rules file line 5487.)
//
// STUB — dungeons aren't in the 4-deck tournament cardpool. Mirrors Python
// stub (_sba_704_5t).
func sba704_5t(gs *GameState) bool {
	// §704.5t: "If a player has completed a dungeon and that dungeon is
	// the source of a room ability that has triggered but not yet left
	// the stack, that dungeon can't leave the command zone. Otherwise,
	// if a player has completed a dungeon, that dungeon is removed from
	// the game."
	//
	// MVP: check each seat for a "dungeon_completed" flag (set directly or
	// inferred from dungeon_level reaching the final room). Standard
	// dungeons: Dungeon of the Mad Mage (7 rooms), Lost Mine of
	// Phandelver (4 rooms), Tomb of Annihilation (4 rooms). Default to
	// 4 rooms when no dungeon_name is specified.
	if gs == nil {
		return false
	}
	changed := false
	for _, seat := range gs.Seats {
		if seat == nil || seat.Flags == nil {
			continue
		}
		// Infer completion from dungeon_level if not explicitly flagged.
		if seat.Flags["dungeon_completed"] == 0 && seat.Flags["dungeon_level"] > 0 {
			maxRooms := 4 // default (Lost Mine / Tomb)
			switch seat.Flags["dungeon_name"] {
			case 1: // Dungeon of the Mad Mage — encoded as 1
				maxRooms = 7
			}
			if seat.Flags["dungeon_level"] >= maxRooms {
				seat.Flags["dungeon_completed"] = 1
			}
		}
		// §704.5t — when a dungeon is completed, the dungeon CARD leaves the
		// command zone. But "dungeon_completed" is ALSO the persistent
		// "this player has completed a dungeon" marker that Ravenloft
		// Adventurer / Acererak etc. read, and VentureIntoDungeon increments
		// it per completion — so it must NOT be deleted here. Log each new
		// completion exactly once (watermark), and clear only the CURRENT
		// dungeon's position flags (the card leaving the command zone).
		// Pre-r63 this deleted dungeon_completed, so completing a dungeon
		// didn't durably register and "if you've completed a dungeon" gates
		// silently read false on the next SBA pass.
		if seat.Flags["dungeon_completed"] > seat.Flags["dungeon_completed_logged"] {
			gs.LogEvent(Event{
				Kind: "dungeon_completed",
				Seat: seat.Idx,
				Details: map[string]interface{}{
					"rule":          "704.5t",
					"dungeon_level": seat.Flags["dungeon_level"],
				},
			})
			seat.Flags["dungeon_completed_logged"] = seat.Flags["dungeon_completed"]
			delete(seat.Flags, "dungeon_level")
			delete(seat.Flags, "dungeon_name")
			changed = true
		}
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.5u — space sculptor sector designation.
// -----------------------------------------------------------------------------

// sba704_5u: "If a permanent with space sculptor and any creatures without
// a sector designation are on the battlefield, each player who controls one
// or more of those creatures and doesn't control a permanent with space
// sculptor chooses a sector designation for each of those creatures they
// control. Then, each other player who controls one or more of those
// creatures chooses a sector designation for each of those creatures they
// control." (CR §704.5u, rules file line 5489.)
//
// STUB — Space Sculptor (Unfinity keyword) is not in scope for the 4-deck
// tournament. Mirrors Python stub (_sba_704_5u).
func sba704_5u(gs *GameState) bool {
	// TODO: implement if Unfinity cards land in a future expansion.
	_ = gs
	return false
}

// -----------------------------------------------------------------------------
// §704.5v / §704.5w — battle with 0 defense → graveyard.
// -----------------------------------------------------------------------------

// permIsSiege reports whether a battle carries the Siege battle type. The
// runtime Card has no Subtypes field, so battle types live in Card.Types
// alongside the card types (r119).
func permIsSiege(p *Permanent) bool {
	if p == nil || p.Card == nil {
		return false
	}
	for _, t := range p.Card.Types {
		if strings.EqualFold(t, "siege") {
			return true
		}
	}
	return false
}

// battleDefenseZero reports whether a non-phased-out battle is at defense 0.
func battleDefenseZero(p *Permanent) bool {
	if !p.IsBattle() || p.PhasedOut {
		return false // §702.26
	}
	if p.Counters == nil {
		return true
	}
	return p.Counters["defense"] <= 0
}

// sba704_5v: "If a Siege battle has defense 0 and it isn't the source of an
// ability that has triggered but not yet left the stack, it's put into its
// owner's graveyard." (CR §704.5v, rules file line 5547.)
//
// r120 — this used to be ONE function covering every battle, quoting a
// single rule that no longer exists. The CR split defense-0 into Siege
// (§704.5v, which keeps the triggered-ability clause) and non-Siege
// (§704.5w, which has NO such clause), and that split is what pushed every
// later subrule letter up by one. Merging them was not harmless: a
// non-Siege battle at defense 0 that is the source of a triggered ability
// still on the stack was kept on the battlefield, where the CR puts it into
// the graveyard immediately.
func sba704_5v(gs *GameState) bool {
	changed := false
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range snapshotBattlefield(s) {
			if !battleDefenseZero(p) || !permIsSiege(p) {
				continue
			}
			// R38: CR §704.5v clause "isn't the source of an ability that
			// has triggered but not yet left the stack." Siege only.
			if isSourceOfStackAbility(gs, p) {
				continue
			}
			destroyPermSBA(gs, p, "battle_defense_zero", "704.5v")
			changed = true
		}
	}
	return changed
}

// sba704_5w: "If a non-Siege battle has defense 0, it's put into its owner's
// graveyard." (CR §704.5w, rules file line 5549.)
//
// Note the absence of the triggered-ability clause — that is the whole
// difference from §704.5v and the reason the CR separated them. Reachable:
// the corpus holds two non-Siege battles, Occupation of Kulrath and
// Occupation of Llanowar, both Battle — Control Point.
func sba704_5w(gs *GameState) bool {
	changed := false
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range snapshotBattlefield(s) {
			if !battleDefenseZero(p) || permIsSiege(p) {
				continue
			}
			destroyPermSBA(gs, p, "battle_defense_zero", "704.5w")
			changed = true
		}
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.5x — battle without protector.
// -----------------------------------------------------------------------------

// sba704_5x: "If a battle has no player in the game designated as its
// protector and no attacking creatures are currently attacking that battle,
// that battle's controller chooses an appropriate player to be its
// protector based on its battle type. If no player can be chosen this way,
// the battle is put into its owner's graveyard." (CR §704.5x, rules file
// line 5493.)
//
// STUB — battle protectors aren't modeled yet. Mirrors Python stub
// (_sba_704_5w).
func sba704_5x(gs *GameState) bool {
	if gs == nil {
		return false
	}
	changed := false
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range snapshotBattlefield(s) {
			if !p.IsBattle() {
				continue
			}
			if p.Flags == nil {
				p.Flags = map[string]int{}
			}
			protector := p.Flags["protector_seat"]
			hasProtector := p.Flags["has_protector"] > 0

			if hasProtector {
				// Verify the protector is still in the game.
				protSeat := protector
				if protSeat >= 0 && protSeat < len(gs.Seats) {
					ps := gs.Seats[protSeat]
					if ps != nil && !ps.Lost {
						continue // protector is alive, nothing to do
					}
				}
				// Protector left the game — reassign.
				p.Flags["has_protector"] = 0
			}

			// No protector — assign the first living opponent of the
			// battle's controller.
			assigned := false
			for _, opp := range gs.Opponents(p.Controller) {
				if opp < 0 || opp >= len(gs.Seats) {
					continue
				}
				oppSeat := gs.Seats[opp]
				if oppSeat == nil || oppSeat.Lost {
					continue
				}
				p.Flags["protector_seat"] = opp
				p.Flags["has_protector"] = 1
				gs.LogEvent(Event{
					Kind:   "battle_protector_assigned",
					Seat:   p.Controller,
					Target: opp,
					Source: p.Card.DisplayName(),
					Details: map[string]interface{}{
						"rule": "704.5x",
					},
				})
				assigned = true
				changed = true
				break
			}
			if !assigned {
				// No opponent can be chosen — sacrifice the battle.
				destroyPermSBA(gs, p, "battle_no_protector", "704.5x")
				changed = true
			}
		}
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.5y — siege controller = protector reset.
// -----------------------------------------------------------------------------

// sba704_5y: "If a Siege's controller is also its designated protector,
// that player chooses an opponent to become its protector. If no player
// can be chosen this way, the battle is put into its owner's graveyard."
// (CR §704.5y, rules file line 5495.)
//
// STUB — Siege subtype + protector state not modeled. Mirrors Python stub
// (_sba_704_5x).
func sba704_5y(gs *GameState) bool {
	if gs == nil {
		return false
	}
	changed := false
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range snapshotBattlefield(s) {
			if !p.IsBattle() || p.Card == nil {
				continue
			}
			// Check if this is a Siege (battle type).
			if !permIsSiege(p) {
				continue
			}
			if p.Flags == nil {
				continue
			}
			if p.Flags["has_protector"] == 0 {
				continue
			}
			// §704.5y: if the Siege's controller is also its protector,
			// reassign protector to an opponent.
			if p.Flags["protector_seat"] != p.Controller {
				continue
			}
			reassigned := false
			for _, opp := range gs.Opponents(p.Controller) {
				if opp < 0 || opp >= len(gs.Seats) {
					continue
				}
				oppSeat := gs.Seats[opp]
				if oppSeat == nil || oppSeat.Lost {
					continue
				}
				if opp == p.Controller {
					continue
				}
				p.Flags["protector_seat"] = opp
				gs.LogEvent(Event{
					Kind:   "siege_protector_reset",
					Seat:   p.Controller,
					Target: opp,
					Source: p.Card.DisplayName(),
					Details: map[string]interface{}{
						"rule": "704.5y",
					},
				})
				reassigned = true
				changed = true
				break
			}
			if !reassigned {
				// No opponent available — sacrifice the siege.
				destroyPermSBA(gs, p, "siege_no_valid_protector", "704.5y")
				changed = true
			}
		}
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.5z — Role uniqueness (keep newest timestamp per controller).
// -----------------------------------------------------------------------------

// sba704_5z: "If a permanent has more than one Role controlled by the same
// player attached to it, each of those Roles except the one with the most
// recent timestamp is put into its owner's graveyard."
// (CR §704.5z, rules file line 5497.)
func sba704_5z(gs *GameState) bool {
	changed := false

	// r112 — PERFORMANCE, semantics unchanged. This used to rescan every
	// seat's entire battlefield once per permanent to find that permanent's
	// Roles: O(n^2) in board size, paid on every SBA pass, and paid in full
	// even in the overwhelmingly common case of a game containing no Roles
	// at all.
	//
	// Measured: StateBasedActions was ~O(n^1.8) in board size, and a CPU
	// profile at n=1280 put 85% of all SBA time in this function with 80%
	// of total in the Permanent.hasType call behind IsRole. r111 had just
	// shown the pathological grinder games are not longer in turns (+24%)
	// but ~24x more expensive PER TURN, which is what sent me here.
	//
	// Index the Roles once instead, in the same seat/battlefield order the
	// old nested scan visited them, so grouping and destruction order — and
	// therefore the event log — are unchanged.
	rolesByHolder := map[*Permanent][]*Permanent{}
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, r := range s.Battlefield {
			if r == nil || r.AttachedTo == nil || !r.IsRole() {
				continue
			}
			rolesByHolder[r.AttachedTo] = append(rolesByHolder[r.AttachedTo], r)
		}
	}
	if len(rolesByHolder) == 0 {
		return false
	}

	// destroyPermSBA mutates battlefields while we iterate, and a Role can
	// in principle be attached to another Role, so a holder visited later
	// could carry an entry this pass already destroyed. The index is built
	// once, so guard explicitly rather than relying on a rescan.
	destroyed := map[*Permanent]bool{}

	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, holder := range s.Battlefield {
			attached := rolesByHolder[holder]
			if len(attached) < 2 {
				continue
			}
			// Roles attached to holder, grouped by controller.
			rolesByCtrl := map[int][]*Permanent{}
			for _, r := range attached {
				if destroyed[r] {
					continue
				}
				rolesByCtrl[r.Controller] = append(rolesByCtrl[r.Controller], r)
			}
			for _, roles := range rolesByCtrl {
				if len(roles) < 2 {
					continue
				}
				// Keep newest (highest timestamp); destroy rest.
				newest := roles[0]
				for _, r := range roles[1:] {
					if r.Timestamp > newest.Timestamp {
						newest = r
					}
				}
				for _, r := range roles {
					if r == newest {
						continue
					}
					destroyPermSBA(gs, r, "role_uniqueness", "704.5z")
					destroyed[r] = true
					changed = true
				}
			}
		}
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.5aa — Start Your Engines speed initialization.
// -----------------------------------------------------------------------------

// sba704_5aa: "If a player controls a permanent with start your engines! and
// that player has no speed, that player's speed becomes 1."
// (CR §704.5aa, rules file line 5499.)
//
// STUB — Speed mechanic not modeled. Mirrors Python stub (_sba_704_5z).
func sba704_5aa(gs *GameState) bool {
	if gs == nil {
		return false
	}
	// §704.5aa: "If a player controls a permanent with start your engines!
	// and that player has no speed, that player's speed becomes 1."
	//
	// MVP: check gs.Flags["start_your_engines"] or scan for any permanent
	// with the "start your engines" keyword. If found and the controlling
	// player's seat lacks speed, set speed to 1.
	changed := false
	for _, s := range gs.Seats {
		if s == nil || s.Lost {
			continue
		}
		hasStartEngines := false
		for _, p := range s.Battlefield {
			if p == nil || p.Card == nil {
				continue
			}
			for _, t := range p.Card.Types {
				if t == "start_your_engines" || t == "Start Your Engines" {
					hasStartEngines = true
					break
				}
			}
			// Also check permanent-level flags.
			if p.Flags != nil && p.Flags["start_your_engines"] > 0 {
				hasStartEngines = true
			}
			// The parsed keyword (#1275): real cards carry it in the AST,
			// never in Types.
			if CardHasKeyword(p.Card, "start your engines!") || CardHasKeyword(p.Card, "start your engines") {
				hasStartEngines = true
			}
			if hasStartEngines {
				break
			}
		}
		if !hasStartEngines {
			continue
		}
		if s.Speed == 0 {
			s.Speed = 1
			gs.LogEvent(Event{
				Kind: "speed_initialized",
				Seat: s.Idx,
				Details: map[string]interface{}{
					"rule":  "704.5aa",
					"speed": 1,
				},
			})
			changed = true
		}
	}
	// Also check game-global flag for start_your_engines.
	if gs.Flags != nil && gs.Flags["start_your_engines"] > 0 {
		for _, s := range gs.Seats {
			if s == nil || s.Lost {
				continue
			}
			if s.Flags == nil {
				s.Flags = map[string]int{}
			}
			if s.Flags["speed"] == 0 {
				s.Flags["speed"] = 1
				gs.LogEvent(Event{
					Kind: "speed_initialized",
					Seat: s.Idx,
					Details: map[string]interface{}{
						"rule":  "704.5aa",
						"speed": 1,
					},
				})
				changed = true
			}
		}
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.6c — 21+ commander damage → loss.
// -----------------------------------------------------------------------------

// sba704_6c: "In a Commander game, a player who's been dealt 21 or more
// combat damage by the same commander over the course of the game loses
// the game." (CR §704.6c, rules file line 5507; §903.10a.)
//
// Relies on Phase 4's combat damage handler to maintain
// Seat.CommanderDamage[dealer_seat][commander_name]. This helper walks
// the nested map and checks the 21-threshold per (dealer, name) bucket.
//
// Partner support: Seat.CommanderDamage is keyed by
// (dealerSeat, commanderName) so Kraum+Tymna each accrue independently.
// A pilot dealt 15 by Kraum AND 15 by Tymna has NOT lost — no single
// bucket crossed 21.
func sba704_6c(gs *GameState) bool {
	if !gs.CommanderFormat {
		return false
	}
	changed := false
	for _, s := range gs.Seats {
		if s == nil || s.Lost {
			continue
		}
		for dealer, byName := range s.CommanderDamage {
			for name, dmg := range byName {
				if dmg >= 21 {
					markSeatLost(s, "21+ commander damage from "+name+" (CR 704.6c)", &judge.LossReason{Category: judge.LossCategoryCommanderDamage, Rule: "704.6c", SourceCard: name})
					gs.LogEvent(Event{
						Kind:   "sba_704_6c",
						Seat:   s.Idx,
						Target: -1,
						Source: name,
						Amount: dmg,
						Details: map[string]interface{}{
							"rule":         "704.6c+903.10a",
							"commander":    name,
							"dealer_seat":  dealer,
							"total_damage": dmg,
						},
					})
					changed = true
					break
				}
			}
			if changed {
				break
			}
		}
	}
	return changed
}

// -----------------------------------------------------------------------------
// §704.6d — commander in graveyard/exile → may go to command zone.
// -----------------------------------------------------------------------------

// sba704_6d: "In a Commander game, if a commander is in a graveyard or in
// exile and that object was put into that zone since the last time
// state-based actions were checked, its owner may put it into the command
// zone." (CR §704.6d, rules file line 5509; §903.9a.)
//
// Policy: greedy-allow (every matching commander returns). This mirrors
// Python's _sba_704_6d. A seat's commander identity is name-keyed via
// Seat.CommanderNames.
func sba704_6d(gs *GameState) bool {
	if !gs.CommanderFormat {
		return false
	}
	changed := false
	for _, s := range gs.Seats {
		if s == nil || len(s.CommanderNames) == 0 {
			continue
		}
		// inCommandZone — avoids re-appending a commander already moved by
		// a prior SBA pass or by a per-card hook (Gerrard's die trigger).
		inCommandZone := func(c *Card) bool {
			for _, existing := range s.CommandZone {
				if existing == c {
					return true
				}
			}
			return false
		}
		// Graveyard.
		kept := s.Graveyard[:0]
		for _, c := range s.Graveyard {
			if c != nil && isCommanderName(s.CommanderNames, c.DisplayName()) {
				if !inCommandZone(c) {
					UnlinkExiledCard(gs, c)
					s.CommandZone = append(s.CommandZone, c)
					gs.LogEvent(Event{
						Kind:   "sba_704_6d",
						Seat:   s.Idx,
						Target: -1,
						Source: c.DisplayName(),
						Details: map[string]interface{}{
							"rule":      "704.6d+903.9a",
							"card":      c.DisplayName(),
							"from_zone": "graveyard",
						},
					})
				}
				changed = true
				continue
			}
			kept = append(kept, c)
		}
		s.Graveyard = kept
		// Exile.
		kept = s.Exile[:0]
		for _, c := range s.Exile {
			if c != nil && isCommanderName(s.CommanderNames, c.DisplayName()) {
				if !inCommandZone(c) {
					// §406.8 (r63, seed-42 game 486): a linked-exiled
					// commander leaving exile via this SBA must sever its
					// source's §406.7 claim (Banisher Priest held the
					// redirected commander in ExiledByMe for 12 turns).
					UnlinkExiledCard(gs, c)
					s.CommandZone = append(s.CommandZone, c)
					gs.LogEvent(Event{
						Kind:   "sba_704_6d",
						Seat:   s.Idx,
						Target: -1,
						Source: c.DisplayName(),
						Details: map[string]interface{}{
							"rule":      "704.6d+903.9a",
							"card":      c.DisplayName(),
							"from_zone": "exile",
						},
					})
				}
				changed = true
				continue
			}
			kept = append(kept, c)
		}
		s.Exile = kept
	}
	return changed
}

// -----------------------------------------------------------------------------
// Internal helpers
// -----------------------------------------------------------------------------

// snapshotBattlefield returns a copy of s.Battlefield so iteration is safe
// across destroyPermSBA calls that mutate the slice. Reuses a per-seat
// buffer to avoid allocating on every SBA pass.
func snapshotBattlefield(s *Seat) []*Permanent {
	if s == nil || len(s.Battlefield) == 0 {
		return nil
	}
	n := len(s.Battlefield)
	if cap(s.sbaSnapBuf) < n {
		s.sbaSnapBuf = make([]*Permanent, n, n*2)
	} else {
		s.sbaSnapBuf = s.sbaSnapBuf[:n]
	}
	copy(s.sbaSnapBuf, s.Battlefield)
	return s.sbaSnapBuf
}

// isSourceOfStackAbility returns true iff any item currently on the stack
// has p as its Source (i.e. a triggered or activated ability from p that
// hasn't yet resolved or been countered).
//
// Used by §704.5s (saga chapter still on stack) and §704.5v (battle
// ability still on stack) to defer sacrifice/destruction until the
// ability resolves.
func isSourceOfStackAbility(gs *GameState, p *Permanent) bool {
	if gs == nil || p == nil {
		return false
	}
	for _, si := range gs.Stack {
		if si != nil && si.Source == p {
			return true
		}
	}
	return false
}

// permanentOnBattlefield returns true iff p is currently on its controller's
// battlefield. §704.5m / §704.5n use this to test attach legality.
func permanentOnBattlefield(gs *GameState, p *Permanent) bool {
	if p == nil || p.Controller < 0 || p.Controller >= len(gs.Seats) {
		return false
	}
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

// destroyPermSBA moves p from its controller's battlefield to its
// destination zone (default graveyard, possibly exile per Rest in Peace /
// Leyline / Anafenza §614 replacement), detaches any attached permanent,
// and emits the matching sba_<rule> event. Idempotent if p isn't on the
// battlefield.
//
// §614 replacement hook: before the card moves zones, FireDieEvent runs
// the would_die chain. If a handler sets payload["to_zone"] = "exile"
// the card goes to exile instead. If the chain is Cancelled the creature
// stays on the battlefield.
func destroyPermSBA(gs *GameState, p *Permanent, reason, rule string) {
	if p == nil {
		return
	}
	// §701.19a: regeneration replaces destruction by lethal / deathtouch
	// damage (§704.5g/h) — NOT the toughness≤0 / loyalty / legend / world
	// SBAs (those put the permanent into the graveyard, not "destroy").
	if reason == "lethal_damage" || reason == "deathtouch_damage" {
		// CR 702.89a — umbra armor (umbra_armor.go).
		if tryUmbraArmor(gs, p) {
			return
		}
		if TryRegenerate(gs, p) {
			return
		}
	}
	// §614 "would die" replacement — Anafenza/Rest in Peace/Leyline
	// redirect to exile; hypothetical "survive" effects may Cancel.
	repl := FireDieEvent(gs, p)
	if repl.Cancelled {
		return
	}
	destZone := "graveyard"
	if z := repl.String("to_zone"); z != "" {
		destZone = z
	}
	if !gs.removePermanent(p) {
		return
	}
	// Drop replacement registrations so chained events can't target a
	// permanent that's no longer on the battlefield.
	gs.UnregisterReplacementsForPermanent(p)
	// Emit the high-level "destroy" event that the parity probe expects,
	// then the specific SBA event for auditors. Python emits game.ev("destroy")
	// for SBA creature deaths; Go was only emitting sba_704_5f/g.
	gs.LogEvent(Event{
		Kind:   "destroy",
		Seat:   p.Controller,
		Target: -1,
		Source: p.Card.DisplayName(),
		Details: map[string]interface{}{
			"target_card": p.Card.DisplayName(),
			"reason":      reason,
			"rule":        rule,
			"to_zone":     destZone,
		},
	})
	// Emit event FIRST so auditors always see the intent.
	gs.LogEvent(Event{
		Kind:   "sba_" + ruleToEventSuffix(rule),
		Seat:   p.Controller,
		Target: -1,
		Source: p.Card.DisplayName(),
		Details: map[string]interface{}{
			"rule":    rule,
			"reason":  reason,
			"card":    p.Card.DisplayName(),
			"to_zone": destZone,
		},
	})
	// Unregister continuous effects too (layers).
	gs.UnregisterContinuousEffectsForPermanent(p)
	// Tokens cease to exist — don't add them to graveyard (§704.5d would
	// clean them up anyway, but skipping the zone write is tidier).
	markPermanentCeaseIfToken(gs, p)
	if !p.IsToken() {
		finalZone := FireZoneChange(gs, p, p.Card, p.Card.Owner, "battlefield", destZone)
		// Fire dies/LTB triggers — §603.6 / §603.10.
		fireZoneChangeTriggers(gs, p, p.Card, "battlefield", finalZone, nil)
	} else {
		fireZoneChangeTriggers(gs, p, p.Card, "battlefield", destZone, nil)
	}
	// CR §702.140d (Mutate) / §712.3 (Meld): the merge dissolves when the
	// permanent leaves the battlefield — every non-top constituent card
	// routes individually to the destination zone. FireZoneChange above
	// only moves the surviving (top) card; without this, an SBA death
	// (lethal combat damage, 0-toughness, the most common death path)
	// strands the under-cards in "merged limbo" and they vanish from the
	// census (a ZoneConservation leak). DestroyPermanent / ExilePermanent
	// already do this on their exit paths; the SBA path missed it.
	UnmergeOnLeavePlay(gs, p, destZone)
	// Detach anything that was attached to p so §704.5n/§704.5p don't
	// mis-fire next pass.
	detachAll(gs, p)
	// r60: drop while_source_on_bf ZoneCastGrants sourced from p's
	// Timestamp (Yawgmoth's Agenda, Karador, Lurrus, etc.).
	ExpireSourceGrants(gs, p.Timestamp)
	gs.ExpireSourceBoundPolicies(p)
}

// sacrificePermSBA mirrors destroyPermSBA but uses "sba_<rule>_sacrifice"
// semantics for Saga §704.5s, which says "sacrifice" rather than "destroy."
func sacrificePermSBA(gs *GameState, p *Permanent, reason, rule string, extra map[string]interface{}) {
	if p == nil {
		return
	}
	// Run §614 "would die" replacement chain for sacrifice SBAs too.
	repl := FireDieEvent(gs, p)
	if repl.Cancelled {
		return
	}
	destZone := "graveyard"
	if z := repl.String("to_zone"); z != "" {
		destZone = z
	}
	if !gs.removePermanent(p) {
		return
	}
	gs.UnregisterReplacementsForPermanent(p)
	gs.UnregisterContinuousEffectsForPermanent(p)
	details := map[string]interface{}{
		"rule":    rule,
		"reason":  reason,
		"card":    p.Card.DisplayName(),
		"to_zone": destZone,
	}
	for k, v := range extra {
		details[k] = v
	}
	gs.LogEvent(Event{
		Kind:    "sba_" + ruleToEventSuffix(rule) + "_saga",
		Seat:    p.Controller,
		Target:  -1,
		Source:  p.Card.DisplayName(),
		Details: details,
	})
	markPermanentCeaseIfToken(gs, p)
	if !p.IsToken() {
		finalZone := FireZoneChange(gs, p, p.Card, p.Card.Owner, "battlefield", destZone)
		FireZoneChangeTriggers(gs, p, p.Card, "battlefield", finalZone)
	} else {
		FireZoneChangeTriggers(gs, p, p.Card, "battlefield", destZone)
	}
	// §702.140d / §712.3 — dissolve any mutate/meld merge on the way out
	// (mirror destroyPermSBA + DestroyPermanent). A merged permanent
	// sacrificed by a Saga SBA must still route its under-cards.
	UnmergeOnLeavePlay(gs, p, destZone)
	detachAll(gs, p)
	ExpireSourceGrants(gs, p.Timestamp)
	gs.ExpireSourceBoundPolicies(p)
}

// DetachAll is the exported entry point for detachAll, callable from
// per_card handlers that route through their package-local removePermanent
// helper for flicker/blink/exile-self/mutate effects. The carrier permanent
// leaves the battlefield (briefly or permanently) and any aura/equipment
// pointing at it must drop its AttachedTo synchronously — waiting for the
// next SBA pass leaves a window where checkAttachmentConsistency fires
// (Loki r41/r57 cluster: "Ghoulish Impetus", "Brilliant Wings", "Dub" auras
// attached to off-battlefield tokens). Pure delegation to detachAll.
func DetachAll(gs *GameState, p *Permanent) {
	detachAll(gs, p)
}

// detachAll nils out AttachedTo on every permanent pointing at p, across
// every seat's battlefield. Called by destroy/sacrifice helpers so attach-
// oriented SBAs don't retain dangling references.
func detachAll(gs *GameState, p *Permanent) {
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, other := range s.Battlefield {
			if other.AttachedTo == p {
				other.AttachedTo = nil
				other.DetachedFrom = p
			}
		}
	}
}

// ruleToEventSuffix converts "704.5j" → "704_5j" for event Kind strings.
func ruleToEventSuffix(rule string) string {
	out := make([]byte, 0, len(rule))
	for i := 0; i < len(rule); i++ {
		c := rule[i]
		if c == '.' {
			out = append(out, '_')
		} else {
			out = append(out, c)
		}
	}
	return string(out)
}

// markSeatLost flips s.Lost, stamps the reason, and drains any mana the
// seat is holding. The §704.5e empty-mana-pool reaper only runs on phase
// change, so a seat that loses mid-step would otherwise retain its
// ManaPool until the next phase boundary — `checkResourceConservation`
// catches that as "seat N is Lost but has ManaPool=X". A Lost seat
// cannot spend mana anyway, so draining on the loss transition is the
// natural cleanup site.
//
// Used at every `s.Lost = true` site in this file (§704.5a life-loss,
// §704.5b empty-library draw, §704.5c poison, §704.6c commander damage,
// and the §104.4b mandatory-loop-draw cap path).
//
// detail is the structured loss cause (consolidation step 2.5): every
// caller knows Category/Rule/SourceCard at the moment it writes the
// freeform string, so both are stamped together. The string stays the
// reader contract until every writer dual-writes; then readers flip to
// LossDetail and the string becomes display-only.
func markSeatLost(s *Seat, reason string, detail *judge.LossReason) {
	if s == nil {
		return
	}
	s.Lost = true
	s.LossReason = reason
	// Consolidation step 2: dual-write the structured loss cause beside
	// the freeform string. The string remains the display value; the
	// classifiers (heimdall / analytics) prefer LossDetail and fall back
	// to substring-parsing the string only for pre-LossDetail states.
	s.LossDetail = detail
	s.ManaPool = 0
	if s.Mana != nil {
		s.Mana.Clear()
	}
}

// markSeatLostLoopDraw marks a seat lost as part of a §104.4b mandatory-
// loop draw. The engine's loop guards (SBA 40-pass cap, trigger-fire cap,
// per-card inline-depth cap) all collapse an unbreakable loop into a draw
// by marking every still-in seat Lost. The SBA-cap path (StateBasedActions)
// already routed through markSeatLost with a LossCategoryLoopDraw detail;
// this helper lets the trigger/per-card loop-cap sites in stack.go and
// trigger_stack_bridge.go do the same WITHOUT importing the judge package,
// so a loop-cap draw classifies as "draw" (via LossDetail) rather than
// falling through to the mill/combat heuristic in
// heimdall.classifyLossOfSeat. (r63 win_reason consistency.)
func markSeatLostLoopDraw(s *Seat) {
	markSeatLost(s, "mandatory loop draw (CR 104.4b)", &judge.LossReason{Category: judge.LossCategoryLoopDraw, Rule: "104.4b"})
}

// EndGameAsLoopDraw ends the game in a draw because a loop guard detected an
// unbreakable mandatory loop (CR §104.4b — "if the game somehow enters a loop
// with no way to stop, it's a draw"). Every still-live seat is marked lost
// with a game_draw event, the stack is cleared, and the game_draw/ended flags
// are set. Shared by every loop-guard that detects a non-terminating cascade
// (the per-turn trigger-fire cap and the trigger-drain cap) so they end the
// game identically. `reason` tags the cause for downstream analytics.
func EndGameAsLoopDraw(gs *GameState, reason string) {
	if gs == nil {
		return
	}
	for i, s := range gs.Seats {
		if s != nil && !s.Lost && !s.Won {
			markSeatLostLoopDraw(s)
			gs.LogEvent(Event{Kind: "game_draw", Seat: i, Details: map[string]interface{}{"reason": reason}})
		}
	}
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Stack = gs.Stack[:0]
	gs.Flags["game_draw"] = 1
	gs.Flags["ended"] = 1
}

// isCommanderName returns true if name matches any entry in the seat's
// CommanderNames list.
func isCommanderName(names []string, name string) bool {
	for _, n := range names {
		if n == name {
			return true
		}
	}
	return false
}
