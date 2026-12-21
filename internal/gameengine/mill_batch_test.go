package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

func mothmanFixture(t *testing.T, seats int) (*GameState, *Permanent) {
	t.Helper()
	gs := newTestGame(t, seats)
	installStubHats(gs)
	m := addTestPerm(gs, 0, "The Wise Mothman", "creature")
	m.Card.BasePower, m.Card.BaseToughness = 3, 3
	return gs, m
}

func millFixtureCreature(gs *GameState, seat int, name string) *Permanent {
	p := addTestPerm(gs, seat, name, "creature")
	p.Card.BasePower, p.Card.BaseToughness = 2, 2
	return p
}

func mothmanTriggerCount(gs *GameState) int {
	n := 0
	for _, e := range gs.EventLog {
		if e.Kind == "triggered_ability" && e.Source == "The Wise Mothman" {
			n++
		}
	}
	return n
}

func TestMillBatch_MultiPlayerSingleMothmanTrigger(t *testing.T) {
	gs, m := mothmanFixture(t, 4)
	p := millFixtureCreature(gs, 0, "Friend")
	q := millFixtureCreature(gs, 0, "Friend Two")
	extra := millFixtureCreature(gs, 0, "Friend Three")
	enemy := millFixtureCreature(gs, 1, "Enemy")
	for i := 1; i < 4; i++ {
		gs.Seats[i].Library = millLib(i, 4)
	}
	resolveMill(gs, m, &gameast.Mill{Count: *gameast.NumInt(1), Target: gameast.EachOpponent()})
	if mothmanTriggerCount(gs) != 1 || countEventsOfKind(gs, "mill_batch") != 1 {
		t.Fatalf("expected one batch and one trigger: %d, %d", countEventsOfKind(gs, "mill_batch"), mothmanTriggerCount(gs))
	}
	sum := 0
	for _, x := range []*Permanent{m, p, q, extra} {
		n := x.Counters["+1/+1"]
		if n > 1 {
			t.Fatal("duplicate counter target")
		}
		sum += n
	}
	if sum != 3 || enemy.Counters["+1/+1"] != 0 {
		t.Fatalf("friendly counters %d enemy %d", sum, enemy.Counters["+1/+1"])
	}
	for i := 1; i < 4; i++ {
		if len(gs.Seats[i].Graveyard) != 1 || gs.Seats[i].Turn.Milled != 1 {
			t.Fatalf("seat %d not milled", i)
		}
	}
}

func TestMillBatch_SeparateInstructionsSeparateTriggers(t *testing.T) {
	gs, m := mothmanFixture(t, 2)
	gs.Seats[1].Library = millLib(1, 6)
	opened := BeginTriggerBatch(gs)
	MillCards(gs, 1, 2, m, "mill")
	MillCards(gs, 1, 2, m, "mill")
	if m.Counters["+1/+1"] != 0 || len(gs.pendingTriggers) != 2 {
		t.Fatalf("must defer two distinct triggers: counters=%d pending=%d", m.Counters["+1/+1"], len(gs.pendingTriggers))
	}
	EndTriggerBatch(gs, opened)
	if m.Counters["+1/+1"] != 2 || mothmanTriggerCount(gs) != 2 {
		t.Fatalf("wrong two-trigger result: %d, %d", m.Counters["+1/+1"], mothmanTriggerCount(gs))
	}
}

func TestMillBatch_AllLandsZeroAndNonMillDoNotTrigger(t *testing.T) {
	gs, m := mothmanFixture(t, 2)
	gs.Seats[1].Library = millLib(1, 4)
	gs.Seats[1].Library[0].Types = []string{"land"}
	gs.Seats[1].Library[1].Types = []string{"land"}
	MillCards(gs, 1, 0, m, "mill")
	MillCards(gs, 1, 2, m, "mill")
	MoveCard(gs, gs.Seats[1].Library[0], 1, "library", "graveyard", "surveil")
	if m.Counters["+1/+1"] != 0 || mothmanTriggerCount(gs) != 0 || countEventsOfKind(gs, "mill_batch") != 1 {
		t.Fatal("zero, land-only or non-mill incorrectly triggered Mothman")
	}
}

func TestMillBatch_SelfMillAndReplacementAmount(t *testing.T) {
	gs, m := mothmanFixture(t, 2)
	p := millFixtureCreature(gs, 0, "Friend")
	q := millFixtureCreature(gs, 0, "Friend Two")
	addTestPerm(gs, 0, "The Water Crystal", "artifact")
	gs.Seats[0].Library = millLib(0, 3)
	gs.Seats[1].Library = millLib(1, 3)
	gs.Seats[1].Library[0].Types = []string{"land"}
	r := MillBatch(gs, []MillRequest{{0, 1}, {1, 1}}, m, "mill")
	if len(r) != 2 || len(r[0].Cards) != 1 || len(r[1].Cards) != 3 {
		t.Fatal("incorrect replacements or library cap")
	}
	if m.Counters["+1/+1"] != 1 || p.Counters["+1/+1"] != 1 || q.Counters["+1/+1"] != 1 || mothmanTriggerCount(gs) != 1 {
		t.Fatal("X should be 3 from all affected players")
	}
}

func TestMillBatch_ShroudAndPhasingAndHexproof(t *testing.T) {
	gs, m := mothmanFixture(t, 2)
	shroud := millFixtureCreature(gs, 0, "Shrouded")
	shroud.Card.AST = &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Keyword{Name: "shroud"}}}
	phased := millFixtureCreature(gs, 0, "Phased")
	phased.PhasedOut = true
	hex := millFixtureCreature(gs, 0, "Hexproof")
	hex.Card.AST = &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Keyword{Name: "hexproof"}}}
	gs.Seats[1].Library = millLib(1, 6)
	MillCards(gs, 1, 5, m, "mill")
	if m.Counters["+1/+1"] != 1 || hex.Counters["+1/+1"] != 1 || shroud.Counters["+1/+1"] != 0 || phased.Counters["+1/+1"] != 0 {
		t.Fatalf("bad targeting m=%d hex=%d shroud=%d phased=%d", m.Counters["+1/+1"], hex.Counters["+1/+1"], shroud.Counters["+1/+1"], phased.Counters["+1/+1"])
	}
}

func TestMillBatch_NoRetargetAfterAnnouncement(t *testing.T) {
	gs, m := mothmanFixture(t, 2)
	p := millFixtureCreature(gs, 0, "Friend")
	gs.Seats[1].Library = millLib(1, 4)
	opened := BeginTriggerBatch(gs)
	MillCards(gs, 1, 1, m, "mill")
	items := gs.pendingTriggers
	gs.pendingTriggers = nil
	EndTriggerBatch(gs, opened)
	if len(items) != 1 {
		t.Fatal("expected one pending trigger")
	}
	PushSimultaneousTriggers(gs, items)
	if len(items[0].Targets) != 1 {
		t.Fatal("expected one announced target")
	}
	target := items[0].Targets[0].Permanent
	target.PhasedOut = true
	ResolveStackTop(gs)
	if m.Counters["+1/+1"] != 0 || p.Counters["+1/+1"] != 0 {
		t.Fatal("illegal target was replaced or received a counter")
	}
}

func TestMillBatch_TriggerSurvivesSourceLeaving(t *testing.T) {
	gs, m := mothmanFixture(t, 2)
	p := millFixtureCreature(gs, 0, "Friend")
	gs.Seats[1].Library = millLib(1, 3)
	opened := BeginTriggerBatch(gs)
	MillCards(gs, 1, 2, m, "mill")
	gs.Seats[0].Battlefield = []*Permanent{p}
	EndTriggerBatch(gs, opened)
	if p.Counters["+1/+1"] != 1 || m.Counters["+1/+1"] != 0 {
		t.Fatal("source leaving should not cancel an existing trigger")
	}
}

func TestMillBatch_NoTriggerFromPhasedOutMothman(t *testing.T) {
	gs, m := mothmanFixture(t, 2)
	m.PhasedOut = true
	gs.Seats[1].Library = millLib(1, 3)
	MillCards(gs, 1, 2, m, "mill")
	if mothmanTriggerCount(gs) != 0 {
		t.Fatal("phased-out Mothman triggered")
	}
}

func TestMillBatch_RadiationResolvesBeforeCounterTrigger(t *testing.T) {
	gs, m := mothmanFixture(t, 2)
	gs.Active = 1
	gs.Seats[1].Library = millLib(1, 3)
	gs.Seats[1].Flags["rad_counters"] = 2
	FireRadCounterTriggers(gs)
	rad, push := -1, -1
	for i, e := range gs.EventLog {
		if e.Kind == "rad_trigger" {
			rad = i
		}
		if e.Kind == "stack_push" && e.Source == "The Wise Mothman" {
			push = i
		}
	}
	if rad < 0 || push <= rad || gs.Seats[1].Life != gs.Seats[1].StartingLife-2 || m.Counters["+1/+1"] != 1 {
		t.Fatalf("radiation did not finish before trigger: rad=%d push=%d", rad, push)
	}
}

func TestMillBatch_RestInPeaceStillMilled(t *testing.T) {
	gs, m := mothmanFixture(t, 2)
	rip := addTestPerm(gs, 0, "Rest in Peace", "enchantment")
	RegisterReplacementsForPermanent(gs, rip)
	gs.Seats[1].Library = millLib(1, 3)
	r := MillCards(gs, 1, 2, m, "mill")
	if len(r) != 2 || len(gs.Seats[1].Exile) != 2 || len(gs.Seats[1].Graveyard) != 0 || m.Counters["+1/+1"] != 1 {
		t.Fatal("exile-redirection mill should still count as milling")
	}
}

func TestMillBatch_ZeroTargetsDoesNotFallbackToSource(t *testing.T) {
	gs, m := mothmanFixture(t, 2)
	m.Card.AST = &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Keyword{Name: "shroud"}}}
	gs.Seats[1].Library = millLib(1, 3)
	MillCards(gs, 1, 2, m, "mill")
	if mothmanTriggerCount(gs) != 1 || m.Counters["+1/+1"] != 0 {
		t.Fatal("optional zero-target trigger must not choose itself")
	}
}
