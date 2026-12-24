package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1380 — Adrix and Nev, Twincasters: "If one or more tokens would be
// created under your control, twice that many of those tokens are created
// instead." The doubled token is the same token (same name), and nothing
// goes on the stack, least of all when an opponent's land enters.

func adrixStackEvents(gs *gameengine.GameState) int {
	n := 0
	for _, ev := range gs.EventLog {
		if ev.Source != "Adrix and Nev, Twincasters" {
			continue
		}
		switch ev.Kind {
		case "triggered_ability", "stack_push", "stack_resolve":
			n++
		}
	}
	return n
}

func TestAdrix_DoubledTokenHasTheSameName_1380(t *testing.T) {
	gs := newGame(t, 2)
	addPerm(gs, 0, "Adrix and Nev, Twincasters", "creature", "legendary", "merfolk", "wizard")

	gameengine.CreateCreatureToken(gs, 0, "Gremlin Token", []string{"creature", "artifact", "gremlin", "flying"}, 2, 2)

	names := map[string]int{}
	flyers := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			names[p.Card.DisplayName()]++
			if p.Flags["kw:flying"] == 1 {
				flyers++
			}
		}
	}
	if names["Gremlin Token"] != 2 || len(names) != 1 {
		t.Fatalf("tokens on the battlefield = %v, want exactly two named \"Gremlin Token\"", names)
	}
	if flyers != 2 {
		t.Errorf("%d of 2 Gremlin tokens have flying, want both", flyers)
	}
	for n := range names {
		if strings.Contains(n, "Adrix") {
			t.Errorf("doubled token is named %q", n)
		}
	}
}

func TestAdrix_NoStackObjectForOtherPermanents_1380(t *testing.T) {
	gs := newGame(t, 2)
	gs.EventPolicy = gameengine.EventLogFull
	addPerm(gs, 0, "Adrix and Nev, Twincasters", "creature", "legendary", "merfolk", "wizard")

	// An opponent's land and an opponent's token enter.
	land := addPerm(gs, 1, "Swamp", "land", "basic", "swamp")
	gameengine.FirePermanentETBTriggers(gs, land)
	gameengine.CreateCreatureToken(gs, 1, "Zombie Token", []string{"creature", "zombie"}, 2, 2)

	if n := adrixStackEvents(gs); n != 0 {
		t.Fatalf("Adrix put %d stack events for permanents it does not double", n)
	}
	if got := len(gs.Seats[1].Battlefield); got != 2 {
		t.Errorf("opponent battlefield has %d permanents, want 2 (opponent's token not doubled)", got)
	}

	// Its own token is doubled without a stack object either.
	gameengine.CreateCreatureToken(gs, 0, "Spirit Token", []string{"creature", "spirit"}, 1, 1)
	if n := adrixStackEvents(gs); n != 0 {
		t.Fatalf("Adrix used the stack (%d events) to double a token", n)
	}
	spirits := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.DisplayName() == "Spirit Token" {
			spirits++
		}
	}
	if spirits != 2 {
		t.Fatalf("Spirit tokens = %d, want 2", spirits)
	}
}
