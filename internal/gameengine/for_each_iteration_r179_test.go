package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// r179 — for_each. Every set clause and body clause in this file is
// VERBATIM from a for_each node in the 2026-10-16 AST dataset; the card
// each one comes from is named in the test.
//
// Calibration against the pre-r179 tree: evalCondition has no "for_each"
// case, so every Conditional here fell through to the fail-closed default
// and the body never ran. Each positive assertion below therefore reads
// "0 tokens / 0 mana / 0 counters" on the unpatched engine.

func r179Seat(t *testing.T, seats int) (*GameState, *Permanent) {
	t.Helper()
	gs := NewGameState(seats, rand.New(rand.NewSource(1179)), nil)
	src := &Permanent{
		Card: &Card{Name: "R179 Source", Types: []string{"creature"},
			BasePower: 1, BaseToughness: 1},
		Controller: 0, Owner: 0,
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	return gs, src
}

func r179ForEachPerm(gs *GameState, seat int, name string, types []string, colors []string) *Permanent {
	p := &Permanent{
		Card: &Card{Name: name, Types: types, Colors: colors,
			BasePower: 1, BaseToughness: 1},
		Controller: seat, Owner: seat,
	}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	return p
}

func r179ForEach(gs *GameState, src *Permanent, set, bodyText string, body gameast.Effect) bool {
	args := []interface{}{set}
	if bodyText != "" {
		args = append(args, bodyText)
	}
	return resolveForEach(gs, src, &gameast.Conditional{
		Condition: &gameast.Condition{Kind: "for_each", Args: args},
		Body:      body,
	})
}

func r179CountTokens(gs *GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsToken() {
			n++
		}
	}
	return n
}

func r179Token() *gameast.CreateToken {
	pt := [2]int{1, 1}
	return &gameast.CreateToken{
		Count: gameast.NumberOrRef{IsInt: true, Int: 1},
		PT:    &pt, Types: []string{"creature", "rabbit"}, Color: []string{"white"},
	}
}

// ---------------------------------------------------------------------
// Arm 1 — "for each token you control" (Cadira, Caller of the Small).
// Also pins CR 608.2h: the count is determined ONCE, so the Rabbits this
// effect creates must not feed back into their own count.
// ---------------------------------------------------------------------

func TestR179_TokenYouControl_SnapshotsCountOnce(t *testing.T) {
	gs, src := r179Seat(t, 4)
	for i := 0; i < 3; i++ {
		r179ForEachPerm(gs, 0, "Rabbit", []string{"creature", "token"}, []string{"white"})
	}
	if !r179ForEach(gs, src, "token you control",
		"create a 1/1 white rabbit creature token", r179Token()) {
		t.Fatal("for_each arm declined 'token you control' — gate regression")
	}
	// 3 pre-existing tokens + exactly 3 new ones. An unsnapshotted count
	// would run away to the iteration cap.
	if got := r179CountTokens(gs, 0); got != 6 {
		t.Errorf("tokens = %d, want 6 (3 seeded + 3 created, count snapshotted per CR 608.2h)", got)
	}
}

// ---------------------------------------------------------------------
// Arm 2 — "for each opponent" / "for each player".
// ---------------------------------------------------------------------

func TestR179_EachOpponent_CountsLivingOpponents(t *testing.T) {
	gs, src := r179Seat(t, 4)
	// "For each opponent, you create a 2/1 black Villain creature token
	// with menace." — Endless Ranks of HYDRA.
	if !r179ForEach(gs, src, "opponent",
		"you create a 2/1 black villain creature token with menace", r179Token()) {
		t.Fatal("for_each arm declined 'opponent'")
	}
	if got := r179CountTokens(gs, 0); got != 3 {
		t.Errorf("tokens = %d, want 3 (one per opponent in a 4-seat game)", got)
	}
	// An eliminated seat stops being an opponent.
	gs.Seats[0].Battlefield = gs.Seats[0].Battlefield[:1]
	gs.Seats[2].Lost = true
	r179ForEach(gs, src, "opponent", "", r179Token())
	if got := r179CountTokens(gs, 0); got != 2 {
		t.Errorf("tokens = %d, want 2 after one opponent was eliminated", got)
	}
}

func TestR179_EachPlayer_CountsAllLivingSeats(t *testing.T) {
	gs, src := r179Seat(t, 4)
	n, ok := forEachIterationCount(gs, src, "player")
	if !ok || n != 4 {
		t.Errorf("'player' = (%d,%v), want (4,true)", n, ok)
	}
	gs.Seats[3].Lost = true
	if n, ok = forEachIterationCount(gs, src, "each player"); !ok || n != 3 {
		t.Errorf("'each player' after one elimination = (%d,%v), want (3,true)", n, ok)
	}
}

// ---------------------------------------------------------------------
// Arm 3 — "for each color among permanents you control, add one mana of
// that color" (Bloom Tender, Faeburrow Elder). These are mana dorks whose
// entire function was inert.
// ---------------------------------------------------------------------

func TestR179_ColorAmongPermanents_AddsOneManaPerColor(t *testing.T) {
	gs, src := r179Seat(t, 4)
	r179ForEachPerm(gs, 0, "G thing", []string{"creature"}, []string{"G"})
	r179ForEachPerm(gs, 0, "W thing", []string{"creature"}, []string{"W"})
	r179ForEachPerm(gs, 0, "GW thing", []string{"creature"}, []string{"G", "W"})
	r179ForEachPerm(gs, 0, "Rock", []string{"artifact"}, nil)

	if !r179ForEach(gs, src, "color among permanents you control",
		"add one mana of that color", &gameast.AddMana{AnyColorCount: 1}) {
		t.Fatal("for_each arm declined the Bloom Tender clause")
	}
	if got := gs.Seats[0].Mana.Total(); got != 2 {
		t.Errorf("mana = %d, want 2 (G and W are the 2 distinct colors)", got)
	}
}

func TestR179_ColorAmongMonocoloredPermanents(t *testing.T) {
	gs, src := r179Seat(t, 4)
	r179ForEachPerm(gs, 0, "G thing", []string{"creature"}, []string{"G"})
	r179ForEachPerm(gs, 0, "UB thing", []string{"creature"}, []string{"U", "B"})
	// Tarnation Vista counts colors among MONOCOLORED permanents only, so
	// the UB permanent contributes nothing.
	n, ok := forEachIterationCount(gs, src, "color among monocolored permanents you control")
	if !ok || n != 1 {
		t.Errorf("monocolored colors = (%d,%v), want (1,true)", n, ok)
	}
	// The source itself is colorless and must not inflate the count.
	if n, ok = forEachIterationCount(gs, src, "color among permanents you control"); !ok || n != 3 {
		t.Errorf("all colors = (%d,%v), want (3,true)", n, ok)
	}
}

// ---------------------------------------------------------------------
// Arm 4 — "for each <kind> counter on it" (Eumidian Hatchery). CR 608.2h
// last-known-information: this is a dies-trigger, so the count is read off
// a permanent that has already left the battlefield.
// ---------------------------------------------------------------------

func TestR179_CountersOnSelf_UsesLastKnownInformation(t *testing.T) {
	gs, src := r179Seat(t, 4)
	PutCountersTriggered(gs, src, "hatchling", 4, src)
	// Take the source off the battlefield, as the dies-trigger would have.
	gs.Seats[0].Battlefield = nil
	if !r179ForEach(gs, src, "hatchling counter on it",
		"create a 1/1 black insect creature token with flying", r179Token()) {
		t.Fatal("for_each arm declined 'hatchling counter on it'")
	}
	if got := r179CountTokens(gs, 0); got != 4 {
		t.Errorf("tokens = %d, want 4 (one per hatchling counter, read from LKI)", got)
	}
}

// ---------------------------------------------------------------------
// Arm 5 — graveyard counts (Bladewing, Deathless Tyrant; Vraska).
// ---------------------------------------------------------------------

func TestR179_CreatureCardInYourGraveyard(t *testing.T) {
	gs, src := r179Seat(t, 4)
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard,
		&Card{Name: "A", Types: []string{"creature"}},
		&Card{Name: "B", Types: []string{"creature"}},
		&Card{Name: "C", Types: []string{"instant"}},
	)
	n, ok := forEachIterationCount(gs, src, "creature card in your graveyard")
	if !ok || n != 2 {
		t.Errorf("creature cards in gy = (%d,%v), want (2,true)", n, ok)
	}
	if n, ok = forEachIterationCount(gs, src, "card in your graveyard"); !ok || n != 3 {
		t.Errorf("all cards in gy = (%d,%v), want (3,true)", n, ok)
	}
}

// ---------------------------------------------------------------------
// Arm 6 — subtype counts, including the two-subtype disjunction
// (Hollowhenge Overlord) and the plain "<type> you control"
// (Crescent Island Temple's "shrine you control").
// ---------------------------------------------------------------------

func TestR179_EitherSubtypeAndPlainTypeCounts(t *testing.T) {
	gs, src := r179Seat(t, 4)
	r179ForEachPerm(gs, 0, "W1", []string{"creature", "wolf"}, []string{"G"})
	r179ForEachPerm(gs, 0, "W2", []string{"creature", "werewolf"}, []string{"G"})
	r179ForEachPerm(gs, 0, "Bear", []string{"creature", "bear"}, []string{"G"})

	n, ok := forEachIterationCount(gs, src, "creature you control that's a wolf or a werewolf")
	if !ok || n != 2 {
		t.Errorf("wolf-or-werewolf = (%d,%v), want (2,true)", n, ok)
	}
	r179ForEachPerm(gs, 0, "Shrine A", []string{"enchantment", "shrine"}, []string{"R"})
	r179ForEachPerm(gs, 0, "Shrine B", []string{"enchantment", "shrine"}, []string{"R"})
	if n, ok = forEachIterationCount(gs, src, "shrine you control"); !ok || n != 2 {
		t.Errorf("shrines = (%d,%v), want (2,true)", n, ok)
	}
}

// ---------------------------------------------------------------------
// GATE CALIBRATION. Each case below is a node that MUST keep hitting the
// census rather than get a guessed answer. These are the assertions that
// make the arm honest, and they are the ones that fail if someone widens
// a gate without widening the binding.
// ---------------------------------------------------------------------

// TestR179_BodyAnaphorIsRefused — the central safety property. A body whose
// text references the iterated element must be refused even when its
// STRUCTURE passes, because repeating it N times applies it to the same
// object N times instead of once per element.
func TestR179_BodyAnaphorIsRefused(t *testing.T) {
	gs, src := r179Seat(t, 4)
	cases := []struct {
		card, set, body string
	}{
		// Turf War — CounterMod body, structurally additive, but "that
		// player" is the whole content of the instruction.
		{"Turf War", "player", "put a contested counter on target land that player controls"},
		// Olinda the Oblivious.
		{"Olinda the Oblivious", "opponent",
			"put an odor counter on up to one target creature that player controls without an odor counter on it"},
		// Bloom Tender's shape with the colour referent — the arm accepts
		// this one ONLY because the mana pool is colourless-bucketed; the
		// anaphor gate still has to see it, which this case proves.
		{"Acererak the Archlich", "opponent",
			"you create a 2/2 black zombie creature token unless that player sacrifices a creature of their choice"},
		// Clay Champion.
		{"Clay Champion", "opponent", "put a +1/+1 counter on each of them"},
		// Rampage of the Clans.
		{"Rampage of the Clans", "permanent destroyed this way",
			"its controller creates a 3/3 green centaur creature token"},
	}
	for _, c := range cases {
		if forEachBodyIsElementIndependent(r179Token(), c.body) {
			t.Errorf("%s: body accepted as element-independent, must be refused: %q",
				c.card, c.body)
		}
		if r179ForEach(gs, src, c.set, c.body, r179Token()) {
			t.Errorf("%s: for_each arm HANDLED a body that needs a binding: %q",
				c.card, c.body)
		}
	}
	if got := r179CountTokens(gs, 0); got != 0 {
		t.Errorf("refused bodies still produced %d tokens", got)
	}
}

// TestR179_UnsafeBodyKindsAreRefused — the allowlist. Each kind here is a
// family the census counted and nobody has classified; they must stay on
// the census.
func TestR179_UnsafeBodyKindsAreRefused(t *testing.T) {
	bodies := map[string]gameast.Effect{
		// Bronzebeak Foragers — "exile up to one target nonland permanent
		// that player controls". 9 Exile bodies in the corpus.
		"exile": &gameast.Exile{Target: gameast.Filter{Base: "permanent"}},
		// Sylvan Primordial — 3 Destroy bodies.
		"destroy": &gameast.Destroy{Target: gameast.Filter{Base: "permanent"}},
		// Oko, the Ringleader — 10 CopyPermanent bodies.
		"copy_permanent": &gameast.CopyPermanent{Target: gameast.Filter{Base: "it"}},
		// Tri-Sentinel — 2 Damage bodies.
		"damage": &gameast.Damage{Amount: gameast.NumberOrRef{IsInt: true, Int: 3}},
		// Hammers of Moradin / Nihiloor — 53 Modification bodies, the
		// second-biggest family after the unparsed ones.
		"modification": &gameast.ModificationEffect{ModKind: "tap_untap_effect"},
	}
	for name, body := range bodies {
		if forEachBodyIsElementIndependent(body, "") {
			t.Errorf("body kind %q accepted; it is not on the calibrated allowlist", name)
		}
	}
}

// TestR179_TargetedAndDerivedBodiesAreRefused — the two structural traps.
func TestR179_TargetedAndDerivedBodiesAreRefused(t *testing.T) {
	// A targeted body: the referent was dropped, so the engine would pick
	// an arbitrary target on each iteration.
	targeted := &gameast.CounterMod{
		Op: "put", Count: gameast.NumberOrRef{IsInt: true, Int: 1},
		CounterKind: "+1/+1",
		Target:      gameast.Filter{Base: "creature", Targeted: true},
	}
	if forEachBodyIsElementIndependent(targeted, "") {
		t.Error("a targeted body was accepted")
	}
	// Sovereign Okinec Ahau — "put a number of +1/+1 counters on that
	// creature equal to the difference". The AMOUNT is element-derived.
	derived := &gameast.CounterMod{
		Op: "put", Count: gameast.NumberOrRef{IsStr: true, Str: "var"},
		CounterKind: "+1/+1", Target: gameast.Filter{Base: "self"},
	}
	if forEachBodyIsElementIndependent(derived, "") {
		t.Error("a body with a var (element-derived) count was accepted")
	}
	// A token that copies something is a copy of the ELEMENT.
	copyTok := r179Token()
	copyTok.IsCopyOf = &gameast.Filter{Base: "it"}
	if forEachBodyIsElementIndependent(copyTok, "") {
		t.Error("a copy-of token body was accepted")
	}
	// CounterMod "move"/"double" read the element's existing counters.
	for _, op := range []string{"move", "double"} {
		m := &gameast.CounterMod{
			Op: op, Count: gameast.NumberOrRef{IsInt: true, Int: 1},
			CounterKind: "+1/+1", Target: gameast.Filter{Base: "creature"},
		}
		if forEachBodyIsElementIndependent(m, "") {
			t.Errorf("CounterMod op=%q was accepted", op)
		}
	}
}

// TestR179_UncountableSetsAreRefused — the other half of the gate. These
// are the corpus's biggest set families and none of them is answerable from
// board state, so they must stay on the census.
func TestR179_UncountableSetsAreRefused(t *testing.T) {
	gs, src := r179Seat(t, 4)
	// 67 nodes are an effect-local tally ("this way"); 20 are a prior
	// choice; the rest are listed in FOREACH_CENSUS.md.
	uncountable := []string{
		"nonland card discarded this way",   // Seasoned Pyromancer
		"card discarded this way",           // Pyretic Charge
		"creature card milled this way",     // Necron Monolith
		"blue card exiled this way",         // Culmination of Studies
		"of them",                           // Soulfire Eruption
		"copy",                              // Eye of the Storm
		"opponent who can't",                // Refurbished Familiar
		"opponent who does",                 // Tempting Contract
		"{b}{b} spent to cast it",           // Bladecoil Serpent
		"creature token on the battlefield", // Parallel Evolution
		"different power among creatures on the battlefield", // Celestial Judgment
		"money vote",                // Expropriate
		"flip you win",              // Goblin Traprunner
		"untapped land you control", // state adjective, not a type
	}
	for _, s := range uncountable {
		if n, ok := forEachIterationCount(gs, src, s); ok {
			t.Errorf("set %q was counted as %d; it is not answerable from state", s, n)
		}
	}
	for _, s := range uncountable {
		if r179ForEach(gs, src, s, "create a token", r179Token()) {
			t.Errorf("for_each arm HANDLED uncountable set %q", s)
		}
	}
	if got := r179CountTokens(gs, 0); got != 0 {
		t.Errorf("refused sets still produced %d tokens", got)
	}
}

// TestR179_RecognizedButEmptySetIsZeroIterations — a recognized set whose
// count is currently 0 is HANDLED (zero iterations is the right answer),
// which is distinct from "not understood".
func TestR179_RecognizedButEmptySetIsZeroIterations(t *testing.T) {
	gs, src := r179Seat(t, 4)
	if !r179ForEach(gs, src, "token you control", "create a token", r179Token()) {
		t.Fatal("an empty-but-recognized set was not handled")
	}
	if got := r179CountTokens(gs, 0); got != 0 {
		t.Errorf("zero-iteration for_each created %d tokens", got)
	}
}

// TestR179_IterationCapBounds — defence in depth. Every recognized set is
// bounded by real objects, so the cap should never bind in practice; this
// pins that it exists, because an unbounded parsed repeat is the shape that
// has hung this engine before.
func TestR179_IterationCapBounds(t *testing.T) {
	gs, src := r179Seat(t, 4)
	PutCountersTriggered(gs, src, "hatchling", forEachMaxIterations+25, src)
	r179ForEach(gs, src, "hatchling counter on it", "create a token", r179Token())
	if got := r179CountTokens(gs, 0); got != forEachMaxIterations {
		t.Errorf("tokens = %d, want the cap %d", got, forEachMaxIterations)
	}
}

// TestR179_NonForEachConditionsAreUntouched — the arm must not capture any
// other condition kind.
func TestR179_NonForEachConditionsAreUntouched(t *testing.T) {
	gs, src := r179Seat(t, 4)
	for _, kind := range []string{"threshold", "repeat_n", "paid_optional_cost", "if", "raw"} {
		if resolveForEach(gs, src, &gameast.Conditional{
			Condition: &gameast.Condition{Kind: kind, Args: []interface{}{"opponent"}},
			Body:      r179Token(),
		}) {
			t.Errorf("for_each arm captured condition kind %q", kind)
		}
	}
	if got := r179CountTokens(gs, 0); got != 0 {
		t.Errorf("non-for_each conditions produced %d tokens", got)
	}
}

// TestR179_AddManaColorCarveOutIsNarrow — the single documented exception
// to the anaphor gate. It must apply to an AddMana body with exactly the
// colour clause, and to nothing else.
func TestR179_AddManaColorCarveOutIsNarrow(t *testing.T) {
	mana := &gameast.AddMana{AnyColorCount: 1}
	if !forEachBodyIsElementIndependent(mana, "add one mana of that color") {
		t.Error("the Bloom Tender clause was refused; the carve-out is dead")
	}
	// Same anaphor, different body kind → refused.
	if forEachBodyIsElementIndependent(r179Token(), "add one mana of that color") {
		t.Error("carve-out leaked to a non-AddMana body")
	}
	// AddMana body, a DIFFERENT anaphor → refused. Charmed Pendant's clause
	// is the colour one, but its SET is the milled card's mana cost; a body
	// naming any other element must not ride the carve-out.
	for _, bad := range []string{
		"add one mana of any color that player could produce",
		"add one mana of that color for each of them",
		"that player adds one mana of that color",
	} {
		if forEachBodyIsElementIndependent(mana, bad) {
			t.Errorf("carve-out accepted %q", bad)
		}
	}
}

// TestR179_AddManaArmIsPoolModelDependent — the carve-out above is legal
// only because resolveAddMana buckets every add as "any" colour. If the
// pool ever becomes colour-aware this test is the tripwire: it asserts the
// property the carve-out depends on, not the carve-out itself.
func TestR179_AddManaArmIsPoolModelDependent(t *testing.T) {
	gs, src := r179Seat(t, 2)
	resolveAddMana(gs, src, &gameast.AddMana{AnyColorCount: 1})
	if got := gs.Seats[0].Mana.Any; got != 1 {
		t.Fatalf("resolveAddMana no longer credits AnyColorCount to the Any "+
			"bucket (Any=%d). The for_each AddMana colour carve-out in "+
			"forEachAddManaColorOnly assumed a colourless-bucketed pool and "+
			"must now grow a real per-colour binding.", got)
	}
}

// TestR179_ShippedSetClausesAreVerbatimFromTheCorpus — closes the mirror
// risk in FOREACH_CENSUS.md.
//
// The census's "9 of 268" was computed by a Python script mirroring this
// package's gate. A mirror can drift from what it mirrors, so these set
// clauses are the strings the REAL parser emits for those 9 cards (verified
// by running scripts/parser.py over each card's oracle text), asserted
// against the real counter. If the parser's phrasing shifts or an arm is
// narrowed, the shipped set stops matching the published number here rather
// than silently in a document.
func TestR179_ShippedSetClausesAreVerbatimFromTheCorpus(t *testing.T) {
	gs, src := r179Seat(t, 4)
	// One of everything the arms count, so no clause answers 0 by accident.
	r179ForEachPerm(gs, 0, "G thing", []string{"creature", "wolf"}, []string{"G"})
	r179ForEachPerm(gs, 0, "Shrine", []string{"enchantment", "shrine"}, []string{"R"})
	r179ForEachPerm(gs, 0, "Tok", []string{"creature", "token"}, []string{"W"})
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard,
		&Card{Name: "Dead", Types: []string{"creature"}})
	PutCountersTriggered(gs, src, "hatchling", 1, src)

	for _, tc := range []struct{ card, set string }{
		{"Bloom Tender", "color among permanents you control"},
		{"Faeburrow Elder", "color among permanents you control"},
		{"Tarnation Vista", "color among monocolored permanents you control"},
		{"Cadira, Caller of the Small", "token you control"},
		{"Crescent Island Temple", "shrine you control"},
		{"Hollowhenge Overlord", "creature you control that's a wolf or a werewolf"},
		{"Bladewing, Deathless Tyrant", "creature card in your graveyard"},
		{"Eumidian Hatchery", "hatchling counter on it"},
		{"Vraska, Regal Gorgon", "creature card in your graveyard"},
	} {
		n, ok := forEachIterationCount(gs, src, tc.set)
		if !ok {
			t.Errorf("%s: set %q is no longer counted — the shipped node count "+
				"in FOREACH_CENSUS.md is now wrong", tc.card, tc.set)
			continue
		}
		if n < 1 {
			t.Errorf("%s: set %q counted %d on a board seeded to make it >=1",
				tc.card, tc.set, n)
		}
	}
}
