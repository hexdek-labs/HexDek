package gameengine

import (
	"math/rand"
	"strings"
	"testing"
	"time"
)

// residual_choice_r179_test.go — regressions for the choice / optionality
// residual family (residual_choice_r179.go).
//
// Every positive test asserts the concrete state mutation the arm promises,
// not that the function returned true; every negative test asserts false,
// because an unimplemented optional effect must stay visible on the
// telemetry census. See NOTES.md for which arms were calibrated by stubbing.

func choiceGame(seats int) (*GameState, *Permanent) {
	gs := NewGameState(seats, rand.New(rand.NewSource(179)), nil)
	src := &Permanent{Card: &Card{Name: "Choice Source", Owner: 0}, Controller: 0, Owner: 0, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	return gs, src
}

func choiceOnBattlefield(gs *GameState, seat int, name string) *Permanent {
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && p.Card.Name == name {
			return p
		}
	}
	return nil
}

// --- Arm: put <filter> card from hand onto the battlefield -----------------

func TestChoiceResidual_PutGreenCreatureFromHand(t *testing.T) {
	gs, src := choiceGame(2)
	bear := &Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature", "bear"}, Colors: []string{"G"}, CMC: 2}
	bolt := &Card{Name: "Lightning Bolt", Owner: 0, Types: []string{"instant"}, Colors: []string{"R"}, CMC: 1}
	gs.Seats[0].Hand = []*Card{bolt, bear}

	if !resolveChoiceResidual(gs, src, "you may put a green creature card from your hand onto the battlefield") {
		t.Fatal("arm should report handled")
	}
	p := choiceOnBattlefield(gs, 0, "Grizzly Bears")
	if p == nil {
		t.Fatal("Grizzly Bears should be on the battlefield")
	}
	if p.Tapped {
		t.Error("no 'tapped' clause — permanent must enter untapped")
	}
	if len(gs.Seats[0].Hand) != 1 || gs.Seats[0].Hand[0] != bolt {
		t.Errorf("only the chosen card should leave hand, got %d cards", len(gs.Seats[0].Hand))
	}
}

func TestChoiceResidual_PutBasicLandFromHandTapped(t *testing.T) {
	gs, src := choiceGame(2)
	forest := &Card{Name: "Forest", Owner: 0, Types: []string{"land", "basic", "forest"}}
	gs.Seats[0].Hand = []*Card{forest}

	if !resolveChoiceResidual(gs, src, "you may put a basic land card from your hand onto the battlefield tapped") {
		t.Fatal("arm should report handled")
	}
	p := choiceOnBattlefield(gs, 0, "Forest")
	if p == nil {
		t.Fatal("Forest should be on the battlefield")
	}
	if !p.Tapped {
		t.Error("'tapped' clause must enter the land tapped")
	}
}

// No matching card in hand → nothing happened → must report UNhandled so the
// node stays on the census (and so the caller doesn't swallow it).
func TestChoiceResidual_PutFromHand_NoMatchReturnsFalse(t *testing.T) {
	gs, src := choiceGame(2)
	gs.Seats[0].Hand = []*Card{{Name: "Island", Owner: 0, Types: []string{"land", "basic", "island"}}}

	if resolveChoiceResidual(gs, src, "you may put a green creature card from your hand onto the battlefield") {
		t.Error("no legal card in hand → must return false, not a declined-option true")
	}
	if len(gs.Seats[0].Battlefield) != 1 {
		t.Errorf("battlefield must be untouched, got %d permanents", len(gs.Seats[0].Battlefield))
	}
}

// An instant in hand cannot be put onto the battlefield even when the filter
// is unconstrained ("a permanent card" excludes it; "a card" would not).
func TestChoiceResidual_PutFromHand_RefusesNonPermanent(t *testing.T) {
	gs, src := choiceGame(2)
	gs.Seats[0].Hand = []*Card{{Name: "Lightning Bolt", Owner: 0, Types: []string{"instant"}, CMC: 1}}

	if resolveChoiceResidual(gs, src, "you may put a permanent card from your hand onto the battlefield") {
		t.Error("an instant is not a permanent card — must return false")
	}
}

// Filter phrases whose constraint depends on a value the raw text does not
// carry are refused outright rather than guessed at.
func TestChoiceResidual_PutFromHand_RefusesUnevaluableFilter(t *testing.T) {
	gs, src := choiceGame(2)
	gs.Seats[0].Hand = []*Card{{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature"}, CMC: 2}}

	for _, raw := range []string{
		"you may put a creature card with mana value x from your hand onto the battlefield",
		"you may put a permanent card with mana value less than or equal to that damage from your hand onto the battlefield",
		"you may put a creature card of the chosen type from your hand onto the battlefield",
		"you may put a creature card with total power and toughness 5 or less from your hand onto the battlefield",
	} {
		if resolveChoiceResidual(gs, src, raw) {
			t.Errorf("unevaluable filter must return false: %q", raw)
		}
		if len(gs.Seats[0].Hand) != 1 {
			t.Fatalf("hand must be untouched for %q", raw)
		}
	}
}

// "with mana value N or less" IS evaluable and is enforced.
func TestChoiceResidual_PutFromHand_ManaValueBound(t *testing.T) {
	gs, src := choiceGame(2)
	big := &Card{Name: "Colossus", Owner: 0, Types: []string{"creature"}, CMC: 8}
	small := &Card{Name: "Squire", Owner: 0, Types: []string{"creature"}, CMC: 2}
	gs.Seats[0].Hand = []*Card{big, small}

	if !resolveChoiceResidual(gs, src, "you may put a creature card with mana value 4 or less from your hand onto the battlefield") {
		t.Fatal("arm should report handled")
	}
	if choiceOnBattlefield(gs, 0, "Squire") == nil {
		t.Error("the mana-value-4-or-less creature should have entered")
	}
	if choiceOnBattlefield(gs, 0, "Colossus") != nil {
		t.Error("the mana value 8 creature must NOT have entered")
	}
}

// --- Arm: put <filter> card from a graveyard onto the battlefield ----------

func TestChoiceResidual_ReanimateFromOpponentGraveyard(t *testing.T) {
	gs, src := choiceGame(2)
	zombie := &Card{Name: "Gravecrawler", Owner: 1, Types: []string{"creature", "zombie"}, CMC: 1}
	gs.Seats[1].Graveyard = []*Card{zombie}

	raw := "you may put target creature card from that player's graveyard onto the battlefield under your control"
	if !resolveChoiceResidual(gs, src, raw) {
		t.Fatal("arm should report handled")
	}
	if choiceOnBattlefield(gs, 0, "Gravecrawler") == nil {
		t.Error("the reanimated creature must be under the CONTROLLER's control (seat 0)")
	}
	if len(gs.Seats[1].Graveyard) != 0 {
		t.Errorf("card must leave the graveyard, %d left", len(gs.Seats[1].Graveyard))
	}
}

func TestChoiceResidual_ReanimateNoTargetReturnsFalse(t *testing.T) {
	gs, src := choiceGame(2)
	gs.Seats[1].Graveyard = []*Card{{Name: "Counterspell", Owner: 1, Types: []string{"instant"}}}

	raw := "you may put target creature card from that player's graveyard onto the battlefield under your control"
	if resolveChoiceResidual(gs, src, raw) {
		t.Error("no creature card in any graveyard → must return false")
	}
}

// --- Arm: "have <player> <simple effect>" causatives -----------------------

func TestChoiceResidual_HaveThatPlayerLoseLife(t *testing.T) {
	gs, src := choiceGame(3)
	gs.Seats[1].Life = 30
	gs.Seats[2].Life = 11 // lowest — the greedy harmful pick

	if !resolveChoiceResidual(gs, src, "you may have that player lose 1 life") {
		t.Fatal("arm should report handled")
	}
	if gs.Seats[2].Life != 10 {
		t.Errorf("lowest-life opponent should lose 1 (11→10), got %d", gs.Seats[2].Life)
	}
	if gs.Seats[0].Life != 40 && gs.Seats[0].Life <= 0 {
		t.Errorf("controller life unexpectedly moved: %d", gs.Seats[0].Life)
	}
}

func TestChoiceResidual_HaveTargetOpponentDiscard(t *testing.T) {
	gs, src := choiceGame(2)
	gs.Seats[1].Hand = []*Card{{Name: "Card A", Owner: 1}, {Name: "Card B", Owner: 1}}

	if !resolveChoiceResidual(gs, src, "you may have target opponent discard a card") {
		t.Fatal("arm should report handled")
	}
	if len(gs.Seats[1].Hand) != 1 {
		t.Errorf("opponent should have discarded exactly one card, hand=%d", len(gs.Seats[1].Hand))
	}
	if len(gs.Seats[1].Graveyard) != 1 {
		t.Errorf("discarded card should be in the graveyard, got %d", len(gs.Seats[1].Graveyard))
	}
}

func TestChoiceResidual_HaveTargetOpponentDiscard_EmptyHandReturnsFalse(t *testing.T) {
	gs, src := choiceGame(2)
	gs.Seats[1].Hand = nil

	if resolveChoiceResidual(gs, src, "you may have target opponent discard a card") {
		t.Error("empty hand → nothing discarded → must return false")
	}
}

func TestChoiceResidual_HaveTargetPlayerMillTwo(t *testing.T) {
	gs, src := choiceGame(2)
	gs.Seats[1].Library = []*Card{
		{Name: "L1", Owner: 1}, {Name: "L2", Owner: 1}, {Name: "L3", Owner: 1},
	}

	if !resolveChoiceResidual(gs, src, "you may have target player mill two cards") {
		t.Fatal("arm should report handled")
	}
	if len(gs.Seats[1].Library) != 1 {
		t.Errorf("two cards should have been milled (3→1), got %d", len(gs.Seats[1].Library))
	}
}

func TestChoiceResidual_HaveTargetPlayerDraw(t *testing.T) {
	gs, src := choiceGame(2)
	gs.Seats[0].Library = []*Card{{Name: "Top", Owner: 0}}
	pre := len(gs.Seats[0].Hand)

	if !resolveChoiceResidual(gs, src, "you may have target player draw a card") {
		t.Fatal("arm should report handled")
	}
	if len(gs.Seats[0].Hand)-pre != 1 {
		t.Errorf("a beneficial 'target player' effect takes the controller, hand delta=%d", len(gs.Seats[0].Hand)-pre)
	}
}

func TestChoiceResidual_HaveThatPlayerShuffle(t *testing.T) {
	gs, src := choiceGame(2)
	lib := make([]*Card, 0, 20)
	for i := 0; i < 20; i++ {
		lib = append(lib, &Card{Name: "L" + string(rune('a'+i)), Owner: 1})
	}
	gs.Seats[1].Library = lib
	before := append([]*Card(nil), lib...)

	if !resolveChoiceResidual(gs, src, "you may have that player shuffle") {
		t.Fatal("arm should report handled")
	}
	same := true
	for i := range before {
		if gs.Seats[1].Library[i] != before[i] {
			same = false
			break
		}
	}
	if same {
		t.Error("library order should have changed")
	}
}

func TestChoiceResidual_HaveThatPlayerShuffle_EmptyLibraryReturnsFalse(t *testing.T) {
	gs, src := choiceGame(2)
	gs.Seats[1].Library = nil
	if resolveChoiceResidual(gs, src, "you may have that player shuffle") {
		t.Error("nothing to shuffle → must return false")
	}
}

func TestChoiceResidual_HaveTargetCreatureGetMinusTwo(t *testing.T) {
	gs, src := choiceGame(2)
	victim := &Permanent{
		Card:       &Card{Name: "Big Guy", Owner: 1, Types: []string{"creature"}, BasePower: 4, BaseToughness: 4},
		Controller: 1, Owner: 1, Flags: map[string]int{},
	}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, victim)

	if !resolveChoiceResidual(gs, src, "you may have target creature get -2/-2 until end of turn") {
		t.Fatal("arm should report handled")
	}
	if len(victim.Modifications) != 1 {
		t.Fatalf("expected one until-EOT modification, got %d", len(victim.Modifications))
	}
	if victim.Modifications[0].Power != -2 || victim.Modifications[0].Toughness != -2 {
		t.Errorf("wrong modification: %+v", victim.Modifications[0])
	}
}

func TestChoiceResidual_HavePump_NoCreatureReturnsFalse(t *testing.T) {
	gs, src := choiceGame(2)
	if resolveChoiceResidual(gs, src, "you may have target creature get -2/-2 until end of turn") {
		t.Error("no opposing creature → must return false")
	}
}

// --- Arm: impulse-play grant, widened durations ---------------------------

func TestChoiceResidual_PlayGrant_UntilEndOfNextTurn(t *testing.T) {
	gs, src := choiceGame(2)
	exiled := &Card{Name: "Exiled Spell", Owner: 0, Types: []string{"sorcery"}}
	gs.Seats[0].Exile = []*Card{exiled}
	gs.Turn = 7

	if !resolveChoiceResidual(gs, src, "you may play it until the end of your next turn") {
		t.Fatal("arm should report handled")
	}
	g := GetZoneCastGrant(gs, exiled)
	if g == nil {
		t.Fatal("a zone-cast grant should have been registered for the exiled card")
	}
	if g.Duration != "until_end_of_next_turn" {
		t.Errorf("next-turn clock should map to until_end_of_next_turn, got %q", g.Duration)
	}
	if g.Zone != ZoneExile || g.RequireController != 0 {
		t.Errorf("grant should be exile-scoped and controller-locked: %+v", g)
	}
	if g.GrantTurn != 7 {
		t.Errorf("GrantTurn should stamp the current turn, got %d", g.GrantTurn)
	}
}

func TestChoiceResidual_PlayGrant_ThisTurnIsEOT(t *testing.T) {
	gs, src := choiceGame(2)
	exiled := &Card{Name: "Exiled Spell", Owner: 0, Types: []string{"sorcery"}}
	gs.Seats[0].Exile = []*Card{exiled}

	if !resolveChoiceResidual(gs, src, "you may play one of those cards this turn") {
		t.Fatal("arm should report handled")
	}
	g := GetZoneCastGrant(gs, exiled)
	if g == nil || g.Duration != "until_end_of_turn" {
		t.Errorf("this-turn clock should be until_end_of_turn, got %+v", g)
	}
}

func TestChoiceResidual_PlayGrant_EmptyExileReturnsFalse(t *testing.T) {
	gs, src := choiceGame(2)
	gs.Seats[0].Exile = nil
	if resolveChoiceResidual(gs, src, "you may play it until the end of your next turn") {
		t.Error("nothing in exile → no grant possible → must return false")
	}
}

// --- The honesty rule -----------------------------------------------------

// The seven corpus "you may choose new targets ..." wordings. The engine has
// no retarget writer (StackItem.Targets is a resolved-target list with no
// per-slot filter, and the lazy-pick path has no Targets at all), so these
// must come back FALSE — including through the shared dispatcher, whose
// reResChangeTgt arm matches them and logs a change_target event while
// nothing is retargeted.
func TestChoiceResidual_ChooseNewTargets_AllReturnFalse(t *testing.T) {
	raws := []string{
		"you may choose new targets for it",
		"you may choose new targets for the additional copy",
		"you may choose new targets for that spell",
		"you may choose new targets for target spell or ability",
		"you may choose new targets for target spell",
		"you may choose new targets for target instant or sorcery spell. then copy that spell",
		"you may choose new targets for any number of other spells and/or abilities",
	}
	for _, raw := range raws {
		gs, src := choiceGame(2)
		// A real spell on the stack with announced targets, so the test is
		// not vacuous: there IS something a retarget could have moved.
		victim := &Permanent{
			Card:       &Card{Name: "Victim", Owner: 1, Types: []string{"creature"}},
			Controller: 1, Owner: 1, Flags: map[string]int{},
		}
		gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, victim)
		item := &StackItem{
			Controller: 0,
			Card:       &Card{Name: "Shock", Owner: 0, Types: []string{"instant"}},
			Kind:       "spell",
			Targets:    []Target{{Kind: TargetKindPermanent, Permanent: victim, Seat: 1}},
		}
		gs.Stack = append(gs.Stack, item)

		if resolveChoiceResidual(gs, src, raw) {
			t.Errorf("retargeting is not implementable — must return false: %q", raw)
		}
		if len(item.Targets) != 1 || item.Targets[0].Permanent != victim {
			t.Errorf("targets must be untouched for %q", raw)
		}
	}
}

// A recognized wording whose inner effect this engine cannot execute must
// return false. Declining an option is NOT handling it.
func TestChoiceResidual_UnimplementedInnerEffectReturnsFalse(t *testing.T) {
	gs, src := choiceGame(2)
	gs.Seats[0].Library = []*Card{{Name: "Top", Owner: 0}}
	for _, raw := range []string{
		"you may look at the top card of your library",
		"you may reveal that card",
		"you may cast this spell without paying its mana cost",
		"you may pay {3}{b}",
		"you may put a permanent card from among them into your hand",
		"you may exile a blue card from your hand rather than pay this spell's mana cost",
	} {
		if resolveChoiceResidual(gs, src, raw) {
			t.Errorf("unimplemented inner effect must return false: %q", raw)
		}
	}
}

// --- Recursion guard ------------------------------------------------------

// Pathological self-referential optional text: an arbitrarily long chain of
// "you may " with no executable tail. The unwrapper must terminate and
// report false, never regress into resolveResidualByText forever.
func TestChoiceResidual_RecursionGuard_Pathological(t *testing.T) {
	gs, src := choiceGame(2)

	done := make(chan bool, 1)
	go func() {
		raw := strings.Repeat("you may ", 50)
		r1 := resolveChoiceResidual(gs, src, raw)
		// A chain that bottoms out in an unimplemented effect.
		r2 := resolveChoiceResidual(gs, src, "you may you may you may look at exiled cards")
		// A chain that bottoms out in an EXECUTABLE effect: the option is
		// taken exactly once, not once per layer.
		gs.Seats[0].Hand = []*Card{{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature"}, Colors: []string{"G"}, CMC: 2}}
		r3 := resolveChoiceResidual(gs, src, "you may you may put a green creature card from your hand onto the battlefield")
		done <- r1 || r2 || !r3
	}()

	select {
	case bad := <-done:
		if bad {
			t.Error("guard verdicts wrong: bare/unimplemented chains must be false, executable chain true")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("recursion guard failed — resolveChoiceResidual did not terminate")
	}

	if n := len(gs.Seats[0].Battlefield); n != 2 {
		t.Errorf("exactly one creature should have entered (source + bear = 2 permanents), got %d", n)
	}
}

func TestChoiceResidual_NonChoiceTextUnaffected(t *testing.T) {
	gs, src := choiceGame(2)
	for _, raw := range []string{
		"draw a card",
		"destroy target creature",
		"choose one — • you draw a card ; • you gain 2 life",
	} {
		if resolveChoiceResidual(gs, src, raw) {
			t.Errorf("non-choice-family text must not be claimed by this file: %q", raw)
		}
	}
}
