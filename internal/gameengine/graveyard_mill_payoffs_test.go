package gameengine

import (
	"testing"
)

func TestUpstreamBloodchiefQuestCurrentTurn(t *testing.T) {
	gs := newTestGame(t, 4)
	installStubHats(gs)
	asc := addTestPerm(gs, 0, "Bloodchief Ascension", "enchantment")
	LoseLife(gs, 1, 1, "test")
	LoseLife(gs, 2, 1, "test")
	FireCardTrigger(gs, "end_step", map[string]interface{}{})
	if asc.Counters["quest"] != 0 {
		t.Fatal("cannot aggregate loss across opponents")
	}
	LoseLife(gs, 1, 1, "test")
	GainLife(gs, 1, 3, "test")
	FireCardTrigger(gs, "end_step", map[string]interface{}{})
	if asc.Counters["quest"] != 1 {
		t.Fatal("loss is not net life change")
	}
	gs.Turn++
	gs.Active = 3
	UntapAll(gs, 3)
	FireCardTrigger(gs, "end_step", map[string]interface{}{})
	if asc.Counters["quest"] != 1 {
		t.Fatal("stale loss on another player's turn")
	}
	LoseLife(gs, 2, 2, "test")
	asc.PhasedOut = true
	FireCardTrigger(gs, "end_step", map[string]interface{}{})
	if asc.Counters["quest"] != 1 {
		t.Fatal("phased out")
	}
}

func TestUpstreamBloodchiefEntryAndInterveningIf(t *testing.T) {
	gs := newTestGame(t, 3)
	installStubHats(gs)
	asc := addTestPerm(gs, 0, "Bloodchief Ascension", "enchantment")
	gs.Seats[1].Library = millLib(1, 5)
	gs.Seats[0].Library = millLib(0, 2)
	start := gs.Seats[1].Life
	b := BeginTriggerBatch(gs)
	MillCards(gs, 1, 1, asc, "test")
	asc.Counters["quest"] = 3
	EndTriggerBatch(gs, b)
	if gs.Seats[1].Life != start {
		t.Fatal("must have three counters at formation")
	}
	b = BeginTriggerBatch(gs)
	MillCards(gs, 1, 1, asc, "test")
	asc.Counters["quest"] = 2
	EndTriggerBatch(gs, b)
	if gs.Seats[1].Life != start {
		t.Fatal("must have three counters at resolution")
	}
	asc.Counters["quest"] = 3
	MillCards(gs, 1, 1, asc, "test")
	MillCards(gs, 0, 1, asc, "test")
	if gs.Seats[1].Life != start-2 {
		t.Fatalf("exactly one opposing card drain, life=%d", gs.Seats[1].Life)
	}
	tok := millFixtureCreature(gs, 1, "Token")
	tok.Card.Types = append(tok.Card.Types, "token")
	DestroyPermanent(gs, tok, asc)
	if gs.Seats[1].Life != start-2 {
		t.Fatal("token is not a card")
	}
	stolen := millFixtureCreature(gs, 0, "Stolen")
	stolen.Card.Owner = 2
	stolen.Owner = 2
	start2 := gs.Seats[2].Life
	DestroyPermanent(gs, stolen, asc)
	if gs.Seats[2].Life != start2-2 {
		t.Fatal("must drain graveyard owner")
	}
}

func TestUpstreamBloodchiefMindcrankCombo(t *testing.T) {
	gs := newTestGame(t, 4)
	installStubHats(gs)
	asc := addTestPerm(gs, 0, "Bloodchief Ascension", "enchantment")
	asc.Counters["quest"] = 3
	addTestPerm(gs, 0, "Mindcrank", "artifact")
	gs.Seats[1].Life = 9
	gs.Seats[1].Library = millLib(1, 25)
	MillCards(gs, 1, 1, asc, "seed combo")
	if !gs.Seats[1].Lost {
		t.Fatalf("expected loss from feedback, life=%d, cards=%d", gs.Seats[1].Life, len(gs.Seats[1].Library))
	}
	if gs.Seats[2].Lost || gs.Seats[3].Lost || gs.Seats[0].Lost {
		t.Fatal("unrelated seat lost")
	}
}

func TestUpstreamWaterCrystalActivation(t *testing.T) {
	gs, m := mothmanFixture(t, 4)
	c := addTestPerm(gs, 0, "The Water Crystal", "artifact")
	gs.Seats[0].Hand = millLib(0, 3)
	for i := 1; i < 4; i++ {
		gs.Seats[i].Library = millLib(i, 20)
	}
	item := &StackItem{Kind: "activated", Controller: 0, Card: c.Card, Source: c}
	PushStackItem(gs, item)
	ResolveStackTop(gs)
	for i := 1; i < 4; i++ {
		if len(gs.Seats[i].Graveyard) != 7 {
			t.Fatalf("seat %d expected 3+4, got %d", i, len(gs.Seats[i].Graveyard))
		}
	}
	if m.Counters["+1/+1"] != 1 {
		t.Fatal("one simultaneous mill trigger")
	}
	gs.Seats[0].Hand = nil
	PushStackItem(gs, &StackItem{Kind: "activated", Controller: 0, Card: c.Card, Source: c})
	ResolveStackTop(gs)
	if len(gs.Seats[1].Graveyard) != 7 {
		t.Fatal("zero base mill must not add four")
	}
}
