package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

func itoaBatch(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := [12]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// HasKickerKeyword reports whether the card carries a "kicker" or
// "multikicker" keyword (CR §702.33). Detection is AST-driven via the
// Keyword node Name so it works regardless of whether the parser stashed
// the cost as a numeric arg or raw text.
func HasKickerKeyword(card *Card) bool {
	return cardHasKeywordByName(card, "kicker") ||
		cardHasKeywordByName(card, "multikicker")
}

// IsMultikicker reports whether the card's kicker keyword is the
// "multikicker" variant — the cost may be paid any number of times
// (CR §702.33d) rather than at most once.
func IsMultikicker(card *Card) bool {
	return cardHasKeywordByName(card, "multikicker")
}

// KickerCost returns the generic mana cost of ONE kick for the card's
// kicker / multikicker keyword. Reads the cost arg off the keyword node
// via keywordArgCostStrict — mana-string args ("{3}", "{1}{b}") and
// numeric args are both honored. Returns 0 if the card has no kicker or
// the parser couldn't recover a cost — callers treat 0 as "no affordable
// kicker" so a parser miss reads as DECLINE, never as a CMC-guessed
// price (the pre-r61.1 fallback that kicked Burst Lightning for {1}).
func KickerCost(card *Card) int {
	if card == nil {
		return 0
	}
	if cardHasKeywordByName(card, "multikicker") {
		if c, ok := keywordArgCostStrict(card, "multikicker"); ok && c > 0 {
			return c
		}
	}
	if cardHasKeywordByName(card, "kicker") {
		if c, ok := keywordArgCostStrict(card, "kicker"); ok && c > 0 {
			return c
		}
	}
	return 0
}

// StampKickResult records the chosen kick count onto the StackItem's
// CostMeta in the single canonical shape every downstream consumer reads:
//
//   - CostMeta["kicked"]          bool  — was the spell kicked at all
//   - CostMeta["multikick_count"] int   — how many times (1 for single kicker)
//
// This mirrors the ChosenX → gs.Flags mirroring pattern. The matching
// permanent-side mirror happens at ETB (see MirrorKickFlagsToPermanent).
func StampKickResult(item *StackItem, kicks int) {
	if item == nil {
		return
	}
	if item.CostMeta == nil {
		item.CostMeta = map[string]interface{}{}
	}
	if kicks <= 0 {
		item.CostMeta["kicked"] = false
		item.CostMeta["multikick_count"] = 0
		return
	}
	item.CostMeta["kicked"] = true
	item.CostMeta["multikick_count"] = kicks
}

// MirrorKickFlagsToPermanent copies the canonical kick metadata from the
// resolving StackItem's CostMeta onto the entering permanent's Flags, so
// "if kicked" ETB statics (Grunn), multikick-count consumers (Zethi,
// Everflowing Chalice), and the evalCondition "kicked" predicate all see
// the same value. Mirrors the ChosenX → gs.Flags["_cast_chosen_x"]
// pattern. Sets:
//
//   - perm.Flags["kicked"]          N (the kick count; 0 when unkicked)
//   - perm.Flags["multikick_count"] N
//
// Both keys carry the kick count: resolve.go's evalCondition "kicked" case
// reads perm.Flags["kicked"] as a count and compares it against the
// condition's needed-times arg (so "was kicked" = >=1 and "was kicked
// twice" = >=2 both work), while Zethi / Chalice read multikick_count.
func MirrorKickFlagsToPermanent(item *StackItem, perm *Permanent) {
	if item == nil || perm == nil || item.CostMeta == nil {
		return
	}
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	kicked := false
	if v, ok := item.CostMeta["kicked"]; ok {
		kicked, _ = v.(bool)
	}
	count := 0
	if v, ok := item.CostMeta["multikick_count"]; ok {
		if n, ok2 := asInt(v); ok2 {
			count = n
		}
	}
	if !kicked && count == 0 {
		// Card was not kicked (or carries no kicker) — leave flags unset.
		return
	}
	perm.Flags["kicked"] = count
	perm.Flags["multikick_count"] = count
}

// CR §702.92 — Persist. "When this permanent dies, if it had no -1/-1 counters
// on it, return it to the battlefield under its owner's control with a -1/-1
// counter on it." The counter check is last-known-information immediately
// before death (CR §603.10). Called inline from the dies chokepoint
// (FireZoneChangeTriggers).
func CheckPersist(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	// r82 — layer-aware. CR §613.1f: a creature stripped of its abilities
	// (Humility, Lignify, Darksteel Mutation) has no persist and must stay
	// dead; the layer-blind read saw the printed keyword and returned it
	// anyway, handing the controller a free body off a wipe. The LKI object
	// is still visible to the layer system at this point — probed, both with
	// a pointer-identity grant and with an anthem-shaped
	// controller+type predicate — so a §613-granted persist is now honoured
	// too (CR §603.10 wants the state immediately before the death).
	if !keywordActive(gs, perm, "persist") {
		return
	}
	// LKI: a creature that died WITH a -1/-1 counter does not return (the
	// classic persist-combo terminator).
	if perm.Counters != nil && perm.Counters["-1/-1"] > 0 {
		return
	}
	reanimateOnDeath(gs, perm, "-1/-1", "persist", "702.92")
}

// CR §702.93 — Undying. "When this permanent dies, if it had no +1/+1 counters
// on it, return it to the battlefield under its owner's control with a +1/+1
// counter on it." LKI counter check, called inline from the dies chokepoint.
func CheckUndying(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	// r82 — layer-aware, same reasoning as CheckPersist above.
	if !keywordActive(gs, perm, "undying") {
		return
	}
	if perm.Counters != nil && perm.Counters["+1/+1"] > 0 {
		return
	}
	reanimateOnDeath(gs, perm, "+1/+1", "undying", "702.93")
}

// reanimateOnDeath is the shared persist/undying return. The dying card has
// already landed in its owner's graveyard (FireZoneChangeTriggers fires after
// the §614 move), so this moves that SAME card back to the battlefield as a
// NEW object under its owner's control — summoning-sick (§702.92a/§702.93a),
// entering with one `counterKind` counter applied through the §122.1g
// would_put_counter chain so +1/+1 and -1/-1 doublers (Doubling Season,
// Hardened Scales, Branching Evolution, Vorinclex) apply.
//
// Returns nil and does nothing when the card is NOT in the graveyard: a token
// that ceased to exist, a §614 exile/library/hand redirect, or — crucially —
// already returned by the sibling keyword. That last case makes the second of
// undying+persist a no-op, since the object can only be returned once
// (CR §702.93a for Undying / §702.92a for Living Weapon).
func reanimateOnDeath(gs *GameState, perm *Permanent, counterKind, eventKind, rule string) *Permanent {
	seatIdx := perm.Owner
	if seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return nil
	}
	seat := gs.Seats[seatIdx]

	// Locate the same physical card the death put into the owner's graveyard —
	// undying/persist return THAT card (a new game object), not a fabricated
	// copy. The graveyard membership is also the single-return guard.
	idx := -1
	for i, c := range seat.Graveyard {
		if c == perm.Card {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil
	}
	card := seat.Graveyard[idx]
	seat.Graveyard = append(seat.Graveyard[:idx], seat.Graveyard[idx+1:]...)

	returned := &Permanent{
		Card:          card,
		Controller:    seatIdx,
		Owner:         seatIdx,
		SummoningSick: true,
		Timestamp:     gs.NextTimestamp(),
		Counters:      map[string]int{},
		Flags:         map[string]int{},
	}
	seat.Battlefield = append(seat.Battlefield, returned)
	RegisterReplacementsForPermanent(gs, returned)
	// Enters with one counter, doubler-aware (§122.1g would_put_counter chain).
	// This is an "enters with" counter, not an effect "putting" one, so the
	// counter_placed payoff trigger is intentionally not fired.
	if n, cancelled := FirePutCounterEvent(gs, returned, counterKind, 1, nil); !cancelled && n > 0 {
		returned.Counters[counterKind] = n
	}
	FirePermanentETBTriggers(gs, returned)
	gs.InvalidateCharacteristicsCache()

	gs.LogEvent(Event{
		Kind:   eventKind,
		Seat:   seatIdx,
		Source: card.DisplayName(),
		Details: map[string]interface{}{
			"counter": counterKind,
			"rule":    rule,
		},
	})
	return returned
}

// CR §702.24 — Cumulative Upkeep
func ApplyCumulativeUpkeep(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil {
		return
	}
	seatIdx := perm.Controller
	if seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return
	}
	seat := gs.Seats[seatIdx]

	perm.AddCounter("age", 1)
	ageCounters := 0
	if perm.Counters != nil {
		ageCounters = perm.Counters["age"]
	}

	// The printed cost (cumulative_upkeep_cost.go); the legacy flag is a
	// generic {N} per age counter for cards without a parsed cost.
	spec, hasSpec := cumulativeUpkeepCostOf(perm.Card)
	if !hasSpec {
		costPerCounter := 1
		if perm.Flags != nil {
			if v, ok := perm.Flags["cumulative_upkeep_cost"]; ok && v > 0 {
				costPerCounter = v
			}
		}
		spec = cumulativeUpkeepCost{mana: "{" + itoaBatch(costPerCounter) + "}"}
	}
	totalCost := 0
	paid := false
	if spec.life > 0 {
		// Life can be paid only if the life total is at least the amount
		// (CR 119.4); the payer never pays itself to 0 life.
		totalCost = ageCounters * spec.life
		if seat.Life > totalCost {
			LoseLife(gs, seatIdx, totalCost, perm.Card.DisplayName())
			paid = true
		}
	} else {
		cost := strings.Repeat(spec.mana, ageCounters)
		totalCost = cmcFromManaCostString(cost)
		// Untapped sources pay too: the pool is empty in the upkeep
		// (fund_generic_cost.go).
		paid = FundAndPayManaCost(gs, seat, cost, "cumulative_upkeep", perm.Card.DisplayName())
	}

	if paid {
		gs.LogEvent(Event{
			Kind:   "cumulative_upkeep_paid",
			Seat:   seatIdx,
			Source: perm.Card.DisplayName(),
			Amount: totalCost,
			Details: map[string]interface{}{
				"age_counters": ageCounters,
				"rule":         "702.24",
			},
		})
	} else {
		SacrificePermanent(gs, perm, "cumulative upkeep unpaid")
		gs.LogEvent(Event{
			Kind:   "cumulative_upkeep_sacrifice",
			Seat:   seatIdx,
			Source: perm.Card.DisplayName(),
			Amount: totalCost,
			Details: map[string]interface{}{
				"age_counters": ageCounters,
				"rule":         "702.24",
			},
		})
	}
}

// CR §702.62 — Suspend
func SuspendCard(gs *GameState, seatIdx int, card *Card, timeCounters int) {
	if gs == nil || card == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return
	}
	seat := gs.Seats[seatIdx]

	handIdx := -1
	for i, c := range seat.Hand {
		if c == card {
			handIdx = i
			break
		}
	}
	if handIdx < 0 {
		return
	}

	MoveCard(gs, card, seatIdx, "hand", "exile", "effect")

	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}

	key := "suspend_counters:" + card.DisplayName() + ":" + itoaBatch(seatIdx)
	gs.Flags[key] = timeCounters

	// Store the countdown on the card object as well (robust to two
	// same-named suspended cards, which collide on the gs.Flags key above).
	// TickSuspendCounters (suspend_time_counters.go) reads this Meta store at
	// each controller upkeep to drive the suspend time counter decrement and
	// free-cast (CR §702.62a–d).
	if card.Meta == nil {
		card.Meta = map[string]any{}
	}
	card.Meta["suspended"] = true
	card.Meta["suspend_counters"] = timeCounters
	card.Meta["suspend_controller"] = seatIdx

	gs.LogEvent(Event{
		Kind:   "suspend",
		Seat:   seatIdx,
		Source: card.DisplayName(),
		Amount: timeCounters,
		Details: map[string]interface{}{
			"rule": "702.62",
		},
	})
}

// HasAfterlife reports whether the card has the afterlife keyword (CR §702.135).
func HasAfterlife(card *Card) bool {
	return cardHasKeywordByName(card, "afterlife")
}

// AfterlifeN returns the printed N of a card's "Afterlife N" keyword (the number
// of Spirit tokens made on death). Returns 0 when the keyword is absent; a
// present-but-unparsed N defaults to 1.
func AfterlifeN(card *Card) int {
	if !HasAfterlife(card) {
		return 0
	}
	// Strict arg read (no CMC fallback — afterlife N is a small printed count).
	if n, ok := keywordArgCostStrict(card, "afterlife"); ok && n > 0 {
		return n
	}
	return 1
}

// CR §702.135 — Afterlife. "When this permanent dies, create N 1/1 white and
// black Spirit creature tokens with flying."
func TriggerAfterlife(gs *GameState, perm *Permanent, n int) {
	if gs == nil || perm == nil || n <= 0 {
		return
	}
	seatIdx := perm.Owner
	if seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return
	}

	// CR §111.10 / §616 — afterlife tokens go through the would_create_token
	// doubler chain (Doubling Season, Anointed Procession, Parallel Lives), and
	// each token fires token_created. CreateCreatureToken is the canonical
	// creator (token_created + ETB + Turn counters + replacement registration);
	// CreateDoubledTokens applies the doublers to the COUNT. The prior raw loop
	// bypassed both — the r63 counter/token-pipeline-sweep meta-pattern.
	created := CreateDoubledTokens(gs, seatIdx, n, perm, func() *Permanent {
		t := CreateCreatureToken(gs, seatIdx, "Spirit", []string{"creature", "spirit", "pip:W", "pip:B"}, 1, 1)
		if t == nil {
			return nil
		}
		if t.Flags == nil {
			t.Flags = map[string]int{}
		}
		SetKeywordFlags(gs, t, "flying") // CR §702.135 — Spirit tokens have flying
		if t.Card != nil {
			t.Card.Colors = []string{"W", "B"} // white AND black
		}
		return t
	})

	gs.LogEvent(Event{
		Kind:   "afterlife",
		Seat:   seatIdx,
		Source: perm.Card.DisplayName(),
		Amount: len(created),
		Details: map[string]interface{}{
			"rule": "702.135",
		},
	})
}

// CR §702.147 — Decayed
func ApplyDecayed(perm *Permanent) {
	if perm == nil {
		return
	}
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	perm.Flags["decayed"] = 1
}

// HasBlitz reports whether the card prints the blitz keyword (an
// alternative cost to cast a creature spell). CR §702.152.
func HasBlitz(card *Card) bool {
	return cardHasKeywordByName(card, "blitz")
}

// BlitzCost returns the printed blitz alternative cost (as a CMC) and
// whether it was captured. Returns ok=false when the parser didn't
// record a machine-readable cost — the cast gate then DECLINES blitz
// rather than casting for an unknown/free cost (mirrors the
// overload/surge/spectacle strict-cost discipline).
func BlitzCost(card *Card) (int, bool) {
	return keywordArgCostStrict(card, "blitz")
}

// CR §702.152 — Blitz
func ApplyBlitz(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil {
		return
	}
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	SetKeywordFlags(gs, perm, "haste")
	perm.Flags["blitz"] = 1

	seatIdx := perm.Controller

	// CR §702.152a — "Sacrifice this creature at the beginning of the next
	// end step." A delayed trigger at end_of_turn (pumped by the turn
	// driver's FireDelayedTriggers, like myriad/suspend). The "When this
	// creature dies, draw a card" half (§702.152a) is NOT registered here:
	// it fires from the canonical death chokepoint via CheckBlitzDeathDraw
	// (keyed on the blitz flag), so it triggers off ANY death — combat,
	// removal, or this EOT sacrifice — exactly once. The previous on_event
	// delayed trigger was never pumped in live play (FireEventDelayedTriggers
	// has no production caller), so the draw never fired.
	blitzPerm := perm
	gs.RegisterDelayedTrigger(&DelayedTrigger{
		TriggerAt:      "end_of_turn",
		ControllerSeat: seatIdx,
		SourceCardName: perm.Card.DisplayName() + " (blitz)",
		OneShot:        true,
		EffectFn: func(gs *GameState) {
			if alive(gs, blitzPerm) {
				SacrificePermanent(gs, blitzPerm, "blitz EOT sacrifice")
			}
		},
	})

	gs.LogEvent(Event{
		Kind:   "blitz",
		Seat:   seatIdx,
		Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{
			"rule": "702.152",
		},
	})
}

// CheckBlitzDeathDraw fires the blitz "When this creature dies, draw a
// card" trigger (CR §702.152b) from the canonical death chokepoint
// (zone_change.go battlefield→graveyard), keyed on the blitz flag
// ApplyBlitz stamped. Called alongside CheckUndying / CheckPersist /
// TriggerAfterlife so it fires on ANY death — combat, removal, or the
// §702.152b end-step sacrifice — exactly once (the permanent dies once).
func CheckBlitzDeathDraw(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil || perm.Flags == nil || perm.Flags["blitz"] == 0 {
		return
	}
	seatIdx := perm.Controller
	if seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return
	}
	gs.drawOne(seatIdx)
	name := "<unknown>"
	if perm.Card != nil {
		name = perm.Card.DisplayName()
	}
	gs.LogEvent(Event{
		Kind:   "blitz_draw",
		Seat:   seatIdx,
		Source: name,
		Details: map[string]interface{}{
			"rule": "702.152",
		},
	})
}

// IsFaceDown returns true if the permanent is face-down (morph/manifest/disguise/cloak).
func IsFaceDown(perm *Permanent) bool {
	if perm == nil {
		return false
	}
	// Check Card.FaceDown (canonical for layers system).
	if perm.Card != nil && perm.Card.FaceDown {
		return true
	}
	// Also check Flags for backward compat.
	if perm.Flags != nil && perm.Flags["face_down"] == 1 {
		return true
	}
	return false
}

// §701.50 — Connive
func Connive(gs *GameState, perm *Permanent, n int) {
	if gs == nil || perm == nil || n <= 0 {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}
	s := gs.Seats[seat]
	// The draw is a real draw (draw replacements and triggers; DrawN), the
	// discard is the player's choice (the Hat), and the counters go
	// through the counter pipeline (doublers, counter_placed).
	drawn := DrawN(gs, seat, n, perm)
	k := n
	if k > len(s.Hand) {
		k = len(s.Hand)
	}
	var picks []*Card
	if k > 0 && s.Hat != nil {
		picks = s.Hat.ChooseDiscard(gs, seat, append([]*Card(nil), s.Hand...), k)
	}
	if len(picks) != k {
		picks = append([]*Card(nil), s.Hand[len(s.Hand)-k:]...)
	}
	discarded, nonland := 0, 0
	for _, c := range picks {
		if c == nil {
			continue
		}
		DiscardCard(gs, c, seat)
		discarded++
		if !cardHasType(c, "land") {
			nonland++
		}
	}
	if nonland > 0 {
		PutCountersTriggered(gs, perm, "+1/+1", nonland, perm)
	}
	gs.LogEvent(Event{
		Kind: "connive", Seat: seat,
		Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{
			"drawn": drawn, "discarded": discarded, "rule": "701.50",
		},
	})
}

// CR §702.46 — Soulshift
// "Soulshift N" means "When this permanent is put into a graveyard from
// the battlefield, you may return target Spirit card with mana value N or
// less from your graveyard to your hand."
func CheckSoulshift(gs *GameState, perm *Permanent) {
	if gs == nil || perm == nil {
		return
	}
	// r82 — layer-aware. The STRIP direction is the live one: a Humbled
	// permanent has no soulshift and must not return a Spirit. A bare layer
	// GRANT of the word is inert by construction, because soulshiftN reads
	// the printed Card.AST for the number and a granted keyword carries no
	// N — so the grant arm gates function while the printed text supplies
	// the magnitude. Noted rather than asserted in the regressions.
	if !keywordActive(gs, perm, "soulshift") {
		return
	}
	n := soulshiftN(perm)
	if n <= 0 {
		return
	}
	seatIdx := perm.Controller
	if seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return
	}
	seat := gs.Seats[seatIdx]

	// Find best Spirit card in graveyard with mana value <= N.
	bestIdx := -1
	bestCMC := -1
	for i, c := range seat.Graveyard {
		if c == nil {
			continue
		}
		isSpirit := false
		for _, t := range c.Types {
			if strings.EqualFold(t, "spirit") {
				isSpirit = true
				break
			}
		}
		if !isSpirit {
			continue
		}
		if c.CMC > n {
			continue
		}
		if c.CMC > bestCMC {
			bestCMC = c.CMC
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		return
	}

	target := seat.Graveyard[bestIdx]
	seat.Graveyard = append(seat.Graveyard[:bestIdx], seat.Graveyard[bestIdx+1:]...)
	seat.Hand = append(seat.Hand, target)

	gs.LogEvent(Event{
		Kind:   "soulshift",
		Seat:   seatIdx,
		Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{
			"rule":     "702.46",
			"n":        n,
			"returned": target.DisplayName(),
		},
	})
}

func soulshiftN(p *Permanent) int {
	if p == nil || p.Card == nil || p.Card.AST == nil {
		return 0
	}
	for _, ab := range p.Card.AST.Abilities {
		kw, ok := ab.(*gameast.Keyword)
		if !ok {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(kw.Name), "soulshift") {
			continue
		}
		if len(kw.Args) > 0 {
			switch v := kw.Args[0].(type) {
			case float64:
				return int(v)
			case int:
				return v
			}
		}
	}
	return 0
}
