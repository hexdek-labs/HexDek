package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// r179 — did_prior_action success-channel regressions.
//
// Shape under test: Sequence{ <producer>, Conditional{did_prior_action}{GainLife 7} }.
// Seat 0's life is the observable: +7 means the gate answered TRUE.
//
// CALIBRATION. Every assertion below was confirmed to FAIL with the arm
// stubbed out — see NOTES.md for the stub-out matrix and the observed
// failure text.

const r179RiderLife = 7

// r179Seq builds the canonical "<producer>. If you do, gain 7 life." shape.
func r179Seq(producer gameast.Effect) *gameast.Sequence {
	return &gameast.Sequence{Items: []gameast.Effect{
		producer,
		&gameast.Conditional{
			Condition: &gameast.Condition{Kind: "did_prior_action"},
			// Empty Filter: PickTarget finds nothing and resolveGainLife
			// defaults to the source's controller (seat 0).
			Body: &gameast.GainLife{Amount: *gameast.NumInt(r179RiderLife)},
		},
	}}
}

// r179Run resolves the shape and reports whether the gated rider fired.
func r179Run(t *testing.T, gs *GameState, src *Permanent, producer gameast.Effect) bool {
	t.Helper()
	before := gs.Seats[0].Life
	ResolveEffect(gs, src, r179Seq(producer))
	got := gs.Seats[0].Life - before
	switch got {
	case r179RiderLife:
		return true
	case 0:
		return false
	default:
		// Not a clean yes/no — the producer itself moved life. Fail
		// loudly rather than guessing.
		t.Fatalf("life delta %d is neither 0 nor %d; the producer is not life-neutral", got, r179RiderLife)
		return false
	}
}

func r179GS(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	gs := newTestGameState(4)
	gs.Active = 0
	gs.Phase = "precombat_main"
	src := &Permanent{
		Card:       &Card{Name: "R179 Source", Types: []string{"enchantment"}},
		Controller: 0, Owner: 0,
		Counters: map[string]int{}, Flags: map[string]int{},
		Timestamp: gs.NextTimestamp(),
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	return gs, src
}

// --------------------------------------------------------------------
// FAILURE cases — the four shapes the brief names explicitly.
// --------------------------------------------------------------------

// (1) A draw from an EMPTY library must report FAILURE. This is the case
// that disqualifies gs.EventsLogged as the signal: the draw still logs a
// "draw" event (Amount=0), so an event-count gate would answer TRUE.
func TestR179_DrawFromEmptyLibrary_ReportsFailure(t *testing.T) {
	gs, src := r179GS(t)
	gs.Seats[0].Library = nil

	evBefore := gs.EventsLogged
	fired := r179Run(t, gs, src, &gameast.Draw{Count: *gameast.NumInt(1)})

	if gs.EventsLogged == evBefore {
		t.Fatalf("precondition lost: the failed draw logged NO event, so this test no longer " +
			"guards against an event-count gate")
	}
	if fired {
		t.Fatalf("gate fired on a draw from an empty library (hand=%d) — the rider was granted "+
			"for an action that did nothing", len(gs.Seats[0].Hand))
	}
	if len(gs.Seats[0].Hand) != 0 {
		t.Fatalf("empty library somehow produced %d cards in hand", len(gs.Seats[0].Hand))
	}
}

// (1b) A SHORT library: asking for 2 with 1 card left still drew one, so
// the gate must fire. Guards against over-strict "all or nothing".
func TestR179_DrawFromShortLibrary_ReportsSuccess(t *testing.T) {
	gs, src := r179GS(t)
	gs.Seats[0].Library = []*Card{{Name: "Only Card", Owner: 0}}

	if !r179Run(t, gs, src, &gameast.Draw{Count: *gameast.NumInt(2)}) {
		t.Fatalf("gate did NOT fire although a card was actually drawn (hand=%d)",
			len(gs.Seats[0].Hand))
	}
}

// (2) Destroying an INDESTRUCTIBLE creature must report FAILURE.
func TestR179_DestroyIndestructible_ReportsFailure(t *testing.T) {
	gs, src := r179GS(t)
	victim := &Permanent{
		Card:             &Card{Name: "Indestructible Wall", Types: []string{"creature"}, Owner: 1},
		Controller:       1, Owner: 1,
		GrantedAbilities: []string{"indestructible"},
		Counters:         map[string]int{}, Flags: map[string]int{},
		Timestamp: gs.NextTimestamp(),
	}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, victim)

	fired := r179Run(t, gs, src, &gameast.Destroy{
		Target: gameast.Filter{Base: "creature", Targeted: true, OpponentControls: true},
	})
	if fired {
		t.Fatalf("gate fired on a destroy of an indestructible creature")
	}
	if len(gs.Seats[1].Battlefield) != 1 {
		t.Fatalf("precondition lost: the indestructible creature actually died, so this test " +
			"is no longer exercising the indestructible path")
	}
}

// (2b) Destroying a DESTRUCTIBLE creature must report SUCCESS — the
// positive control for the arm above.
func TestR179_DestroyDestructible_ReportsSuccess(t *testing.T) {
	gs, src := r179GS(t)
	victim := &Permanent{
		Card:       &Card{Name: "Soft Target", Types: []string{"creature"}, Owner: 1},
		Controller: 1, Owner: 1,
		Counters:   map[string]int{}, Flags: map[string]int{},
		Timestamp:  gs.NextTimestamp(),
	}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, victim)

	if !r179Run(t, gs, src, &gameast.Destroy{
		Target: gameast.Filter{Base: "creature", Targeted: true, OpponentControls: true},
	}) {
		t.Fatalf("gate did NOT fire although the creature was destroyed (bf=%d)",
			len(gs.Seats[1].Battlefield))
	}
}

// (3) A SACRIFICE with nothing to sacrifice must report FAILURE.
func TestR179_SacrificeNothingToSacrifice_ReportsFailure(t *testing.T) {
	gs, src := r179GS(t)
	// Seat 0 controls the (enchantment) source and NO creature.
	if r179Run(t, gs, src, &gameast.Sacrifice{
		Actor: "controller",
		Query: gameast.Filter{Base: "creature"},
	}) {
		t.Fatalf("gate fired on 'sacrifice a creature' with no creature to sacrifice")
	}
}

// (3b) A sacrifice that actually happens must report SUCCESS.
func TestR179_SacrificeSucceeds_ReportsSuccess(t *testing.T) {
	gs, src := r179GS(t)
	food := &Permanent{
		Card:       &Card{Name: "Sacrificial Goat", Types: []string{"creature"}, Owner: 0},
		Controller: 0, Owner: 0,
		Counters:   map[string]int{}, Flags: map[string]int{},
		Timestamp:  gs.NextTimestamp(),
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, food)

	if !r179Run(t, gs, src, &gameast.Sacrifice{
		Actor: "controller",
		Query: gameast.Filter{Base: "creature"},
	}) {
		t.Fatalf("gate did NOT fire although a creature was sacrificed")
	}
}

// (4) A DISCARD from an EMPTY hand must report FAILURE. This is the
// Conspiracy Theorist / Akoum Flameseeker / Gristle Glutton shape.
func TestR179_DiscardFromEmptyHand_ReportsFailure(t *testing.T) {
	gs, src := r179GS(t)
	// An untargeted Discard routes to the first opponent, so empty EVERY
	// hand to be independent of that routing.
	for _, st := range gs.Seats {
		st.Hand = nil
	}

	if r179Run(t, gs, src, &gameast.Discard{Count: *gameast.NumInt(1)}) {
		t.Fatalf("gate fired on a discard from an empty hand")
	}
}

// (4b) A discard from a stocked hand must report SUCCESS.
func TestR179_DiscardFromStockedHand_ReportsSuccess(t *testing.T) {
	gs, src := r179GS(t)
	for i, st := range gs.Seats {
		st.Hand = []*Card{{Name: "Spare Card", Owner: i}}
	}

	if !r179Run(t, gs, src, &gameast.Discard{Count: *gameast.NumInt(1)}) {
		t.Fatalf("gate did NOT fire although a card was discarded")
	}
}

// (5) Removing a counter that ISN'T THERE must report FAILURE — the
// Woeleecher shape ("Remove a -1/-1 counter from target creature. If you
// do, you gain 2 life.").
func TestR179_RemoveAbsentCounter_ReportsFailure(t *testing.T) {
	gs, src := r179GS(t)
	target := &Permanent{
		Card:       &Card{Name: "Uncountered Creature", Types: []string{"creature"}, Owner: 0},
		Controller: 0, Owner: 0,
		Counters:   map[string]int{}, Flags: map[string]int{},
		Timestamp:  gs.NextTimestamp(),
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, target)

	if r179Run(t, gs, src, &gameast.CounterMod{
		Op: "remove", CounterKind: "-1/-1", Count: *gameast.NumInt(1),
		Target: gameast.Filter{Base: "creature", Targeted: true},
	}) {
		t.Fatalf("gate fired on removing a -1/-1 counter from a creature that had none "+
			"(counters now %v)", target.Counters)
	}
}

// (5b) Removing a counter that IS there must report SUCCESS.
func TestR179_RemovePresentCounter_ReportsSuccess(t *testing.T) {
	gs, src := r179GS(t)
	target := &Permanent{
		Card:       &Card{Name: "Countered Creature", Types: []string{"creature"}, Owner: 0},
		Controller: 0, Owner: 0,
		Counters:   map[string]int{"-1/-1": 2}, Flags: map[string]int{},
		Timestamp:  gs.NextTimestamp(),
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, target)

	if !r179Run(t, gs, src, &gameast.CounterMod{
		Op: "remove", CounterKind: "-1/-1", Count: *gameast.NumInt(1),
		Target: gameast.Filter{Base: "creature", Targeted: true},
	}) {
		t.Fatalf("gate did NOT fire although a counter was removed (counters now %v)",
			target.Counters)
	}
}

// (6) Tapping an ALREADY-TAPPED permanent must report FAILURE — the
// Energy Tap / Spirit Flare shape needs a real untapped->tapped
// transition.
func TestR179_TapAlreadyTapped_ReportsFailure(t *testing.T) {
	gs, src := r179GS(t)
	target := &Permanent{
		Card:       &Card{Name: "Already Tapped", Types: []string{"creature"}, Owner: 0},
		Controller: 0, Owner: 0, Tapped: true,
		Counters:   map[string]int{}, Flags: map[string]int{},
		Timestamp:  gs.NextTimestamp(),
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, target)

	if r179Run(t, gs, src, &gameast.TapEffect{
		Target: gameast.Filter{Base: "creature", Targeted: true},
	}) {
		t.Fatalf("gate fired on tapping an already-tapped creature")
	}
}

// (7) A REANIMATE with an empty graveyard must report FAILURE.
func TestR179_ReanimateEmptyGraveyard_ReportsFailure(t *testing.T) {
	gs, src := r179GS(t)
	gs.Seats[0].Graveyard = nil

	if r179Run(t, gs, src, &gameast.Reanimate{
		Query: gameast.Filter{Base: "creature"}, Destination: "battlefield",
	}) {
		t.Fatalf("gate fired on reanimating from an empty graveyard")
	}
}

// --------------------------------------------------------------------
// The THIRD state: unknown.
// --------------------------------------------------------------------

// An UNWIRED predecessor must leave the gate at Unknown: fail closed AND
// bump the condition_unrecognized census, so the remaining gap stays
// measurable. Collapsing unknown into either answer is the silent-bug
// failure mode this whole design exists to avoid.
func TestR179_UnwiredPredecessor_FailsClosedAndHitsCensus(t *testing.T) {
	gs, src := r179GS(t)

	before := ConditionUnrecognizedCounts()["did_prior_action"]
	// Scry is deliberately NOT wired into the success channel.
	fired := r179Run(t, gs, src, &gameast.Scry{Count: *gameast.NumInt(1)})
	after := ConditionUnrecognizedCounts()["did_prior_action"]

	if fired {
		t.Fatalf("gate fired on an UNWIRED predecessor — unknown was collapsed into TRUE")
	}
	if after != before+1 {
		t.Fatalf("census did not record the unknown: did_prior_action %d -> %d (want +1). "+
			"An unknown that fails closed WITHOUT hitting the census is an invisible gap.",
			before, after)
	}
}

// A NESTED SEQUENCE predecessor must report Unknown, not its last
// child's verdict. Without the save/restore in resolveSequence the inner
// Draw's success would leak upward and the gate would answer TRUE for a
// compound predecessor the engine cannot actually adjudicate.
func TestR179_NestedSequencePredecessor_ReportsUnknown(t *testing.T) {
	gs, src := r179GS(t)
	gs.Seats[0].Library = []*Card{{Name: "A", Owner: 0}, {Name: "B", Owner: 0}}

	before := ConditionUnrecognizedCounts()["did_prior_action"]
	inner := &gameast.Sequence{Items: []gameast.Effect{
		&gameast.Draw{Count: *gameast.NumInt(1)},
	}}
	fired := r179Run(t, gs, src, inner)
	after := ConditionUnrecognizedCounts()["did_prior_action"]

	if len(gs.Seats[0].Hand) == 0 {
		t.Fatalf("precondition lost: the inner draw did not happen, so this test is not " +
			"exercising the leak path")
	}
	if fired {
		t.Fatalf("gate fired on a nested-Sequence predecessor — the inner Draw's verdict " +
			"leaked through the isolation in resolveSequence")
	}
	if after != before+1 {
		t.Fatalf("nested-Sequence unknown did not hit the census: %d -> %d (want +1)", before, after)
	}
}

// The producer slot must not leak ACROSS sibling items: a success at
// item 0 must not still be readable by a gate at item 2 whose immediate
// predecessor (item 1) is unwired.
func TestR179_OutcomeDoesNotLeakAcrossSiblings(t *testing.T) {
	gs, src := r179GS(t)
	gs.Seats[0].Library = []*Card{{Name: "A", Owner: 0}, {Name: "B", Owner: 0}}

	lifeBefore := gs.Seats[0].Life
	ResolveEffect(gs, src, &gameast.Sequence{Items: []gameast.Effect{
		&gameast.Draw{Count: *gameast.NumInt(1)}, // item 0: SUCCEEDS
		&gameast.Scry{Count: *gameast.NumInt(1)}, // item 1: unwired -> unknown
		&gameast.Conditional{ // item 2: gate reads item 1, not item 0
			Condition: &gameast.Condition{Kind: "did_prior_action"},
			// Empty Filter: PickTarget finds nothing and resolveGainLife
			// defaults to the source's controller (seat 0).
			Body: &gameast.GainLife{Amount: *gameast.NumInt(r179RiderLife)},
		},
	}})

	if got := gs.Seats[0].Life - lifeBefore; got != 0 {
		t.Fatalf("life delta %d: item 0's success leaked past the unwired item 1 to the gate "+
			"at item 2 — the gate must read its IMMEDIATE predecessor only", got)
	}
}

// (8) An EXILE with no legal target must report FAILURE.
func TestR179_ExileNoLegalTarget_ReportsFailure(t *testing.T) {
	gs, src := r179GS(t)
	// No opponent controls a creature.
	if r179Run(t, gs, src, &gameast.Exile{
		Target: gameast.Filter{Base: "creature", Targeted: true, OpponentControls: true},
	}) {
		t.Fatalf("gate fired on an exile with no legal target")
	}
}

// (8b) An exile that actually removes a permanent must report SUCCESS.
func TestR179_ExileSucceeds_ReportsSuccess(t *testing.T) {
	gs, src := r179GS(t)
	victim := &Permanent{
		Card:       &Card{Name: "Exile Me", Types: []string{"creature"}, Owner: 1},
		Controller: 1, Owner: 1,
		Counters:   map[string]int{}, Flags: map[string]int{},
		Timestamp:  gs.NextTimestamp(),
	}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, victim)

	if !r179Run(t, gs, src, &gameast.Exile{
		Target: gameast.Filter{Base: "creature", Targeted: true, OpponentControls: true},
	}) {
		t.Fatalf("gate did NOT fire although a creature was exiled (bf=%d)",
			len(gs.Seats[1].Battlefield))
	}
}

// (9) A BOUNCE with no legal target must report FAILURE.
func TestR179_BounceNoLegalTarget_ReportsFailure(t *testing.T) {
	gs, src := r179GS(t)
	if r179Run(t, gs, src, &gameast.Bounce{
		Target: gameast.Filter{Base: "creature", Targeted: true, OpponentControls: true},
	}) {
		t.Fatalf("gate fired on a bounce with no legal target")
	}
}

// (9b) A bounce that actually returns a permanent must report SUCCESS.
func TestR179_BounceSucceeds_ReportsSuccess(t *testing.T) {
	gs, src := r179GS(t)
	victim := &Permanent{
		Card:       &Card{Name: "Bounce Me", Types: []string{"creature"}, Owner: 1},
		Controller: 1, Owner: 1,
		Counters:   map[string]int{}, Flags: map[string]int{},
		Timestamp:  gs.NextTimestamp(),
	}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, victim)

	if !r179Run(t, gs, src, &gameast.Bounce{
		Target: gameast.Filter{Base: "creature", Targeted: true, OpponentControls: true},
	}) {
		t.Fatalf("gate did NOT fire although a creature was bounced (bf=%d)",
			len(gs.Seats[1].Battlefield))
	}
}

// (10) "Sacrifice this enchantment. If you do, ..." — the Promise of
// Bunrei / Standstill / Grave Peril / Mystery Key shape, the single
// largest sub-group in the census (6 of the 11 Sacrifice nodes). A
// §603.10 look-back trigger whose source has ALREADY left the
// battlefield sacrificed nothing and must report FAILURE.
func TestR179_SacrificeSelfAlreadyGone_ReportsFailure(t *testing.T) {
	gs, src := r179GS(t)
	// Take the source off the battlefield, as a dies/LTB trigger would
	// see it at resolution time.
	gs.Seats[0].Battlefield = nil

	if r179Run(t, gs, src, &gameast.Sacrifice{Query: gameast.Filter{Base: "self"}}) {
		t.Fatalf("gate fired on 'sacrifice this' whose source had already left the battlefield")
	}
}

// (10b) The live case: the source IS on the battlefield, so the
// sacrifice happens and the rider fires.
func TestR179_SacrificeSelfOnBattlefield_ReportsSuccess(t *testing.T) {
	gs, src := r179GS(t)

	if !r179Run(t, gs, src, &gameast.Sacrifice{Query: gameast.Filter{Base: "self"}}) {
		t.Fatalf("gate did NOT fire although the source was sacrificed (bf=%d)",
			len(gs.Seats[0].Battlefield))
	}
	if permanentOnBattlefield(gs, src) {
		t.Fatalf("precondition lost: the source was not actually sacrificed")
	}
}

// (11) The NAMED-KIND ALLOWLIST. An *Optional_ wrapper is a pure
// passthrough in ResolveEffect — it resolves its Body directly — so
// without the allowlist in resolveSequence the inner Draw's SUCCESS
// would be read as the wrapper's own verdict. It must not be: this
// engine's Optional_ always resolves its body, so it cannot represent a
// DECLINED option, and "you may draw a card. If you do, ..." is exactly
// the shape where that distinction is the whole question.
//
// This is the general guard against an incidental report reaching the
// gate from a kind the census has not cleared. Probed separately:
// resolveResidualByText did not reach a wired resolver for the five raw
// texts tried ("draw a card", "you may pay {4}", "sacrifice a creature",
// "destroy target creature", "discard a card") — all left the slot at
// Unknown — so for untyped_effect specifically the hazard is latent
// rather than demonstrated, and this allowlist is defense in depth.
func TestR179_OptionalWrapperPredecessor_ReportsUnknown(t *testing.T) {
	gs, src := r179GS(t)
	gs.Seats[0].Library = []*Card{{Name: "A", Owner: 0}, {Name: "B", Owner: 0}}

	before := ConditionUnrecognizedCounts()["did_prior_action"]
	fired := r179Run(t, gs, src, &gameast.Optional_{
		Body: &gameast.Draw{Count: *gameast.NumInt(1)},
	})
	after := ConditionUnrecognizedCounts()["did_prior_action"]

	if len(gs.Seats[0].Hand) == 0 {
		t.Fatalf("precondition lost: the wrapped Draw did not happen, so this test is not " +
			"exercising the passthrough path")
	}
	if fired {
		t.Fatalf("gate fired on an *Optional_ predecessor — an unnamed kind's incidental " +
			"report reached the gate; the allowlist in resolveSequence is not holding")
	}
	if after != before+1 {
		t.Fatalf("unnamed-kind unknown did not hit the census: %d -> %d (want +1)", before, after)
	}
}
