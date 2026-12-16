package gameengine

// r179 — regressions for the P/T-modification and keyword-granting arms
// of the raw-text residual matcher (residual_ptkeyword_r179.go).
//
// CALIBRATION: every arm below was verified to FAIL with its arm stubbed
// out of parsePTKeywordClause / resolvePTKeywordResidual and to pass with
// it restored. See NOTES.md for the per-arm record.

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func r179Game(t *testing.T) *GameState {
	t.Helper()
	gs := newFixtureGame(t)
	gs.Turn = 1
	gs.Active = 0
	return gs
}

func r179Creature(gs *GameState, seat int, name string, pow, tough int) *Permanent {
	p := addBattlefield(gs, seat, name, pow, tough, "creature")
	if p.Counters == nil {
		p.Counters = map[string]int{}
	}
	if p.Flags == nil {
		p.Flags = map[string]int{}
	}
	return p
}

func r179PT(gs *GameState, p *Permanent) (int, int) {
	c := GetEffectiveCharacteristics(gs, p)
	return c.Power, c.Toughness
}

// ---------------------------------------------------------------------------
// Arm 1 — single-subject until-EOT P/T delta
// ---------------------------------------------------------------------------

func TestR179_SelfPumpUntilEOT(t *testing.T) {
	gs := r179Game(t)
	c := r179Creature(gs, 0, "Bear", 2, 2)

	if !resolvePTKeywordResidual(gs, c, "this creature gets +2/+2 until end of turn") {
		t.Fatal("self until-EOT pump was not handled")
	}
	if p, tg := r179PT(gs, c); p != 4 || tg != 4 {
		t.Fatalf("want 4/4 after +2/+2; got %d/%d", p, tg)
	}
}

// The expiry test. An until-EOT effect that never expires silently
// corrupts every later turn, which is worse than one that never applies.
func TestR179_UntilEOTActuallyExpires(t *testing.T) {
	gs := r179Game(t)
	c := r179Creature(gs, 0, "Bear", 2, 2)

	if !resolvePTKeywordResidual(gs, c, "this creature gets +3/+3 until end of turn") {
		t.Fatal("pump not handled")
	}
	if p, _ := r179PT(gs, c); p != 5 {
		t.Fatalf("want power 5 before cleanup; got %d", p)
	}

	// The effect must survive the END step (CR §514.2 puts the wear-off in
	// the cleanup step, one window later).
	ScanExpiredDurations(gs, "ending", "end")
	if p, _ := r179PT(gs, c); p != 5 {
		t.Fatalf("pump wore off a step early (end step); got power %d, want 5", p)
	}

	ScanExpiredDurations(gs, "ending", "cleanup")
	if p, tg := r179PT(gs, c); p != 2 || tg != 2 {
		t.Fatalf("until-EOT pump did not expire at cleanup; got %d/%d, want 2/2", p, tg)
	}
	if len(c.Modifications) != 0 {
		t.Errorf("Modification left behind after cleanup: %+v", c.Modifications)
	}
}

func TestR179_TargetOwnPumpWithKeywordGrant(t *testing.T) {
	gs := r179Game(t)
	src := r179Creature(gs, 0, "Caster", 1, 1)
	big := r179Creature(gs, 0, "Hydra", 5, 5)

	raw := "target creature you control gets +2/+0 and gains trample until end of turn"
	if !resolvePTKeywordResidual(gs, src, raw) {
		t.Fatal("pump + grant was not handled")
	}
	if p, _ := r179PT(gs, big); p != 7 {
		t.Fatalf("want power 7 on the chosen creature; got %d", p)
	}
	// The reader the grant is supposed to reach — layer-aware, not
	// p.HasKeyword. These two APIs are NOT equivalent.
	if !gs.HasKeywordOf(big, "trample") {
		t.Error("gs.HasKeywordOf does not see the granted trample")
	}
}

// An ambiguous "target creature" with a NEGATIVE delta goes to an
// opponent's board, not the controller's own.
func TestR179_AmbiguousDebuffHitsOpponent(t *testing.T) {
	gs := r179Game(t)
	src := r179Creature(gs, 0, "Caster", 1, 1)
	mine := r179Creature(gs, 0, "Mine", 4, 4)
	theirs := r179Creature(gs, 1, "Theirs", 3, 3)

	if !resolvePTKeywordResidual(gs, src, "target creature gets -2/-2 until end of turn") {
		t.Fatal("ambiguous debuff was not handled")
	}
	if p, tg := r179PT(gs, theirs); p != 1 || tg != 1 {
		t.Fatalf("opponent creature should be 1/1; got %d/%d", p, tg)
	}
	if p, _ := r179PT(gs, mine); p != 4 {
		t.Fatalf("own creature must be untouched; got power %d", p)
	}
}

// ---------------------------------------------------------------------------
// Arm 2 — mass until-EOT P/T delta
// ---------------------------------------------------------------------------

func TestR179_MassOwnAnthemUntilEOT(t *testing.T) {
	gs := r179Game(t)
	src := r179Creature(gs, 0, "Lord", 2, 2)
	mate := r179Creature(gs, 0, "Mate", 1, 1)
	theirs := r179Creature(gs, 1, "Theirs", 1, 1)

	if !resolvePTKeywordResidual(gs, src, "creatures you control get +1/+1 until end of turn") {
		t.Fatal("mass own anthem was not handled")
	}
	for _, tc := range []struct {
		p      *Permanent
		wp, wt int
		label  string
	}{
		{src, 3, 3, "source"},
		{mate, 2, 2, "teammate"},
		{theirs, 1, 1, "opponent (must be untouched)"},
	} {
		if p, tg := r179PT(gs, tc.p); p != tc.wp || tg != tc.wt {
			t.Errorf("%s: got %d/%d, want %d/%d", tc.label, p, tg, tc.wp, tc.wt)
		}
	}
}

// The reResOppCreatureNeg defect: the old arm extracted -N/-M from the
// text, put it in an event, logged it, applied nothing, and returned true.
func TestR179_MassOpponentDebuffActuallyApplies(t *testing.T) {
	gs := r179Game(t)
	src := r179Creature(gs, 0, "Wiper", 1, 1)
	mine := r179Creature(gs, 0, "Mine", 2, 2)
	a := r179Creature(gs, 1, "Spirit", 2, 2)

	if !resolvePTKeywordResidual(gs, src, "creatures your opponents control get -2/-2 until end of turn") {
		t.Fatal("opponent mass debuff was not handled")
	}
	if p, tg := r179PT(gs, a); p != 0 || tg != 0 {
		t.Fatalf("opponent 2/2 should read 0/0; got %d/%d", p, tg)
	}
	if p, tg := r179PT(gs, mine); p != 2 || tg != 2 {
		t.Fatalf("own creature must be untouched; got %d/%d", p, tg)
	}
}

func TestR179_OtherCreaturesExcludesTheSource(t *testing.T) {
	gs := r179Game(t)
	src := r179Creature(gs, 0, "Lord", 2, 2)
	mate := r179Creature(gs, 0, "Mate", 1, 1)

	if !resolvePTKeywordResidual(gs, src, "until end of turn, other creatures you control get +1/+0 and gain menace and haste") {
		t.Fatal("'other creatures you control' was not handled")
	}
	if p, _ := r179PT(gs, src); p != 2 {
		t.Errorf("the source must be excluded by 'other'; got power %d, want 2", p)
	}
	if p, _ := r179PT(gs, mate); p != 2 {
		t.Errorf("teammate should be 2/1; got power %d", p)
	}
	for _, kw := range []string{"menace", "haste"} {
		if !gs.HasKeywordOf(mate, kw) {
			t.Errorf("teammate missing granted %s", kw)
		}
		if gs.HasKeywordOf(src, kw) {
			t.Errorf("source wrongly got %s from an 'other creatures' clause", kw)
		}
	}
}

// The "with <keyword>" subject filter must read keywords through the
// layer-aware API, so a flying granted by a continuous effect counts.
func TestR179_SubjectKeywordFilterIsLayerAware(t *testing.T) {
	gs := r179Game(t)
	src := r179Creature(gs, 0, "Caster", 1, 1)
	flier := r179Creature(gs, 0, "Granted Flier", 1, 1)
	ground := r179Creature(gs, 0, "Ground", 1, 1)

	// Flying exists ONLY as a layer-6 continuous effect — nothing printed,
	// nothing in GrantedAbilities.
	registerKeywordGrant(gs, src, "flying", "r179-test-grant",
		func(_ *GameState, t *Permanent) bool { return t == flier })
	gs.InvalidateCharacteristicsCache()

	if !resolvePTKeywordResidual(gs, src, "creatures you control with flying get +1/+1 until end of turn") {
		t.Fatal("keyword-filtered mass anthem was not handled")
	}
	if p, tg := r179PT(gs, flier); p != 2 || tg != 2 {
		t.Fatalf("layer-granted flier should be 2/2; got %d/%d", p, tg)
	}
	if p, _ := r179PT(gs, ground); p != 1 {
		t.Fatalf("non-flier must be untouched; got power %d", p)
	}
}

// ---------------------------------------------------------------------------
// X-valued deltas — the count is resolved through parseSelfCalcCount, the
// same resolver self_calculated_pt and the count-scaled damage tail use.
// ---------------------------------------------------------------------------

func TestR179_XValuedMassPumpUntilEOT(t *testing.T) {
	gs := r179Game(t)
	a := r179Creature(gs, 0, "A", 1, 1)
	b := r179Creature(gs, 0, "B", 1, 1)
	r179Creature(gs, 1, "Theirs", 1, 1)

	raw := "creatures you control get +x/+x until end of turn, where x is the number of creatures you control"
	if !resolvePTKeywordResidual(gs, a, raw) {
		t.Fatal("X-valued mass pump was not handled")
	}
	// Two creatures under the controller → x = 2 → 1/1 becomes 3/3.
	for _, p := range []*Permanent{a, b} {
		if pw, tg := r179PT(gs, p); pw != 3 || tg != 3 {
			t.Errorf("%s: got %d/%d, want 3/3", p.Card.Name, pw, tg)
		}
	}
	// X is locked at resolution for a one-shot: a creature entering
	// afterwards must not retroactively grow the pump.
	c := r179Creature(gs, 0, "C", 1, 1)
	gs.InvalidateCharacteristicsCache()
	if pw, _ := r179PT(gs, a); pw != 3 {
		t.Errorf("a one-shot X recomputed after resolution: power %d, want 3", pw)
	}
	if pw, _ := r179PT(gs, c); pw != 1 {
		t.Errorf("a creature that entered later was pumped: power %d, want 1", pw)
	}
}

// An X-valued STATIC is the opposite case: the count is a live
// characteristic and must be re-read on every layer pass.
func TestR179_XValuedAttachmentStaticIsLive(t *testing.T) {
	gs := r179Game(t)
	host := r179Creature(gs, 0, "Host", 5, 5)
	aura := addBattlefield(gs, 0, "R179 Weight", 0, 0, "enchantment", "aura")
	aura.AttachedTo = host

	raw := "enchanted creature gets -x/-0, where x is the number of cards in your hand"
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, &Card{Name: "Card A"}, &Card{Name: "Card B"})
	if !resolvePTKeywordResidual(gs, aura, raw) {
		t.Fatal("X-valued attachment static was not handled")
	}
	if pw, tg := r179PT(gs, host); pw != 3 || tg != 5 {
		t.Fatalf("want 3/5 with two cards in hand; got %d/%d", pw, tg)
	}

	gs.Seats[0].Hand = gs.Seats[0].Hand[:0]
	gs.InvalidateCharacteristicsCache()
	if pw, _ := r179PT(gs, host); pw != 5 {
		t.Errorf("static X was snapshotted at registration; power %d, want 5", pw)
	}
}

// ---------------------------------------------------------------------------
// Arm 3 — attachment static ("enchanted/equipped creature gets +N/+M")
// ---------------------------------------------------------------------------

func TestR179_AttachedStaticBuffAndGrant(t *testing.T) {
	gs := r179Game(t)
	host := r179Creature(gs, 0, "Host", 1, 1)
	aura := addBattlefield(gs, 0, "R179 Aura", 0, 0, "enchantment", "aura")
	aura.AttachedTo = host

	if !resolvePTKeywordResidual(gs, aura, "enchanted creature gets +2/+2 and has flying") {
		t.Fatal("attachment static was not handled")
	}
	if p, tg := r179PT(gs, host); p != 3 || tg != 3 {
		t.Fatalf("enchanted creature should be 3/3; got %d/%d", p, tg)
	}
	if !gs.HasKeywordOf(host, "flying") {
		t.Error("enchanted creature did not gain flying")
	}

	// Re-resolving must be idempotent (HandlerID keyed on source+text) and
	// must not double the buff.
	before := len(gs.ContinuousEffects)
	if resolvePTKeywordResidual(gs, aura, "enchanted creature gets +2/+2 and has flying") {
		t.Error("a second identical registration reported a mutation it did not make")
	}
	if len(gs.ContinuousEffects) != before {
		t.Errorf("re-registration added effects: %d → %d", before, len(gs.ContinuousEffects))
	}
	if p, _ := r179PT(gs, host); p != 3 {
		t.Errorf("buff doubled on re-resolution; power %d, want 3", p)
	}
}

func TestR179_AttachmentStaticRefusedWhenUnattached(t *testing.T) {
	gs := r179Game(t)
	r179Creature(gs, 0, "Host", 1, 1)
	aura := addBattlefield(gs, 0, "R179 Loose Aura", 0, 0, "enchantment", "aura")

	if resolvePTKeywordResidual(gs, aura, "equipped creature gets +2/+2") {
		t.Fatal("an unattached aura/equipment must not buff anything")
	}
	if len(gs.ContinuousEffects) != 0 {
		t.Errorf("registered %d effects with nothing attached", len(gs.ContinuousEffects))
	}
}

// Two different clauses on ONE source must not collapse into a single
// effect — the failure registerAnthemPT's "ast-self-buff" key has today.
func TestR179_TwoClausesOnOneSourceDoNotCollapse(t *testing.T) {
	gs := r179Game(t)
	host := r179Creature(gs, 0, "Host", 1, 1)
	aura := addBattlefield(gs, 0, "R179 Aura", 0, 0, "enchantment", "aura")
	aura.AttachedTo = host

	if !resolvePTKeywordResidual(gs, aura, "enchanted creature gets +2/+0") {
		t.Fatal("first clause not handled")
	}
	if !resolvePTKeywordResidual(gs, aura, "enchanted creature gets +0/+3") {
		t.Fatal("second clause not handled")
	}
	if p, tg := r179PT(gs, host); p != 3 || tg != 4 {
		t.Fatalf("both clauses should apply (1/1 +2/+0 +0/+3 = 3/4); got %d/%d", p, tg)
	}
}

// ---------------------------------------------------------------------------
// Arm 3b — durationless mass statics
// ---------------------------------------------------------------------------

func TestR179_DurationlessMassStaticIsLive(t *testing.T) {
	gs := r179Game(t)
	src := r179Creature(gs, 0, "Night of Souls", 0, 0)
	mine := r179Creature(gs, 0, "Mine", 2, 2)
	theirs := r179Creature(gs, 1, "Theirs", 2, 2)

	if !resolvePTKeywordResidual(gs, src, "all creatures get -1/-1") {
		t.Fatal("durationless mass static was not handled")
	}
	for _, p := range []*Permanent{mine, theirs} {
		if pw, tg := r179PT(gs, p); pw != 1 || tg != 1 {
			t.Errorf("%s: got %d/%d, want 1/1", p.Card.Name, pw, tg)
		}
	}
	// A static applies to creatures that enter AFTER it — the opposite of
	// the one-shot snapshot.
	later := r179Creature(gs, 1, "Later", 3, 3)
	gs.InvalidateCharacteristicsCache()
	if pw, _ := r179PT(gs, later); pw != 2 {
		t.Errorf("static did not reach a later arrival: power %d, want 2", pw)
	}

	// It must NOT wear off at cleanup — it has no turn clock.
	ScanExpiredDurations(gs, "ending", "cleanup")
	if pw, _ := r179PT(gs, mine); pw != 1 {
		t.Errorf("a static anthem expired at end of turn: power %d, want 1", pw)
	}

	// It must end when the source leaves the battlefield.
	gs.UnregisterContinuousEffectsForPermanent(src)
	gs.InvalidateCharacteristicsCache()
	if pw, _ := r179PT(gs, mine); pw != 2 {
		t.Errorf("static anthem outlived its source: power %d, want 2", pw)
	}
}

// A durationless static whose source is NOT a battlefield permanent (an
// instant resolving through a synthetic Permanent) must be refused: a
// permanent-duration effect keyed to a source that never leaves play
// would never expire.
func TestR179_DurationlessStaticRefusedOffBattlefield(t *testing.T) {
	gs := r179Game(t)
	r179Creature(gs, 0, "Mine", 2, 2)
	synthetic := &Permanent{
		Card:       &Card{Name: "Some Sorcery", Types: []string{"sorcery"}},
		Controller: 0, Owner: 0,
		Counters: map[string]int{}, Flags: map[string]int{},
	}
	if resolvePTKeywordResidual(gs, synthetic, "all creatures get -1/-1") {
		t.Fatal("registered a permanent static from a source that is not on the battlefield")
	}
	if len(gs.ContinuousEffects) != 0 {
		t.Errorf("registered %d effects from an off-battlefield source", len(gs.ContinuousEffects))
	}
}

// The static subject's keyword filter is read off the IN-PROGRESS
// characteristics, so a layer-6 grant feeds a layer-7c anthem — and the
// predicate must not re-enter the layer computation it runs inside.
func TestR179_StaticKeywordFilterReadsInProgressChars(t *testing.T) {
	gs := r179Game(t)
	src := r179Creature(gs, 0, "Lord", 0, 0)
	flier := r179Creature(gs, 0, "Granted Flier", 1, 1)
	ground := r179Creature(gs, 0, "Ground", 1, 1)

	registerKeywordGrant(gs, src, "flying", "r179-test-static-grant",
		func(_ *GameState, t *Permanent) bool { return t == flier })

	if !resolvePTKeywordResidual(gs, src, "other creatures you control with flying get +1/+1") {
		t.Fatal("keyword-filtered static anthem was not handled")
	}
	if pw, tg := r179PT(gs, flier); pw != 2 || tg != 2 {
		t.Fatalf("layer-granted flier should be 2/2; got %d/%d", pw, tg)
	}
	if pw, _ := r179PT(gs, ground); pw != 1 {
		t.Errorf("non-flier was buffed: power %d, want 1", pw)
	}
	if pw, _ := r179PT(gs, src); pw != 0 {
		t.Errorf("'other' did not exclude the source: power %d, want 0", pw)
	}
}

// ---------------------------------------------------------------------------
// Arm 4 — gated self keyword grant ("this creature has X as long as Y")
// ---------------------------------------------------------------------------

// The required conditional test: OFF when the condition is false. An
// ignored condition is the failure mode that shipped here for weeks, so
// the off-state is the assertion that matters, not the on-state.
func TestR179_ConditionalGrantIsOffWhenConditionFalse(t *testing.T) {
	gs := r179Game(t)
	c := r179Creature(gs, 0, "Watcher", 2, 2)
	c.Tapped = true // condition "as long as it's untapped" is FALSE

	raw := "this creature has hexproof as long as it's untapped"
	if !resolvePTKeywordResidual(gs, c, raw) {
		t.Fatal("gated self grant was not handled")
	}
	if gs.HasKeywordOf(c, "hexproof") {
		t.Fatal("the gate was ignored: hexproof is live while the creature is TAPPED")
	}

	// And it switches on when the condition becomes true — the gate is
	// live per layer pass, not snapshotted at registration.
	c.Tapped = false
	gs.InvalidateCharacteristicsCache()
	if !gs.HasKeywordOf(c, "hexproof") {
		t.Error("gate did not switch on once the creature untapped")
	}

	// ...and back off again.
	c.Tapped = true
	gs.InvalidateCharacteristicsCache()
	if gs.HasKeywordOf(c, "hexproof") {
		t.Error("gate is one-way: hexproof stayed on after re-tapping")
	}
}

// r178 refuses a compound gate rather than guessing which half to honour.
// Honour that boundary: refuse the clause outright.
func TestR179_CompoundGateIsRefused(t *testing.T) {
	gs := r179Game(t)
	c := r179Creature(gs, 0, "Watcher", 2, 2)

	for _, raw := range []string{
		"this creature has flying as long as it's untapped and you control a blue creature",
		"this creature has flying as long as it's untapped or you control a blue creature",
	} {
		if resolvePTKeywordResidual(gs, c, raw) {
			t.Errorf("compound gate was answered rather than refused: %q", raw)
		}
	}
	if len(gs.ContinuousEffects) != 0 {
		t.Errorf("a refused compound gate still registered %d effects", len(gs.ContinuousEffects))
	}
}

// ---------------------------------------------------------------------------
// Arm 5 — "until your next turn"
// ---------------------------------------------------------------------------

func TestR179_UntilYourNextTurnSurvivesThisTurnAndExpiresLater(t *testing.T) {
	gs := r179Game(t)
	src := r179Creature(gs, 0, "Caster", 1, 1)
	theirs := r179Creature(gs, 1, "Theirs", 3, 3)

	if !resolvePTKeywordResidual(gs, src, "creatures your opponents control get -1/-0 until your next turn") {
		t.Fatal("until-your-next-turn debuff was not handled")
	}
	if p, _ := r179PT(gs, theirs); p != 2 {
		t.Fatalf("want power 2; got %d", p)
	}

	// It must NOT wear off at this turn's cleanup.
	ScanExpiredDurations(gs, "ending", "cleanup")
	if p, _ := r179PT(gs, theirs); p != 2 {
		t.Fatalf("until-your-next-turn effect expired at end of turn; got power %d, want 2", p)
	}

	// Nor at the opponent's untap step.
	gs.Turn = 2
	gs.Active = 1
	ScanExpiredDurations(gs, "beginning", "untap")
	if p, _ := r179PT(gs, theirs); p != 2 {
		t.Fatalf("expired on the OPPONENT's untap step; got power %d, want 2", p)
	}

	// It expires at the controller's own next untap step.
	gs.Turn = 3
	gs.Active = 0
	ScanExpiredDurations(gs, "beginning", "untap")
	if p, _ := r179PT(gs, theirs); p != 3 {
		t.Fatalf("until-your-next-turn effect never expired; got power %d, want 3", p)
	}
}

// ---------------------------------------------------------------------------
// Refusals — recognized wording that cannot be executed must return FALSE
// and leave the board untouched, so the node stays on the census.
// ---------------------------------------------------------------------------

func TestR179_RefusesWhatItCannotExecute(t *testing.T) {
	refusals := []string{
		// X-valued deltas whose count phrase this engine cannot resolve,
		// and X with no definition at all.
		"target creature gets +x/-x until end of turn",
		"creatures you control get +x/+x until end of turn, where x is the greatest power among creatures you control",
		"until end of turn, creatures you control gain flying and get +x/+x, where x is your devotion to white",
		"this creature gets -1/-1 for each card in your hand",
		// Replacement / cost / choice semantics.
		"that creature gets -6/-6 until end of turn instead",
		"that creature gets an additional +4/+4 until end of turn unless any player pays {2}",
		"that creature's controller may have target creature of their choice get -3/-3 until end of turn",
		"until end of turn, this creature gets -1/-1 and gains your choice of flying, vigilance, deathtouch, or haste",
		// Other primitives riding along.
		"that creature enters with an additional +1/+1 counter on it",
		"enchanted creature gets -5/-0 and loses all abilities",
		"until end of turn, this creature becomes a dragon, gets +5/+3, and gains flying and trample",
		"equipped creature gets +2/+2 and can't block",
		"until end of turn, target creature gets +2/+0 and gains \"when this creature dies, return it to the battlefield tapped under its owner's control.\"",
		"this creature perpetually gets +1/+0",
		"target creature gets +0/+2 for as long as this artifact remains tapped",
		// Durationless SINGLE-TARGET: no guarantee this is a static, so a
		// permanent-duration registration could never expire.
		"target creature you control gets +1/+0",
		"target creature gets +2/+2",
		// Unmodelled subjects.
		"creatures attacking you get -1/-0",
		"each creature that blocked this turn gets -1/-1 until end of turn",
		"creatures with no abilities get +2/+2",
	}
	for _, raw := range refusals {
		gs := r179Game(t)
		src := r179Creature(gs, 0, "Src", 2, 2)
		host := r179Creature(gs, 0, "Host", 2, 2)
		opp := r179Creature(gs, 1, "Opp", 2, 2)
		src.AttachedTo = host
		snap := func() string {
			var b strings.Builder
			for _, p := range []*Permanent{src, host, opp} {
				pw, tg := r179PT(gs, p)
				b.WriteString(strconv.Itoa(pw) + "/" + strconv.Itoa(tg) + " ")
			}
			return b.String()
		}
		before := snap()
		if resolvePTKeywordResidual(gs, src, raw) {
			t.Errorf("claimed to handle an inexecutable clause: %q", raw)
		}
		if after := snap(); after != before {
			t.Errorf("mutated state while refusing %q: %s → %s", raw, before, after)
		}
		if len(gs.ContinuousEffects) != 0 {
			t.Errorf("registered continuous effects while refusing %q", raw)
		}
	}
}

// No legal subject on the board → nothing to mutate → false, not a
// reassuring log line.
func TestR179_EmptyBoardIsRefusedNotLogged(t *testing.T) {
	gs := r179Game(t)
	src := addBattlefield(gs, 0, "Sorcery Source", 0, 0, "sorcery")
	if resolvePTKeywordResidual(gs, src, "creatures you control get +1/+1 until end of turn") {
		t.Fatal("reported success with no creature on the battlefield")
	}
}

// ---------------------------------------------------------------------------
// Corpus coverage census
// ---------------------------------------------------------------------------

// TestR179_WorklistCoverage reports how much of the real residual corpus
// this file decomposes. It is a measurement, not a gate — but it fails if
// coverage collapses, which is the signal that a refactor silently
// narrowed a regex.
func TestR179_WorklistCoverage(t *testing.T) {
	path := ""
	for _, cand := range []string{"WORKLIST.txt", "../../WORKLIST.txt"} {
		if _, err := os.Stat(cand); err == nil {
			path = cand
			break
		}
	}
	if path == "" {
		t.Skip("WORKLIST.txt not present in this checkout")
	}
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		t.Skip(err.Error())
	}
	defer f.Close()

	var totalNodes, totalTexts, hitNodes, hitTexts int
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		parts := strings.SplitN(sc.Text(), "\t", 3)
		if len(parts) != 3 {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil {
			continue
		}
		totalNodes += n
		totalTexts++
		if _, ok := parsePTKeywordClause(parts[2]); ok {
			hitNodes += n
			hitTexts++
		}
	}
	t.Logf("r179 coverage: %d/%d nodes (%.1f%%), %d/%d distinct texts",
		hitNodes, totalNodes, 100*float64(hitNodes)/float64(totalNodes), hitTexts, totalTexts)
	if hitNodes < 80 {
		t.Errorf("coverage collapsed to %d nodes — a regex narrowed silently", hitNodes)
	}
}
