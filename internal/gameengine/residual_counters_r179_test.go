package gameengine

// Regressions for residual_counters_r179.go — the counters family of
// resolveResidualByText.
//
// Every test here was CALIBRATED: the arm it exercises was commented out, the
// test confirmed RED, the arm restored, the test confirmed GREEN. An
// uncalibrated test is not evidence. The calibration list lives in NOTES.md.
//
// Two classes of assertion:
//
//   - MUTATION: the body is executed and the counters land where the card
//     says, through PutCountersTriggered so §616 doublers and the
//     counter_placed trigger both see them.
//   - REFUSAL: the body is recognizable but not executable, so the function
//     returns false AND leaves the board untouched. A refusal that quietly
//     mutated would be worse than either outcome.

import (
	"math/rand"
	"testing"
)

// ---------------------------------------------------------------------------
// Fixture
// ---------------------------------------------------------------------------

// newCounterResidualGame builds a two-seat board with a named source on seat
// 0, two friendly creatures and one attacking opponent creature. Seat 0 is
// active. No doublers: individual tests install those.
func newCounterResidualGame(t *testing.T, srcName string) (*GameState, *Permanent) {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(1)), nil)
	gs.Active = 0
	src := addCreature(gs, 0, srcName, 2, 2)
	return gs, src
}

func counterOf(p *Permanent, kind string) int {
	if p == nil || p.Counters == nil {
		return 0
	}
	return p.Counters[kind]
}

// snapshotCounters totals every counter on every permanent plus the player
// counters, so a refusal test can prove nothing moved anywhere.
func snapshotCounters(gs *GameState) int {
	total := 0
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		total += s.PoisonCounters
		if s.Flags != nil {
			total += s.Flags["rad_counters"] + s.Flags["experience_counters"]
		}
		for _, p := range s.Battlefield {
			if p == nil {
				continue
			}
			for _, v := range p.Counters {
				total += v
			}
		}
	}
	return total
}

// ---------------------------------------------------------------------------
// ARM: put on self
// ---------------------------------------------------------------------------

func TestCountersResidual_PutOnSelf(t *testing.T) {
	for _, body := range []string{
		"put a +1/+1 counter on this creature",
		"put a +1/+1 counter on ~",
		"put a +1/+1 counter on this permanent",
		"put a +1/+0 counter on this creature",
	} {
		gs, src := newCounterResidualGame(t, "Self Grower")
		if !resolveCountersResidual(gs, src, body) {
			t.Fatalf("%q: want handled, got refused", body)
		}
		if counterOf(src, "+1/+1")+counterOf(src, "+1/+0") != 1 {
			t.Errorf("%q: source counters = %v, want exactly one", body, src.Counters)
		}
	}
}

func TestCountersResidual_PutTwoOnSelf(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Self Grower")
	if !resolveCountersResidual(gs, src, "put two +1/+1 counters on this creature") {
		t.Fatal("want handled")
	}
	if got := counterOf(src, "+1/+1"); got != 2 {
		t.Errorf("+1/+1 = %d, want 2", got)
	}
}

// The parser emits the card's own (partial) name where "~" would go:
// "put a double strike counter on mai", "put two +1/+1 counters and a flying
// counter on ~ blake". A subject that literally spells part of the source's
// printed name is a self-reference.
func TestCountersResidual_PutOnSelfByName(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Mai, Expert Shootist")
	if !resolveCountersResidual(gs, src, "put a double strike counter on mai") {
		t.Fatal("want handled")
	}
	if got := counterOf(src, "double strike"); got != 1 {
		t.Errorf("double strike counter = %d, want 1 (counters=%v)", got, src.Counters)
	}
}

func TestCountersResidual_PutOnSelfTildeName(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Blake, Ruthless Director")
	if !resolveCountersResidual(gs, src, "put two +1/+1 counters and a flying counter on ~ blake") {
		t.Fatal("want handled")
	}
	if got := counterOf(src, "+1/+1"); got != 2 {
		t.Errorf("+1/+1 = %d, want 2", got)
	}
	if got := counterOf(src, "flying"); got != 1 {
		t.Errorf("flying counter = %d, want 1", got)
	}
}

// ---------------------------------------------------------------------------
// ARM: put — multi-kind spec on a picked target
// ---------------------------------------------------------------------------

func TestCountersResidual_PutMultiKindOnTarget(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Buff Giver")
	mine := addCreature(gs, 0, "Attacker", 1, 1)
	mine.Flags["attacking"] = 1

	if !resolveCountersResidual(gs, src, "put two +1/+1 counters and a flying counter on target attacking creature") {
		t.Fatal("want handled")
	}
	if got := counterOf(mine, "+1/+1"); got != 2 {
		t.Errorf("+1/+1 on attacker = %d, want 2", got)
	}
	if got := counterOf(mine, "flying"); got != 1 {
		t.Errorf("flying counter on attacker = %d, want 1", got)
	}
}

func TestCountersResidual_PutThreeKeywordKinds(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Keyword Giver")
	mine := addCreature(gs, 0, "Recipient", 1, 1)

	if !resolveCountersResidual(gs, src,
		"put a flying counter, a deathtouch counter, and a lifelink counter on target creature") {
		t.Fatal("want handled")
	}
	for _, k := range []string{"flying", "deathtouch", "lifelink"} {
		if got := counterOf(mine, k); got != 1 {
			t.Errorf("%s counter on recipient = %d, want 1 (counters=%v)", k, got, mine.Counters)
		}
	}
}

// A beneficial put on an UNQUALIFIED "target creature" must not pump the
// opponent's best threat. The engine's neutral single-target policy scores an
// opponent's permanent by power and the controller's own by negative
// toughness, so without the beneficial-intent override this lands on the
// opponent.
func TestCountersResidual_BeneficialPutPrefersOwnSide(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Buff Giver")
	mine := addCreature(gs, 0, "My Weenie", 1, 1)
	theirs := addCreature(gs, 1, "Their Fatty", 7, 7)

	if !resolveCountersResidual(gs, src, "put a +1/+1 counter and a trample counter on target creature") {
		t.Fatal("want handled")
	}
	if counterOf(theirs, "+1/+1") != 0 {
		t.Errorf("a +1/+1 put must not land on the opponent's creature (counters=%v)", theirs.Counters)
	}
	if counterOf(mine, "+1/+1") != 1 && counterOf(src, "+1/+1") != 1 {
		t.Errorf("+1/+1 landed on neither own creature: mine=%v src=%v", mine.Counters, src.Counters)
	}
}

// A punishing kind (stun) on an unqualified target goes the other way.
func TestCountersResidual_HarmfulPutTargetsOpponent(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Stunner")
	mine := addCreature(gs, 0, "My Weenie", 1, 1)
	theirs := addCreature(gs, 1, "Their Fatty", 7, 7)

	if !resolveCountersResidual(gs, src, "put three stun counters on target creature") {
		t.Fatal("want handled")
	}
	if got := counterOf(theirs, "stun"); got != 3 {
		t.Errorf("stun on opponent creature = %d, want 3", got)
	}
	if counterOf(mine, "stun") != 0 || counterOf(src, "stun") != 0 {
		t.Errorf("stun must not land on our own creatures")
	}
}

// ---------------------------------------------------------------------------
// ARM: put — fan-out subjects
// ---------------------------------------------------------------------------

func TestCountersResidual_PutOnEachCreatureYouControl(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Team Pump")
	a := addCreature(gs, 0, "A", 1, 1)
	b := addCreature(gs, 0, "B", 2, 2)
	theirs := addCreature(gs, 1, "Theirs", 3, 3)

	if !resolveCountersResidual(gs, src, "put a +1/+1 counter on each creature you control") {
		t.Fatal("want handled")
	}
	for _, p := range []*Permanent{src, a, b} {
		if got := counterOf(p, "+1/+1"); got != 1 {
			t.Errorf("%s +1/+1 = %d, want 1", p.Card.Name, got)
		}
	}
	if counterOf(theirs, "+1/+1") != 0 {
		t.Errorf("opponent creature must not get a counter from 'each creature you control'")
	}
}

func TestCountersResidual_PutOnEachOtherCreatureYouControl(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Lord")
	a := addCreature(gs, 0, "A", 1, 1)

	if !resolveCountersResidual(gs, src, "put a +1/+1 counter on each other creature you control") {
		t.Fatal("want handled")
	}
	if got := counterOf(a, "+1/+1"); got != 1 {
		t.Errorf("other creature +1/+1 = %d, want 1", got)
	}
	if got := counterOf(src, "+1/+1"); got != 0 {
		t.Errorf("'each OTHER' must exclude the source, got %d on it", got)
	}
}

// ---------------------------------------------------------------------------
// ARM: put — "your choice of" option list
// ---------------------------------------------------------------------------

func TestCountersResidual_PutYourChoiceTakesFirstOption(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Chooser")
	if !resolveCountersResidual(gs, src,
		"put your choice of a reach counter, a vigilance counter, or a trample counter on this creature") {
		t.Fatal("want handled")
	}
	if got := counterOf(src, "reach"); got != 1 {
		t.Errorf("reach counter = %d, want 1 (counters=%v)", got, src.Counters)
	}
	if counterOf(src, "vigilance")+counterOf(src, "trample") != 0 {
		t.Errorf("exactly one option should be taken, got %v", src.Counters)
	}
}

// ---------------------------------------------------------------------------
// §616 doubler chain + counter_placed trigger
// ---------------------------------------------------------------------------

// The canonical-helper-bypass regression: a put from this file must go
// through PutCountersTriggered, so Doubling Season actually doubles it. A raw
// perm.AddCounter would leave this at 1.
func TestCountersResidual_PutRoutesThroughDoublerChain(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Self Grower")
	addDoublerSource(gs, 0, "Doubling Season", RegisterDoublingSeason)

	if !resolveCountersResidual(gs, src, "put a +1/+1 counter on this creature") {
		t.Fatal("want handled")
	}
	if got := counterOf(src, "+1/+1"); got != 2 {
		t.Errorf("+1/+1 under Doubling Season = %d, want 2 (doubler bypassed?)", got)
	}
}

func TestCountersResidual_PutFiresCounterPlaced(t *testing.T) {
	prev := TriggerHook
	defer func() { TriggerHook = prev }()
	fired := 0
	TriggerHook = func(gs *GameState, ev string, ctx map[string]interface{}) {
		if ev == "counter_placed" {
			fired++
		}
	}
	gs, src := newCounterResidualGame(t, "Self Grower")
	if !resolveCountersResidual(gs, src, "put a +1/+1 counter on this creature") {
		t.Fatal("want handled")
	}
	if fired == 0 {
		t.Fatal("a residual put must fire counter_placed (payoffs read it)")
	}
}

// A doubler that CANCELS the put means nothing landed — which is not a
// mutation, so the arm must report false rather than claiming success.
func TestCountersResidual_CancelledPutReportsFalse(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Self Grower")
	// Solemnity-shaped cancel: a would_put_counter replacement that
	// suppresses the placement entirely (§614.5).
	gs.RegisterReplacement(&ReplacementEffect{
		EventType:      "would_put_counter",
		HandlerID:      "test:solemnity_cancel",
		SourcePerm:     nil,
		ControllerSeat: 0,
		Category:       CategoryOther,
		Applies:        func(gs *GameState, ev *ReplEvent) bool { return true },
		ApplyFn:        func(gs *GameState, ev *ReplEvent) { ev.Cancelled = true },
	})
	if resolveCountersResidual(gs, src, "put a +1/+1 counter on this creature") {
		t.Fatal("a fully cancelled put mutated nothing — must return false")
	}
	if got := counterOf(src, "+1/+1"); got != 0 {
		t.Errorf("+1/+1 = %d, want 0", got)
	}
}

// ---------------------------------------------------------------------------
// ARM: proliferate
// ---------------------------------------------------------------------------

func TestCountersResidual_Proliferate(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Proliferator")
	mine := addCreature(gs, 0, "Grower", 1, 1)
	mine.Counters["+1/+1"] = 2

	if !resolveCountersResidual(gs, src, "proliferate") {
		t.Fatal("want handled")
	}
	if got := counterOf(mine, "+1/+1"); got != 3 {
		t.Errorf("+1/+1 after one proliferate = %d, want 3", got)
	}
}

func TestCountersResidual_ProliferateTwice(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Proliferator")
	mine := addCreature(gs, 0, "Grower", 1, 1)
	mine.Counters["+1/+1"] = 2

	if !resolveCountersResidual(gs, src, "proliferate twice") {
		t.Fatal("want handled")
	}
	if got := counterOf(mine, "+1/+1"); got != 4 {
		t.Errorf("+1/+1 after proliferate twice = %d, want 4", got)
	}
}

func TestCountersResidual_ProliferateNTimes(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Proliferator")
	mine := addCreature(gs, 0, "Grower", 1, 1)
	mine.Counters["+1/+1"] = 1

	if !resolveCountersResidual(gs, src, "proliferate three times") {
		t.Fatal("want handled")
	}
	if got := counterOf(mine, "+1/+1"); got != 4 {
		t.Errorf("+1/+1 after proliferate 3x = %d, want 4", got)
	}
}

// Nothing on the board carries a counter → zero choices → a legal no-op, and
// a no-op is not a mutation.
func TestCountersResidual_ProliferateNothingToDoIsFalse(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Proliferator")
	if resolveCountersResidual(gs, src, "proliferate") {
		t.Fatal("proliferate with no counters on the board mutated nothing — must return false")
	}
}

// ---------------------------------------------------------------------------
// ARM: double
// ---------------------------------------------------------------------------

func TestCountersResidual_DoubleCountersOnSelf(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Doubler")
	src.Counters["+1/+1"] = 3

	if !resolveCountersResidual(gs, src, "double the number of +1/+1 counters on this creature") {
		t.Fatal("want handled")
	}
	if got := counterOf(src, "+1/+1"); got != 6 {
		t.Errorf("+1/+1 after doubling = %d, want 6", got)
	}
}

func TestCountersResidual_DoubleWithNoCountersIsFalse(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Doubler")
	if resolveCountersResidual(gs, src, "double the number of +1/+1 counters on this creature") {
		t.Fatal("doubling zero counters mutated nothing — must return false")
	}
}

// ---------------------------------------------------------------------------
// ARM: remove
// ---------------------------------------------------------------------------

func TestCountersResidual_RemoveAllCountersFromTarget(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Wiper")
	theirs := addCreature(gs, 1, "Loaded", 2, 2)
	theirs.Counters["+1/+1"] = 4
	theirs.Counters["charge"] = 2

	if !resolveCountersResidual(gs, src, "remove all counters from target permanent") {
		t.Fatal("want handled")
	}
	if counterOf(theirs, "+1/+1") != 0 || counterOf(theirs, "charge") != 0 {
		t.Errorf("remove-all left counters behind: %v", theirs.Counters)
	}
}

func TestCountersResidual_RemoveAllCountersFromSelf(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Self Wiper")
	src.Counters["+1/+1"] = 2
	src.Counters["time"] = 3

	if !resolveCountersResidual(gs, src, "remove all counters from this creature") {
		t.Fatal("want handled")
	}
	if counterOf(src, "+1/+1") != 0 || counterOf(src, "time") != 0 {
		t.Errorf("remove-all left counters behind: %v", src.Counters)
	}
}

func TestCountersResidual_RemoveUpToNCountersCapsAtN(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Shaver")
	theirs := addCreature(gs, 1, "Loaded", 2, 2)
	theirs.Counters["+1/+1"] = 5

	if !resolveCountersResidual(gs, src, "remove up to three counters from target permanent") {
		t.Fatal("want handled")
	}
	if got := counterOf(theirs, "+1/+1"); got != 2 {
		t.Errorf("+1/+1 after removing up to three = %d, want 2", got)
	}
}

func TestCountersResidual_RemoveNamedKindOnly(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Charge Shaver")
	art := addCreature(gs, 1, "Artifact Thing", 0, 0)
	art.Card.Types = []string{"artifact"}
	art.Counters["charge"] = 4
	art.Counters["+1/+1"] = 2

	if !resolveCountersResidual(gs, src, "remove up to four charge counters from target noncreature artifact") {
		t.Fatal("want handled")
	}
	if got := counterOf(art, "charge"); got != 0 {
		t.Errorf("charge after removal = %d, want 0", got)
	}
	if got := counterOf(art, "+1/+1"); got != 2 {
		t.Errorf("a named-kind removal must not touch other kinds, +1/+1 = %d, want 2", got)
	}
}

// Removal must NOT be amplified by a counter doubler — a doubler on a removal
// would be the mirror image of the canonical-helper-bypass bug.
func TestCountersResidual_RemovalIgnoresDoublers(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Shaver")
	addDoublerSource(gs, 0, "Doubling Season", RegisterDoublingSeason)
	src.Counters["+1/+1"] = 4

	if !resolveCountersResidual(gs, src, "remove two +1/+1 counters from this creature") {
		t.Fatal("want handled")
	}
	if got := counterOf(src, "+1/+1"); got != 2 {
		t.Errorf("+1/+1 after removing two under Doubling Season = %d, want 2", got)
	}
}

func TestCountersResidual_RemoveFromCounterlessIsFalse(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Wiper")
	addCreature(gs, 1, "Clean", 2, 2)
	if resolveCountersResidual(gs, src, "remove all counters from target permanent") {
		t.Fatal("removing from a counterless board mutated nothing — must return false")
	}
}

// ---------------------------------------------------------------------------
// ARM: move
// ---------------------------------------------------------------------------

func TestCountersResidual_MoveCounterFromSourceOntoAnother(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Donor")
	src.Counters["+1/+1"] = 3
	dst := addCreature(gs, 0, "Recipient", 1, 1)

	if !resolveCountersResidual(gs, src, "move one or more counters from ~ onto another target permanent you control") {
		t.Fatal("want handled")
	}
	if got := counterOf(src, "+1/+1"); got != 0 {
		t.Errorf("origin +1/+1 = %d, want 0", got)
	}
	if got := counterOf(dst, "+1/+1"); got != 3 {
		t.Errorf("destination +1/+1 = %d, want 3", got)
	}
}

// A move's PUT half is a real placement, so the destination's doubler applies
// while the origin loses exactly what the card says.
func TestCountersResidual_MovePutHalfRoutesThroughDoubler(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Donor")
	addDoublerSource(gs, 0, "Doubling Season", RegisterDoublingSeason)
	src.Counters["+1/+1"] = 2
	addCreature(gs, 0, "Recipient", 1, 1)

	if !resolveCountersResidual(gs, src, "move one or more counters from ~ onto another target permanent you control") {
		t.Fatal("want handled")
	}
	if got := counterOf(src, "+1/+1"); got != 0 {
		t.Errorf("origin must lose exactly its counters, +1/+1 = %d, want 0", got)
	}
	// The destination is whichever "another permanent you control" the
	// engine's own target policy chose; what this pins is that the PUT half
	// went through the §616 chain, so the 2 moved counters landed as 4.
	landed := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p != nil && p != src {
			landed += counterOf(p, "+1/+1")
		}
	}
	if landed != 4 {
		t.Errorf("counters landed on the destination = %d, want 4 (2 moved, doubled by Doubling Season)", landed)
	}
}

func TestCountersResidual_MoveWithNothingToMoveIsFalse(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Donor")
	addCreature(gs, 0, "Recipient", 1, 1)
	if resolveCountersResidual(gs, src, "move one or more counters from ~ onto another target permanent you control") {
		t.Fatal("a move with no counters on the origin mutated nothing — must return false")
	}
}

// ---------------------------------------------------------------------------
// ARM: player counters
// ---------------------------------------------------------------------------

func TestCountersResidual_YouGetPoisonCounters(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Self Poisoner")
	if !resolveCountersResidual(gs, src, "you get two poison counters") {
		t.Fatal("want handled")
	}
	if got := gs.Seats[0].PoisonCounters; got != 2 {
		t.Errorf("seat 0 poison = %d, want 2", got)
	}
	if got := gs.Seats[1].PoisonCounters; got != 0 {
		t.Errorf("'you' must not reach seat 1, got %d", got)
	}
}

func TestCountersResidual_EachPlayerGetsRadCounter(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Irradiator")
	if !resolveCountersResidual(gs, src, "each player gets a rad counter") {
		t.Fatal("want handled")
	}
	for i := range gs.Seats {
		if got := gs.Seats[i].Flags["rad_counters"]; got != 1 {
			t.Errorf("seat %d rad = %d, want 1", i, got)
		}
	}
}

func TestCountersResidual_EachOpponentGetsRadCounters(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Irradiator")
	if !resolveCountersResidual(gs, src, "each opponent gets two rad counters") {
		t.Fatal("want handled")
	}
	if got := gs.Seats[1].Flags["rad_counters"]; got != 2 {
		t.Errorf("seat 1 rad = %d, want 2", got)
	}
	if got := gs.Seats[0].Flags["rad_counters"]; got != 0 {
		t.Errorf("'each opponent' must not reach the controller, got %d", got)
	}
}

// ---------------------------------------------------------------------------
// REFUSALS
// ---------------------------------------------------------------------------

// "instead" marks a §614 replacement. Executing it as a one-shot would ADD
// counters on top of a placement that already happened unreplaced.
func TestCountersResidual_RefusesInsteadWordings(t *testing.T) {
	for _, body := range []string{
		"put two +1/+1 counters on this creature instead",
		// This one is the guard's reason to exist: "~ instead" satisfies the
		// "~ <name fragment>" self-subject rule, so without the "instead"
		// gate the body executes and adds counters on top of the placement
		// the replacement was supposed to REPLACE.
		"put two +1/+1 counters on ~ instead",
		"put two +1/+1 counters on it instead",
		"put three +1/+1 counters on this creature instead",
		"put two +1/+1 counters on each creature you control instead",
		"proliferate twice instead",
		"double the number of +1/+1 counters on that creature instead",
	} {
		gs, src := newCounterResidualGame(t, "Replacer")
		src.Counters["+1/+1"] = 1
		mine := addCreature(gs, 0, "Other", 1, 1)
		mine.Counters["+1/+1"] = 1
		before := snapshotCounters(gs)
		if resolveCountersResidual(gs, src, body) {
			t.Errorf("%q: an 'instead' replacement must be refused, not executed", body)
		}
		if after := snapshotCounters(gs); after != before {
			t.Errorf("%q: refused body still mutated counters (%d → %d)", body, before, after)
		}
	}
}

// Antecedent pronouns: the referent was fixed by the clause the parser threw
// away and the engine carries no trigger-antecedent state here.
func TestCountersResidual_RefusesAntecedentPronouns(t *testing.T) {
	for _, body := range []string{
		"put a +1/+1 counter on it",
		"put two +1/+1 counters on it",
		"put a stun counter on it",
		"put three stun counters on it",
		"put a +1/+1 counter on that creature",
		"put a stun counter on each of those creatures",
		"remove all counters from that creature",
		"put an additional +1/+1 counter on that land",
	} {
		gs, src := newCounterResidualGame(t, "Pronoun Card")
		src.Counters["+1/+1"] = 1
		before := snapshotCounters(gs)
		if resolveCountersResidual(gs, src, body) {
			t.Errorf("%q: antecedent pronoun must be refused", body)
		}
		if after := snapshotCounters(gs); after != before {
			t.Errorf("%q: refused body still mutated counters (%d → %d)", body, before, after)
		}
	}
}

// Amounts whose value lived in the discarded clause.
func TestCountersResidual_RefusesBackreferencedAmounts(t *testing.T) {
	for _, body := range []string{
		"put that many charge counters on this artifact",
		"put that many valor counters on this creature",
		"put twice x stun counters on it",
		"put a number of +1/+1 counters equal to ~'s power on another target creature you control",
		"put that many plus one of each of those kinds of counters on that permanent",
	} {
		gs, src := newCounterResidualGame(t, "Backref Card")
		before := snapshotCounters(gs)
		if resolveCountersResidual(gs, src, body) {
			t.Errorf("%q: back-referenced amount must be refused", body)
		}
		if after := snapshotCounters(gs); after != before {
			t.Errorf("%q: refused body still mutated counters", body)
		}
	}
}

// Compound bodies are refused structurally: every pattern is anchored and the
// subject whitelist is closed, so a trailing clause fails the match. Executing
// only the counter half would silently drop the rest of the card.
func TestCountersResidual_RefusesCompoundBodies(t *testing.T) {
	for _, body := range []string{
		"put a +1/+1 counter on this creature and you gain 1 life",
		"put a +1/+1 counter on ~. then you may exile a card from a graveyard",
		"put two +1/+1 counters on this land. then you may have it become a 0/0 elemental creature until end of turn",
		"remove a hope counter from this enchantment. if you do, draw a card. then if this enchantment has no hope counters on it, sacrifice it and you gain 4 life",
		"put a +1/+1 counter and a counter from among flying, first strike, lifelink, or vigilance on it",
	} {
		gs, src := newCounterResidualGame(t, "Compound Card")
		src.Counters["hope"] = 2
		before := snapshotCounters(gs)
		if resolveCountersResidual(gs, src, body) {
			t.Errorf("%q: compound body must be refused", body)
		}
		if after := snapshotCounters(gs); after != before {
			t.Errorf("%q: refused body still mutated counters", body)
		}
	}
}

// "X" with no resolvable value must refuse rather than floor to 1.
func TestCountersResidual_RefusesUnresolvableX(t *testing.T) {
	gs, src := newCounterResidualGame(t, "X Card")
	if resolveCountersResidual(gs, src, "put up to x +1/+0 counters on this creature") {
		t.Fatal("X with no value must be refused, not floored to 1")
	}
	if counterOf(src, "+1/+0") != 0 {
		t.Errorf("counters placed despite unresolvable X: %v", src.Counters)
	}
}

func TestCountersResidual_ResolvesXFromFlags(t *testing.T) {
	gs, src := newCounterResidualGame(t, "X Card")
	gs.Flags["x"] = 3
	if !resolveCountersResidual(gs, src, "put up to x +1/+0 counters on this creature") {
		t.Fatal("want handled once X is known")
	}
	if got := counterOf(src, "+1/+0"); got != 3 {
		t.Errorf("+1/+0 = %d, want 3", got)
	}
}

// Bodies with no counter vocabulary at all must fall straight through so the
// rest of resolveResidualByText still gets its turn.
func TestCountersResidual_IgnoresUnrelatedBodies(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Unrelated")
	for _, body := range []string{
		"draw a card",
		"exile it",
		"counter target spell",
		"counter that spell unless its controller pays {4}",
		"",
	} {
		if resolveCountersResidual(gs, src, body) {
			t.Errorf("%q must not be claimed by the counters family", body)
		}
	}
}

// A source that has left the battlefield cannot receive counters — the
// self-subject arm must not resurrect a dead source's counters.
func TestCountersResidual_RefusesWhenSourceOffBattlefield(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Departed")
	gs.Seats[0].Battlefield = nil
	if resolveCountersResidual(gs, src, "put a +1/+1 counter on this creature") {
		t.Fatal("source is off the battlefield — must be refused")
	}
	if counterOf(src, "+1/+1") != 0 {
		t.Errorf("counters landed on an off-battlefield source: %v", src.Counters)
	}
}

// ---------------------------------------------------------------------------
// ARM: put — tribal subject ("target dinosaur")
// ---------------------------------------------------------------------------

func TestCountersResidual_PutOnTribalTarget(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Dino Buffer")
	dino := addCreature(gs, 0, "Thrash Dino", 3, 3)
	dino.Card.Types = append(dino.Card.Types, "dinosaur")
	plain := addCreature(gs, 0, "Not A Dino", 1, 1)

	if !resolveCountersResidual(gs, src, "put your choice of a reach, menace, trample, or haste counter on target dinosaur") {
		t.Fatal("want handled")
	}
	if got := counterOf(dino, "reach"); got != 1 {
		t.Errorf("reach counter on the dinosaur = %d, want 1 (counters=%v)", got, dino.Counters)
	}
	if len(plain.Counters) != 0 {
		t.Errorf("a non-dinosaur must not be chosen for 'target dinosaur': %v", plain.Counters)
	}
}

// A bare word that is not a real creature type matches nothing, so the body
// is refused rather than landing on an arbitrary permanent.
func TestCountersResidual_UnknownTribalSubjectRefused(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Nonsense Buffer")
	addCreature(gs, 0, "Ordinary", 1, 1)
	if resolveCountersResidual(gs, src, "put a +1/+1 counter on target quadrilateral") {
		t.Fatal("an unmatched tribal subject must be refused")
	}
}

// ---------------------------------------------------------------------------
// ARM: double — "any number of other target creatures" fan-out
// ---------------------------------------------------------------------------

func TestCountersResidual_DoubleOnAnyNumberOfOtherTargets(t *testing.T) {
	gs, src := newCounterResidualGame(t, "Mass Doubler")
	a := addCreature(gs, 0, "A", 1, 1)
	a.Counters["+1/+1"] = 2
	b := addCreature(gs, 0, "B", 1, 1)
	b.Counters["+1/+1"] = 1
	src.Counters["+1/+1"] = 5

	if !resolveCountersResidual(gs, src, "double the number of +1/+1 counters on any number of other target creatures") {
		t.Fatal("want handled")
	}
	if got := counterOf(a, "+1/+1"); got != 4 {
		t.Errorf("A +1/+1 = %d, want 4", got)
	}
	if got := counterOf(b, "+1/+1"); got != 2 {
		t.Errorf("B +1/+1 = %d, want 2", got)
	}
	if got := counterOf(src, "+1/+1"); got != 5 {
		t.Errorf("'other' must exclude the source, +1/+1 = %d, want 5", got)
	}
}
