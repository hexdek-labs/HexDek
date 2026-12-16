package gameengine

// residual_zonemove_r179_test.go — arm-by-arm coverage for
// resolveZoneMoveResidual (residual_zonemove_r179.go).
//
// Every positive test here was CALIBRATED: the corresponding arm was
// commented out, the test confirmed RED, the arm restored, the test
// confirmed GREEN. See NOTES.md for the per-arm list.
//
// Two properties every arm must satisfy:
//
//   1. It mutates game state when it returns true. Each positive test
//      asserts the concrete zone move, not just the bool.
//   2. It returns FALSE rather than log-and-claim when it cannot execute
//      (TestZoneMoveResidual_InertWordingsReturnFalse +
//      TestZoneMoveResidual_RecognizedButNothingToMoveReturnsFalse).

import (
	"testing"
)

// zmTestGame builds a 2-seat fixture with InstanceID minting live, so
// the zone-conservation census (ZoneConservationStrict) is active rather
// than silently skipped.
func zmTestGame(t *testing.T) *GameState {
	t.Helper()
	gs := newFixtureGame(t)
	gs.Phase = "main"
	return gs
}

// zmCard mints an owned card with the given types.
func zmCard(gs *GameState, owner int, name string, types ...string) *Card {
	c := &Card{Name: name, Owner: owner, Types: append([]string{}, types...)}
	MintOGInstanceID(gs, c)
	return c
}

func zmAddGraveyard(gs *GameState, seat int, name string, types ...string) *Card {
	c := zmCard(gs, seat, name, types...)
	gs.Seats[seat].Graveyard = append(gs.Seats[seat].Graveyard, c)
	return c
}

func zmAddLibrary(gs *GameState, seat int, name string, types ...string) *Card {
	c := zmCard(gs, seat, name, types...)
	gs.Seats[seat].Library = append(gs.Seats[seat].Library, c)
	return c
}

// zmAddBattlefield is addBattlefield plus an InstanceID mint.
func zmAddBattlefield(gs *GameState, seat int, name string, pow, tough int, types ...string) *Permanent {
	p := addBattlefield(gs, seat, name, pow, tough, types...)
	MintOGInstanceID(gs, p.Card)
	return p
}

func zmCountZone(zone []*Card, name string) int {
	n := 0
	for _, c := range zone {
		if c != nil && c.Name == name {
			n++
		}
	}
	return n
}

func zmOnBattlefield(gs *GameState, seat int, name string) bool {
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && p.Card.Name == name {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Arm: bounce target battlefield permanents to their owners' hands
// ---------------------------------------------------------------------------

func TestZoneMoveResidual_BounceTwoTargetCreatures(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")
	zmAddBattlefield(gs, 1, "Opp Bear A", 2, 2, "creature")
	zmAddBattlefield(gs, 1, "Opp Bear B", 2, 2, "creature")

	if !resolveZoneMoveResidual(gs, src, "return two target creatures to their owners' hands") {
		t.Fatal("arm must report a mutation: two opposing creatures were available to bounce")
	}
	if got := len(gs.Seats[1].Battlefield); got != 0 {
		t.Errorf("both creatures must leave the battlefield; %d left", got)
	}
	if got := len(gs.Seats[1].Hand); got != 2 {
		t.Errorf("both creatures must land in their owner's hand; hand=%d", got)
	}
	zmAssertConserved(t, gs)
}

func TestZoneMoveResidual_BounceTargetArtifactYouControl(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")
	zmAddBattlefield(gs, 0, "My Relic", 0, 0, "artifact")

	if !resolveZoneMoveResidual(gs, src, "return an artifact you control to its owner's hand") {
		t.Fatal("arm must bounce the controller's own artifact")
	}
	if !zmHandHas(gs, 0, "My Relic") {
		t.Error("artifact must be in its owner's hand")
	}
	zmAssertConserved(t, gs)
}

// ---------------------------------------------------------------------------
// Arm: self-return to owner's hand ("return ~ to its owner's hand")
// ---------------------------------------------------------------------------

func TestZoneMoveResidual_SelfBounceFromBattlefield(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Self Bouncer", 1, 1, "creature")

	if !resolveZoneMoveResidual(gs, src, "return ~ to its owner's hand") {
		t.Fatal("self-bounce must report a mutation")
	}
	if zmOnBattlefield(gs, 0, "Self Bouncer") {
		t.Error("source must have left the battlefield")
	}
	if !zmHandHas(gs, 0, "Self Bouncer") {
		t.Error("source must be in its owner's hand")
	}
	zmAssertConserved(t, gs)
}

// CR 603.10 look-back: a dies-trigger self-return resolves when the card
// is ALREADY in the graveyard. This is the exact shape behind the Dread /
// God-Eternal Oketra duplication bugs — the card must move out of the
// graveyard, not be copied into the hand.
func TestZoneMoveResidual_SelfBounceAfterLeavingBattlefield(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Late Returner", 1, 1, "creature")
	// Simulate the death: the permanent is off the battlefield and the
	// card sits in the graveyard when the residual resolves.
	gs.Seats[0].Battlefield = nil
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, src.Card)

	if !resolveZoneMoveResidual(gs, src, "return this card to its owner's hand") {
		t.Fatal("post-leave self-return must report a mutation")
	}
	if zmCountZone(gs.Seats[0].Graveyard, "Late Returner") != 0 {
		t.Error("card must be REMOVED from the graveyard, not duplicated into hand")
	}
	if zmCountZone(gs.Seats[0].Hand, "Late Returner") != 1 {
		t.Error("card must be in hand exactly once")
	}
	zmAssertConserved(t, gs)
}

// ---------------------------------------------------------------------------
// Arm: graveyard -> hand (Recurse)
// ---------------------------------------------------------------------------

func TestZoneMoveResidual_RecurseTwoCreatureCardsFromGraveyard(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")
	zmAddGraveyard(gs, 0, "Dead Bear A", "creature")
	zmAddGraveyard(gs, 0, "Dead Bear B", "creature")
	zmAddGraveyard(gs, 0, "Dead Bolt", "instant")

	if !resolveZoneMoveResidual(gs, src, "return two target creature cards from your graveyard to your hand") {
		t.Fatal("recursion arm must report a mutation")
	}
	if got := len(gs.Seats[0].Hand); got != 2 {
		t.Errorf("want 2 cards in hand, got %d", got)
	}
	if zmCountZone(gs.Seats[0].Graveyard, "Dead Bolt") != 1 {
		t.Error("the instant must NOT be pulled by a creature-card filter")
	}
	zmAssertConserved(t, gs)
}

// ---------------------------------------------------------------------------
// Arm: graveyard -> battlefield (Reanimate)
// ---------------------------------------------------------------------------

func TestZoneMoveResidual_ReanimateCreatureCardTapped(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")
	zmAddGraveyard(gs, 0, "Dead Bear", "creature")

	if !resolveZoneMoveResidual(gs, src, "return a creature card from your graveyard to the battlefield tapped") {
		t.Fatal("reanimate arm must report a mutation")
	}
	if !zmOnBattlefield(gs, 0, "Dead Bear") {
		t.Fatal("creature must be on the battlefield")
	}
	if zmCountZone(gs.Seats[0].Graveyard, "Dead Bear") != 0 {
		t.Error("card must be removed from the graveyard")
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.Name == "Dead Bear" && !p.Tapped {
			t.Error("'tapped' in the clause must make the permanent enter tapped")
		}
	}
	zmAssertConserved(t, gs)
}

// A non-permanent card must never be dragged onto the battlefield by the
// unconstrained-noun form — the Reanimate resolver refuses it and the
// residual must then report no mutation rather than claiming success.
func TestZoneMoveResidual_ReanimateRefusesInstantOnlyGraveyard(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")
	zmAddGraveyard(gs, 0, "Dead Bolt", "instant")

	if resolveZoneMoveResidual(gs, src, "return a card from your graveyard to the battlefield") {
		t.Error("an instant cannot enter the battlefield; the arm must report no mutation")
	}
	if zmCountZone(gs.Seats[0].Graveyard, "Dead Bolt") != 1 {
		t.Error("the instant must stay in the graveyard")
	}
	zmAssertConserved(t, gs)
}

// ---------------------------------------------------------------------------
// Arm: graveyard -> top/bottom of library
// ---------------------------------------------------------------------------

func TestZoneMoveResidual_PutGraveyardCreaturesOnTopOfLibrary(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")
	zmAddLibrary(gs, 0, "Deck Card", "creature")
	zmAddGraveyard(gs, 0, "Dead Bear A", "creature")
	zmAddGraveyard(gs, 0, "Dead Bear B", "creature")

	if !resolveZoneMoveResidual(gs, src,
		"put any number of target creature cards from your graveyard on top of your library") {
		t.Fatal("graveyard-to-library arm must report a mutation")
	}
	if got := len(gs.Seats[0].Graveyard); got != 0 {
		t.Errorf("graveyard must be emptied of creature cards; %d left", got)
	}
	if got := len(gs.Seats[0].Library); got != 3 {
		t.Errorf("library must hold 3 cards, got %d", got)
	}
	zmAssertConserved(t, gs)
}

// ---------------------------------------------------------------------------
// Arm: shuffle graveyard cards into library
// ---------------------------------------------------------------------------

func TestZoneMoveResidual_ShuffleGraveyardCardsIntoLibrary(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")
	for i := 0; i < 4; i++ {
		zmAddLibrary(gs, 0, "Deck Card", "creature")
	}
	zmAddGraveyard(gs, 0, "Dead Bear", "creature")

	if !resolveZoneMoveResidual(gs, src,
		"shuffle any number of target creature cards from your graveyard into your library") {
		t.Fatal("shuffle-into-library arm must report a mutation")
	}
	if zmCountZone(gs.Seats[0].Graveyard, "Dead Bear") != 0 {
		t.Error("card must leave the graveyard")
	}
	if zmCountZone(gs.Seats[0].Library, "Dead Bear") != 1 {
		t.Error("card must be in the library exactly once")
	}
	zmAssertConserved(t, gs)
}

// ---------------------------------------------------------------------------
// Arm: exile target battlefield permanents
// ---------------------------------------------------------------------------

func TestZoneMoveResidual_ExileTwoTargetArtifacts(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")
	zmAddBattlefield(gs, 1, "Opp Relic A", 0, 0, "artifact")
	zmAddBattlefield(gs, 1, "Opp Relic B", 0, 0, "artifact")

	if !resolveZoneMoveResidual(gs, src, "exile two target artifacts") {
		t.Fatal("exile arm must report a mutation")
	}
	if got := len(gs.Seats[1].Battlefield); got != 0 {
		t.Errorf("both artifacts must leave the battlefield; %d left", got)
	}
	if got := len(gs.Seats[1].Exile); got != 2 {
		t.Errorf("both artifacts must be in exile; exile=%d", got)
	}
	zmAssertConserved(t, gs)
}

// ---------------------------------------------------------------------------
// Arm: exile the top card(s) of your library
// ---------------------------------------------------------------------------

func TestZoneMoveResidual_ExileTopCardOfLibrary(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")
	zmAddLibrary(gs, 0, "Top Card", "creature")
	zmAddLibrary(gs, 0, "Second Card", "creature")

	if !resolveZoneMoveResidual(gs, src, "exile the top card of your library") {
		t.Fatal("exile-library-top arm must report a mutation")
	}
	if zmCountZone(gs.Seats[0].Exile, "Top Card") != 1 {
		t.Error("the top card must be in exile")
	}
	if got := len(gs.Seats[0].Library); got != 1 {
		t.Errorf("library must have 1 card left, got %d", got)
	}
	zmAssertConserved(t, gs)
}

// ---------------------------------------------------------------------------
// Arm: exile cards from your own graveyard
// ---------------------------------------------------------------------------

func TestZoneMoveResidual_ExileInstantFromOwnGraveyard(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")
	zmAddGraveyard(gs, 0, "Dead Bolt", "instant")
	zmAddGraveyard(gs, 0, "Dead Bear", "creature")

	if !resolveZoneMoveResidual(gs, src, "exile an instant or sorcery card from your graveyard") {
		t.Fatal("exile-from-graveyard arm must report a mutation")
	}
	if zmCountZone(gs.Seats[0].Exile, "Dead Bolt") != 1 {
		t.Error("the instant must be in exile")
	}
	if zmCountZone(gs.Seats[0].Graveyard, "Dead Bear") != 1 {
		t.Error("the creature must stay in the graveyard")
	}
	zmAssertConserved(t, gs)
}

// ---------------------------------------------------------------------------
// Arm: search your library
// ---------------------------------------------------------------------------

func TestZoneMoveResidual_SearchLibraryForForestsOntoBattlefieldTapped(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")
	zmAddLibrary(gs, 0, "Forest A", "land", "forest", "basic")
	zmAddLibrary(gs, 0, "Forest B", "land", "forest", "basic")
	zmAddLibrary(gs, 0, "Mountain", "land", "mountain", "basic")

	if !resolveZoneMoveResidual(gs, src,
		"search your library for up to two basic land cards, put them onto the battlefield tapped, then shuffle") {
		t.Fatal("library-search arm must report a mutation")
	}
	lands := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p != nil && p.Card != nil && cardHasType(p.Card, "land") {
			lands++
			if !p.Tapped {
				t.Error("fetched land must enter tapped")
			}
		}
	}
	if lands != 2 {
		t.Errorf("want 2 fetched lands on the battlefield, got %d", lands)
	}
	if got := len(gs.Seats[0].Library); got != 1 {
		t.Errorf("library must be down to 1 card, got %d", got)
	}
	zmAssertConserved(t, gs)
}

func TestZoneMoveResidual_SearchLibraryIntoHand(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")
	zmAddLibrary(gs, 0, "Deck Bear", "creature")

	if !resolveZoneMoveResidual(gs, src,
		"search your library for a creature card, reveal it, put it into your hand, then shuffle") {
		t.Fatal("library-search-to-hand arm must report a mutation")
	}
	if !zmHandHas(gs, 0, "Deck Bear") {
		t.Error("fetched creature must be in hand")
	}
	zmAssertConserved(t, gs)
}

// ---------------------------------------------------------------------------
// Arm: mill N, then return from graveyard
// ---------------------------------------------------------------------------

func TestZoneMoveResidual_MillThenReturnCreatureToHand(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")
	zmAddLibrary(gs, 0, "Milled Bear", "creature")
	zmAddLibrary(gs, 0, "Milled Land", "land")
	zmAddLibrary(gs, 0, "Deck Remainder", "creature")

	if !resolveZoneMoveResidual(gs, src,
		"mill two cards, then you may return a creature card from your graveyard to your hand") {
		t.Fatal("mill-then-recur arm must report a mutation")
	}
	if got := len(gs.Seats[0].Library); got != 1 {
		t.Errorf("two cards must be milled; library=%d", got)
	}
	if !zmHandHas(gs, 0, "Milled Bear") {
		t.Error("the milled creature must be recurred to hand")
	}
	if zmCountZone(gs.Seats[0].Graveyard, "Milled Land") != 1 {
		t.Error("the milled land must stay in the graveyard")
	}
	zmAssertConserved(t, gs)
}

// ---------------------------------------------------------------------------
// Arm: opponent graveyard -> that opponent's hand
// ---------------------------------------------------------------------------

func TestZoneMoveResidual_ReturnFromOpponentGraveyardToTheirHand(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")
	zmAddGraveyard(gs, 1, "Their Dead Bear", "creature")

	if !resolveZoneMoveResidual(gs, src, "return target card from an opponent's graveyard to their hand") {
		t.Fatal("opponent-graveyard arm must report a mutation")
	}
	if zmCountZone(gs.Seats[1].Hand, "Their Dead Bear") != 1 {
		t.Error("card must land in the OPPONENT's hand, not the controller's")
	}
	if zmCountZone(gs.Seats[0].Hand, "Their Dead Bear") != 0 {
		t.Error("card must not end up in the controller's hand")
	}
	zmAssertConserved(t, gs)
}

// ---------------------------------------------------------------------------
// The no-log-only-arms property
// ---------------------------------------------------------------------------

// A recognized wording with nothing to move must return FALSE, so the
// node stays on the residual telemetry census. This is the property that
// distinguishes this file from reResReturnFromGY (which logs
// "return_from_gy" and returns nothing to anywhere).
func TestZoneMoveResidual_RecognizedButNothingToMoveReturnsFalse(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"empty graveyard recurse", "return two target creature cards from your graveyard to your hand"},
		{"empty graveyard reanimate", "return a creature card from your graveyard to the battlefield"},
		{"empty graveyard to library", "put any number of target creature cards from your graveyard on top of your library"},
		{"empty library search", "search your library for a creature card, put it onto the battlefield, then shuffle"},
		{"empty library exile top", "exile the top card of your library"},
		{"no bounce target", "return two target creatures to their owners' hands"},
		{"no exile target", "exile two target artifacts"},
		{"empty graveyard exile", "exile an instant or sorcery card from your graveyard"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gs := zmTestGame(t)
			src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")
			before := zmZoneCounts(gs)
			if resolveZoneMoveResidual(gs, src, tc.text) {
				t.Errorf("must return false when nothing could move: %q", tc.text)
			}
			if !zmCountsEqual(before, zmZoneCounts(gs)) {
				t.Errorf("no-op path must not move anything: %q", tc.text)
			}
		})
	}
}

// Wordings this lane deliberately refuses. Each is either a REPLACEMENT
// effect (not an effect at all), or depends on a referent / pending set
// the engine does not represent. Returning false keeps them visible on
// the census instead of resolving them wrongly.
func TestZoneMoveResidual_InertWordingsReturnFalse(t *testing.T) {
	texts := []string{
		// Replacement effects — "instead" modifies a zone change
		// happening elsewhere; there is no event to replace here.
		"exile it instead",
		"exile it instead of putting it anywhere else",
		"exile that card instead",
		"put it onto the battlefield instead of putting it into your graveyard",
		"return it to its owner's hand instead",
		"return a card from your graveyard to your hand instead",
		// Referent established by a prior clause in the same resolution.
		"put those cards onto the battlefield tapped, then shuffle",
		"put it onto the battlefield",
		"exile the tokens",
		"return the exiled cards to their owner's hand",
		"put that card into your hand",
		// "from among them" — no pending-set representation exists.
		"you may put a creature card from among them onto the battlefield",
		"you may put a creature card from among them onto the battlefield tapped and attacking",
		"mill four cards, then you may put a creature or land card from among the milled cards on top of your library",
		// Condition depending on a prior clause's result.
		"return target card from your graveyard to your hand if it shares a card type with the card exiled this way",
		// Unbound counts.
		"return x target creature cards from your graveyard to your hand",
		"search your library for up to x basic land cards, where x is your speed",
		"return half the creatures they control to their owner's hand, rounded up",
		// Battlefield-entry modifiers with no primitive here.
		"return it to the battlefield tapped and transformed under its owner's control",
		"return this card from your graveyard to the battlefield attached to target creature",
		"return this card from your graveyard to the battlefield tapped with a finality counter on it",
		// Compound / chained.
		"return it to its owner's hand, then scry 2",
		"return target creature to its owner's hand unless its controller pays {1}",
		"return target creature and all auras attached to it to their owners' hands",
	}
	for _, text := range texts {
		t.Run(text, func(t *testing.T) {
			gs := zmTestGame(t)
			src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")
			// Give every zone something to move so a false return is a
			// real refusal and not an empty-zone accident.
			zmAddBattlefield(gs, 1, "Opp Bear", 2, 2, "creature")
			zmAddBattlefield(gs, 1, "Opp Relic", 0, 0, "artifact")
			zmAddGraveyard(gs, 0, "Dead Bear", "creature")
			zmAddGraveyard(gs, 1, "Their Dead Bear", "creature")
			zmAddLibrary(gs, 0, "Deck Bear", "creature")
			before := zmZoneCounts(gs)
			if resolveZoneMoveResidual(gs, src, text) {
				t.Errorf("must refuse (return false): %q", text)
			}
			if !zmCountsEqual(before, zmZoneCounts(gs)) {
				t.Errorf("refused wording must not mutate state: %q", text)
			}
			zmAssertConserved(t, gs)
		})
	}
}

// ---------------------------------------------------------------------------
// Zone conservation across the whole lane
// ---------------------------------------------------------------------------

// Drive every mutating arm in sequence against one game and assert, after
// each step, that no card is duplicated (checkCardIdentity) and none has
// been fabricated or lost (ZoneConservationStrict). Zone movement is
// where this engine's duplication bugs live (Dread, Adric, God-Eternal
// Oketra, Cerulean Sphinx); this is the gate for the whole file.
func TestZoneMoveResidual_ZoneConservationAcrossAllArms(t *testing.T) {
	gs := zmTestGame(t)
	src := zmAddBattlefield(gs, 0, "Residual Source", 0, 0, "enchantment")

	zmAddBattlefield(gs, 1, "Opp Bear A", 2, 2, "creature")
	zmAddBattlefield(gs, 1, "Opp Bear B", 2, 2, "creature")
	zmAddBattlefield(gs, 1, "Opp Relic", 0, 0, "artifact")
	zmAddGraveyard(gs, 0, "Dead Bear A", "creature")
	zmAddGraveyard(gs, 0, "Dead Bear B", "creature")
	zmAddGraveyard(gs, 0, "Dead Bolt", "instant")
	zmAddGraveyard(gs, 1, "Their Dead Bear", "creature")
	for i := 0; i < 6; i++ {
		zmAddLibrary(gs, 0, "Deck Bear", "creature")
	}
	zmAddLibrary(gs, 0, "Deck Forest", "land", "forest", "basic")

	steps := []string{
		"return two target creatures to their owners' hands",
		"exile two target artifacts",
		"return a creature card from your graveyard to the battlefield tapped",
		"return a creature card from your graveyard to your hand",
		"return target card from an opponent's graveyard to their hand",
		"exile an instant or sorcery card from your graveyard",
		"search your library for a basic land card, put it onto the battlefield tapped, then shuffle",
		"mill two cards, then return a creature card from your graveyard to your hand",
		"put any number of target creature cards from your graveyard on top of your library",
		"shuffle any number of target creature cards from your graveyard into your library",
		"exile the top card of your library",
		"return ~ to its owner's hand",
	}
	for i, text := range steps {
		resolveZoneMoveResidual(gs, src, text)
		if err := checkCardIdentity(gs); err != nil {
			t.Fatalf("step %d (%q) duplicated a card: %v", i, text, err)
		}
		if err, ran := ZoneConservationStrict(gs); ran && err != nil {
			t.Fatalf("step %d (%q) broke the zone census: %v", i, text, err)
		}
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func zmHandHas(gs *GameState, seat int, name string) bool {
	return zmCountZone(gs.Seats[seat].Hand, name) > 0
}

func zmAssertConserved(t *testing.T, gs *GameState) {
	t.Helper()
	if err := checkCardIdentity(gs); err != nil {
		t.Fatalf("card duplicated across zones: %v", err)
	}
	if err, ran := ZoneConservationStrict(gs); ran && err != nil {
		t.Fatalf("zone census broken: %v", err)
	}
}
