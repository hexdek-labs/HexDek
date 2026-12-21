package gameengine

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"testing"
)

func TestMillDrawPayoff_FathomDannyActualCounters(t *testing.T) {
	gs := newTestGame(t, 2)
	installStubHats(gs)
	f := millFixtureCreature(gs, 0, "Fathom Mage")
	millFixtureCreature(gs, 0, "Danny Pink")
	p := millFixtureCreature(gs, 0, "Friend")
	gs.Seats[0].Library = millLib(0, 20)
	PutCountersTriggered(gs, f, "+1/+1", 2, f)
	if len(gs.Seats[0].Hand) != 3 {
		t.Fatalf("Fathom 2 and Danny 1: hand=%d", len(gs.Seats[0].Hand))
	}
	PutCountersTriggered(gs, f, "+1/+1", 1, f)
	PutCountersTriggered(gs, p, "shield", 1, f)
	PutCountersTriggered(gs, p, "+1/+1", 1, f)
	if len(gs.Seats[0].Hand) != 5 {
		t.Fatalf("Fathom each counter and Danny first only: %d", len(gs.Seats[0].Hand))
	}
	gs.Turn++
	PutCountersTriggered(gs, p, "+1/+1", 1, f)
	if len(gs.Seats[0].Hand) != 6 {
		t.Fatal("Danny must reset each turn")
	}
}

func TestMillDrawPayoff_DannyArrivesLate(t *testing.T) {
	gs := newTestGame(t, 2)
	installStubHats(gs)
	p := millFixtureCreature(gs, 0, "Friend")
	gs.Seats[0].Library = millLib(0, 4)
	PutCountersTriggered(gs, p, "+1/+1", 1, p)
	millFixtureCreature(gs, 0, "Danny Pink")
	PutCountersTriggered(gs, p, "+1/+1", 1, p)
	if len(gs.Seats[0].Hand) != 0 {
		t.Fatal("not first placement this turn")
	}
	gs.Turn++
	PutCountersTriggered(gs, p, "+1/+1", 1, p)
	if len(gs.Seats[0].Hand) != 1 {
		t.Fatal("new turn should trigger")
	}
}

func TestMillDrawPayoff_ZellixPerPlayerAndQueenOnce(t *testing.T) {
	gs := newTestGame(t, 4)
	installStubHats(gs)
	z := millFixtureCreature(gs, 0, "Zellix, Sanity Flayer")
	q := millFixtureCreature(gs, 0, "Mirelurk Queen")
	gs.Seats[0].Library = millLib(0, 10)
	for i := 1; i < 4; i++ {
		gs.Seats[i].Library = millLib(i, 6)
	}
	gs.Seats[3].Library[0].Types = []string{"land"}
	gs.Seats[3].Library[1].Types = []string{"land"}
	b := BeginTriggerBatch(gs)
	MillBatch(gs, []MillRequest{{1, 2}, {2, 2}, {3, 2}}, z, "test")
	MillCards(gs, 1, 1, z, "test")
	EndTriggerBatch(gs, b)
	if len(gs.Seats[0].Hand) != 1 || q.Counters["+1/+1"] != 1 {
		t.Fatalf("Queen once per turn: hand=%d counters=%d", len(gs.Seats[0].Hand), q.Counters["+1/+1"])
	}
	tokens := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p != q && p != z && CardHasTypeExact(p.Card, "horror") {
			tokens++
		}
	}
	if tokens != 3 {
		t.Fatalf("expected 3 Horrors, got %d", tokens)
	}
	gs.Turn++
	MillCards(gs, 3, 1, z, "test")
	if len(gs.Seats[0].Hand) != 2 || q.Counters["+1/+1"] != 2 {
		t.Fatal("Queen must reset next turn")
	}
}

func TestMillDrawPayoff_DrawCorrosionAndMothman(t *testing.T) {
	gs, m := mothmanFixture(t, 4)
	p := millFixtureCreature(gs, 0, "Friend")
	c := addTestPerm(gs, 0, "Psychic Corrosion", "enchantment")
	c.Card.AST = &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Triggered{Trigger: gameast.Trigger{Event: "draw_card"}, Raw: "whenever you draw a card, each opponent mills two cards", Effect: &gameast.Mill{Count: *gameast.NumInt(2), Target: gameast.EachOpponent()}}}}
	gs.Seats[0].Library = millLib(0, 4)
	for i := 1; i < 4; i++ {
		gs.Seats[i].Library = millLib(i, 8)
	}
	DrawN(gs, 0, 2, m)
	for i := 1; i < 4; i++ {
		if len(gs.Seats[i].Graveyard) != 4 {
			t.Fatalf("seat %d milled %d", i, len(gs.Seats[i].Graveyard))
		}
	}
	if m.Counters["+1/+1"] != 2 || p.Counters["+1/+1"] != 2 {
		t.Fatal("one Mothman trigger per draw-driven mill batch")
	}
	c.PhasedOut = true
	DrawN(gs, 0, 1, m)
	if len(gs.Seats[1].Graveyard) != 4 {
		t.Fatal("phased-out Corrosion triggered")
	}
}

func TestMillDrawPayoff_MindcrankLifeLoss(t *testing.T) {
	gs, m := mothmanFixture(t, 3)
	addTestPerm(gs, 0, "Mindcrank", "artifact")
	addTestPerm(gs, 0, "The Water Crystal", "artifact")
	for i := 0; i < 3; i++ {
		gs.Seats[i].Library = millLib(i, 10)
	}
	LoseLife(gs, 1, 2, "test")
	if len(gs.Seats[1].Graveyard) != 6 || m.Counters["+1/+1"] != 1 {
		t.Fatal("life loss must mill with replacement and Mothman trigger")
	}
	LoseLife(gs, 0, 2, "test")
	if len(gs.Seats[0].Graveyard) != 0 {
		t.Fatal("Mindcrank must not mill own controller")
	}
}

func TestMillDrawPayoff_TutelageRepeatSameTarget(t *testing.T) {
	gs := newTestGame(t, 3)
	installStubHats(gs)
	p := addTestPerm(gs, 0, "Sphinx's Tutelage", "enchantment")
	p.Card.AST = &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Triggered{Trigger: gameast.Trigger{Event: "draw_card"}, Raw: "whenever you draw a card, target opponent mills two cards", Effect: &gameast.Mill{Count: *gameast.NumInt(2), Target: gameast.Filter{Base: "opponent", Quantifier: "one", Targeted: true}}}}}
	gs.Seats[0].Library = millLib(0, 1)
	for i := 1; i < 3; i++ {
		gs.Seats[i].Library = millLib(i, 8)
		gs.Seats[i].Library[0].Colors = []string{"U"}
		gs.Seats[i].Library[1].Colors = []string{"U", "B"}
		gs.Seats[i].Library[2].Colors = []string{"R"}
		gs.Seats[i].Library[3].Colors = []string{"G"}
	}
	DrawN(gs, 0, 1, p)
	a, b := len(gs.Seats[1].Graveyard), len(gs.Seats[2].Graveyard)
	if !(a == 4 && b == 0 || a == 0 && b == 4) {
		t.Fatalf("repeat must mill same opponent: %d %d", a, b)
	}
	if shareMilledColor([]*Card{{Types: []string{"land"}, Colors: []string{"U"}}, {Types: []string{"creature"}, Colors: []string{"U"}}}) {
		t.Fatal("land doesn't qualify")
	}
	if shareMilledColor([]*Card{{Types: []string{"artifact"}}, {Types: []string{"artifact"}}}) {
		t.Fatal("colorless isn't a color")
	}
}

func TestMillDrawPayoff_OrbRealUntaps(t *testing.T) {
	gs := newTestGame(t, 2)
	installStubHats(gs)
	addTestPerm(gs, 0, "Mesmeric Orb", "artifact")
	p := millFixtureCreature(gs, 1, "Friend")
	gs.Seats[1].Library = millLib(1, 6)
	UntapPermanent(gs, p, "test")
	if len(gs.Seats[1].Graveyard) != 0 {
		t.Fatal("already untapped")
	}
	p.Tapped = true
	p.Counters["stun"] = 1
	UntapPermanent(gs, p, "test")
	if len(gs.Seats[1].Graveyard) != 0 || !p.Tapped {
		t.Fatal("stun replaces untap")
	}
	UntapPermanent(gs, p, "test")
	if len(gs.Seats[1].Graveyard) != 1 || p.Tapped {
		t.Fatal("real untap must mill")
	}
}

func TestMillDrawPayoff_DreambornActiveHand(t *testing.T) {
	gs := newTestGame(t, 3)
	installStubHats(gs)
	millFixtureCreature(gs, 0, "Dreamborn Muse")
	gs.Active = 1
	gs.Seats[1].Hand = millLib(1, 3)
	for i := 0; i < 3; i++ {
		gs.Seats[i].Library = millLib(i, 8)
	}
	FireCardTrigger(gs, "upkeep", map[string]interface{}{"seat": 1})
	if len(gs.Seats[1].Graveyard) != 3 || len(gs.Seats[0].Graveyard) != 0 || len(gs.Seats[2].Graveyard) != 0 {
		t.Fatal("Muse must mill active player by hand size")
	}
}

func TestMillDrawPayoff_MaddeningBaseAndKicked(t *testing.T) {
	for _, kicked := range []bool{false, true} {
		gs, m := mothmanFixture(t, 4)
		millFixtureCreature(gs, 0, "Bruvac the Grandiloquent")
		for i := 1; i < 4; i++ {
			gs.Seats[i].Library = millLib(i, 21+i)
		}
		src := &Card{Name: "Maddening Cacophony", Owner: 0, Types: []string{"sorcery"}}
		PushStackItem(gs, &StackItem{Card: src, Controller: 0, CostMeta: map[string]interface{}{"kicked": kicked}})
		ResolveStackTop(gs)
		for i := 1; i < 4; i++ {
			want := 16
			if kicked {
				want = 21 + i
			}
			if len(gs.Seats[i].Graveyard) != want {
				t.Fatalf("kicked=%t seat %d: got %d want %d", kicked, i, len(gs.Seats[i].Graveyard), want)
			}
		}
		if m.Counters["+1/+1"] != 1 {
			t.Fatal("one batch per spell")
		}
	}
}

func TestMillDrawPayoff_KitsuneLockedTarget(t *testing.T) {
	gs, m := mothmanFixture(t, 3)
	gs.Seats[1].Library = millLib(1, 11)
	gs.Seats[2].Library = millLib(2, 9)
	item := &StackItem{Card: &Card{Name: "Kitsune's Technique", Owner: 0, Types: []string{"sorcery"}}, Controller: 0, Targets: []Target{{Kind: TargetKindSeat, Seat: 2}}}
	PushStackItem(gs, item)
	ResolveStackTop(gs)
	if len(gs.Seats[1].Graveyard) != 0 || len(gs.Seats[2].Graveyard) != 5 || m.Counters["+1/+1"] != 1 {
		t.Fatal("must mill rounded-up half of locked target")
	}
}

func TestMillDrawPayoff_RuptureDestroysBeforeMill(t *testing.T) {
	gs := newTestGame(t, 3)
	installStubHats(gs)
	m := millFixtureCreature(gs, 0, "The Wise Mothman")
	millFixtureCreature(gs, 0, "Bruvac the Grandiloquent")
	addTestPerm(gs, 0, "The Water Crystal", "artifact")
	gs.Seats[1].Library = millLib(1, 15)
	gs.Seats[2].Library = millLib(2, 13)
	item := &StackItem{Card: &Card{Name: "Singularity Rupture", Owner: 0, Types: []string{"sorcery"}}, Controller: 0, Targets: []Target{{Kind: TargetKindSeat, Seat: 1}, {Kind: TargetKindSeat, Seat: 2}}}
	PushStackItem(gs, item)
	ResolveStackTop(gs)
	if permanentOnBattlefield(gs, m) || len(gs.Seats[1].Graveyard) != 11 || len(gs.Seats[2].Graveyard) != 10 {
		t.Fatalf("destroy first, half rounded down plus four: %d %d", len(gs.Seats[1].Graveyard), len(gs.Seats[2].Graveyard))
	}
}

func TestMillDrawPayoff_FleetAttackWithoutDamage(t *testing.T) {
	gs := newTestGame(t, 2)
	installStubHats(gs)
	f := millFixtureCreature(gs, 0, "Fleet Swallower")
	gs.Seats[0].Library = millLib(0, 7)
	gs.Seats[1].Library = millLib(1, 9)
	fireAttackTriggers(gs, 0, []*Permanent{f})
	if !(len(gs.Seats[1].Graveyard) == 5 || len(gs.Seats[0].Graveyard) == 4) {
		t.Fatal("Fleet must trigger on attack before damage")
	}
}

func TestMillDrawPayoff_FracturedSanityCycling(t *testing.T) {
	gs, m := mothmanFixture(t, 3)
	gs.Seats[0].ManaPool = 2
	gs.Seats[0].Library = millLib(0, 5)
	for i := 1; i < 3; i++ {
		gs.Seats[i].Library = millLib(i, 8)
	}
	card := &Card{Name: "Fractured Sanity", Owner: 0, Types: []string{"sorcery"}, AST: &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Keyword{Name: "cycling", Args: []interface{}{2}}}}}
	gs.Seats[0].Hand = []*Card{card}
	if err := ActivateCycling(gs, 0, card); err != nil {
		t.Fatal(err)
	}
	if len(gs.Seats[1].Graveyard) != 4 || len(gs.Seats[2].Graveyard) != 4 || m.Counters["+1/+1"] != 1 || len(gs.Seats[0].Hand) != 1 {
		t.Fatal("cycling should mill each opponent four and then draw")
	}
}

func TestMillDrawPayoff_MindskinnerCombatAndLifeLoss(t *testing.T) {
	gs := newTestGame(t, 4)
	installStubHats(gs)
	m := millFixtureCreature(gs, 0, "The Mindskinner")
	m.Card.BasePower = 10
	for i := 1; i < 4; i++ {
		gs.Seats[i].Library = millLib(i, 20)
	}
	if !keywordActive(gs, m, "unblockable") {
		t.Fatal("Mindskinner must be unblockable")
	}
	start := gs.Seats[1].Life
	applyCombatDamageToPlayer(gs, m, 10, 1)
	if gs.Seats[1].Life != start || gs.Seats[1].Turn.DamageReceived != 0 {
		t.Fatal("damage must be prevented")
	}
	for i := 1; i < 4; i++ {
		if len(gs.Seats[i].Graveyard) != 10 {
			t.Fatal("each opponent mills ten")
		}
	}
	LoseLife(gs, 1, 2, "direct loss")
	if gs.Seats[1].Life != start-2 || len(gs.Seats[1].Graveyard) != 10 {
		t.Fatal("direct life loss is not damage")
	}
	applyDamage(gs, m, Target{Kind: TargetKindSeat, Seat: 2}, 1)
	for i := 1; i < 4; i++ {
		if len(gs.Seats[i].Graveyard) != 11 {
			t.Fatal("noncombat source damage should mill")
		}
	}
}

func TestMillDrawPayoff_KonradZoneChanges(t *testing.T) {
	gs := newTestGame(t, 3)
	installStubHats(gs)
	k := millFixtureCreature(gs, 0, "Syr Konrad, the Grim")
	friend := millFixtureCreature(gs, 0, "Friend")
	start := gs.Seats[1].Life
	gs.Seats[0].Library = millLib(0, 3)
	gs.Seats[1].Library = millLib(1, 4)
	MillCards(gs, 1, 2, k, "mill")
	MillCards(gs, 0, 1, k, "mill")
	MoveCard(gs, gs.Seats[0].Graveyard[0], 0, "graveyard", "hand", "recursion")
	MoveCard(gs, gs.Seats[1].Graveyard[0], 1, "graveyard", "hand", "opponent recursion")
	DestroyPermanent(gs, friend, k)
	if gs.Seats[1].Life != start-5 || gs.Seats[2].Life != start-5 {
		t.Fatalf("Konrad damage for 3 creature cards milled, one own leaves yard, another dies: %d %d", gs.Seats[1].Life, gs.Seats[2].Life)
	}
}
