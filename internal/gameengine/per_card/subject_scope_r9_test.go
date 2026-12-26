package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r9: Teysa, Orzhov Scion ("another black creature you control dies")
// triggered for white creatures and herself (g802); Tireless Tracker
// ("whenever you sacrifice a Clue") triggered on its own sacrifice (g804).

func TestSubjectScopeR9_TeysaOnlyAnotherBlackCreature(t *testing.T) {
	gs := newGame(t, 2)
	teysa := addPerm(gs, 0, "Teysa, Orzhov Scion", "legendary", "creature")
	teysa.Card.Colors = []string{"W", "B"}
	teysa.Card.BaseToughness = 3
	withText(teysa,
		"sacrifice three white creatures: exile target creature",
		"whenever another black creature you control dies, create a 1/1 white spirit creature token with flying")
	dies := func(p *gameengine.Permanent) {
		gameengine.FireCardTrigger(gs, "creature_dies", map[string]interface{}{
			"perm": p, "card": p.Card, "controller_seat": p.Controller, "to_zone": "graveyard",
		})
	}
	white := addPerm(gs, 0, "Wall of Reverence", "creature")
	white.Card.Colors = []string{"W"}
	white.Card.BaseToughness = 2
	dies(white)
	if got := perCardPushes(gs, "Teysa, Orzhov Scion"); got != 0 {
		t.Fatalf("Teysa put %d trigger(s) on the stack for a white creature dying, want 0", got)
	}
	dies(teysa)
	if got := perCardPushes(gs, "Teysa, Orzhov Scion"); got != 0 {
		t.Fatalf("Teysa put %d trigger(s) on the stack for a white creature / herself dying, want 0", got)
	}
	black := addPerm(gs, 0, "Corpse Connoisseur", "creature")
	black.Card.Colors = []string{"B"}
	black.Card.BaseToughness = 2
	dies(black)
	if got := perCardPushes(gs, "Teysa, Orzhov Scion"); got != 1 {
		t.Fatalf("Teysa triggered %d time(s) for another black creature dying, want 1", got)
	}
}

func TestSubjectScopeR9_TirelessTrackerOnlyClues(t *testing.T) {
	gs := newGame(t, 2)
	tt := addPerm(gs, 0, "Tireless Tracker", "creature")
	tt.Card.BaseToughness = 2
	withText(tt,
		"whenever a land you control enters, investigate",
		"whenever you sacrifice a clue, put a +1/+1 counter on this creature")
	sac := func(p *gameengine.Permanent) {
		gameengine.FireCardTrigger(gs, "permanent_sacrificed", map[string]interface{}{
			"perm": p, "card": p.Card, "controller_seat": p.Controller,
		})
	}
	sac(tt)
	if got := perCardPushes(gs, "Tireless Tracker"); got != 0 {
		t.Fatalf("Tireless Tracker put %d trigger(s) on the stack for its own sacrifice, want 0", got)
	}
	sac(addPerm(gs, 0, "Clue Token", "token", "artifact", "clue"))
	if got := perCardPushes(gs, "Tireless Tracker"); got != 1 {
		t.Fatalf("Tireless Tracker triggered %d time(s) for a Clue sacrifice, want 1", got)
	}
}
