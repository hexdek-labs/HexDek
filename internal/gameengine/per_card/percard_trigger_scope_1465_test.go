package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1465 (tape r4): per_card handlers were put on the stack for every
// matching event and checked their real condition only at resolution, so
// they resolved doing nothing — Coram and Sin once per attacking
// creature, Rafiq on multi-creature attacks, Bastion of Remembrance on
// opponents' creatures dying, Tireless Tracker / Purphoros on the wrong
// kind of permanent entering. Whether an ability triggers is decided when
// the event happens (CR 603.2). Each test checks both directions: the
// wrong event puts nothing on the stack, the right one still triggers.

func withText(p *gameengine.Permanent, texts ...string) {
	var abs []gameast.Ability
	for _, tx := range texts {
		abs = append(abs, scopeTrig(tx))
	}
	p.Card.AST = &gameast.CardAST{Name: p.Card.Name, Abilities: abs}
}

func fireAttack(gs *gameengine.GameState, atk *gameengine.Permanent) {
	gameengine.FireCardTrigger(gs, "creature_attacks", map[string]interface{}{
		"attacker_perm": atk, "attacker_seat": atk.Controller, "attacker_card": atk.Card,
	})
}

func declare(ps ...*gameengine.Permanent) {
	for _, p := range ps {
		p.Flags["declared_attacker_this_combat"] = 1
		p.Flags["attacking"] = 1
	}
}

func TestPerCardScope1465_CoramOnlyWhenCoramAttacks(t *testing.T) {
	gs := newGame(t, 2)
	coram := addPerm(gs, 0, "Coram, the Undertaker", "legendary", "creature")
	withText(coram, "whenever coram attacks, each player mills a card. coram gets +x/+0 until end of turn")
	bear := addPerm(gs, 0, "Grizzly Bears", "creature")
	declare(coram, bear)
	addLibrary(gs, 0, "A", "B", "C")
	addLibrary(gs, 1, "D", "E", "F")

	fireAttack(gs, bear)
	if got := perCardPushes(gs, "Coram, the Undertaker"); got != 0 {
		t.Fatalf("Coram put %d trigger(s) on the stack when another creature attacked, want 0", got)
	}
	fireAttack(gs, coram)
	if got := perCardPushes(gs, "Coram, the Undertaker"); got != 1 {
		t.Fatalf("Coram triggered %d time(s) when it attacked, want 1", got)
	}
	if len(gs.Seats[1].Graveyard) != 1 {
		t.Fatalf("opponent milled %d, want 1", len(gs.Seats[1].Graveyard))
	}
}

func TestPerCardScope1465_RafiqOnlyWhenAttackingAlone(t *testing.T) {
	gs := newGame(t, 2)
	rafiq := addPerm(gs, 0, "Rafiq of the Many", "legendary", "creature")
	withText(rafiq, "whenever a creature you control attacks alone, it gains double strike until end of turn")
	a := addPerm(gs, 0, "Attacker A", "creature")
	b := addPerm(gs, 0, "Attacker B", "creature")
	declare(a, b)
	fireAttack(gs, a)
	fireAttack(gs, b)
	if got := perCardPushes(gs, "Rafiq of the Many"); got != 0 {
		t.Fatalf("Rafiq put %d trigger(s) on the stack for a two-creature attack, want 0", got)
	}

	b.Flags["declared_attacker_this_combat"] = 0
	fireAttack(gs, a)
	if got := perCardPushes(gs, "Rafiq of the Many"); got != 1 {
		t.Fatalf("Rafiq triggered %d time(s) for a lone attacker, want 1", got)
	}
	if !a.HasKeyword("double strike") && a.Flags["kw:double_strike"] == 0 {
		t.Fatal("lone attacker did not gain double strike")
	}
}

func TestPerCardScope1465_BastionOnlyForYourCreatures(t *testing.T) {
	gs := newGame(t, 2)
	gs.Seats[0].Life, gs.Seats[1].Life = 20, 20
	bastion := addPerm(gs, 0, "Bastion of Remembrance", "enchantment")
	withText(bastion,
		"when ~ enters, create a 1/1 white human soldier creature token",
		"whenever a creature you control dies, each opponent loses 1 life and you gain 1 life")
	dies := func(p *gameengine.Permanent) {
		gameengine.FireCardTrigger(gs, "creature_dies", map[string]interface{}{
			"perm": p, "card": p.Card, "controller_seat": p.Controller, "to_zone": "graveyard",
		})
	}
	theirs := addPerm(gs, 1, "Opposing Bear", "creature")
	theirs.Card.BaseToughness = 2
	dies(theirs)
	if got := perCardPushes(gs, "Bastion of Remembrance"); got != 0 {
		t.Fatalf("Bastion put %d trigger(s) on the stack for an opponent's creature dying, want 0", got)
	}
	mine := addPerm(gs, 0, "Friendly Bear", "creature")
	mine.Card.BaseToughness = 2
	dies(mine)
	if got := perCardPushes(gs, "Bastion of Remembrance"); got != 1 {
		t.Fatalf("Bastion triggered %d time(s) for its controller's creature, want 1", got)
	}
	if gs.Seats[1].Life != 19 || gs.Seats[0].Life != 21 {
		t.Fatalf("life %d/%d, want 21/19", gs.Seats[0].Life, gs.Seats[1].Life)
	}
}

func TestPerCardScope1465_EnterTypeMustMatch(t *testing.T) {
	gs := newGame(t, 2)
	gs.Seats[1].Life = 20
	purph := addPerm(gs, 0, "Purphoros, God of the Forge", "legendary", "enchantment")
	withText(purph, "whenever another creature you control enters, ~ deals 2 damage to each opponent")
	tracker := addPerm(gs, 0, "Tireless Tracker", "creature")
	withText(tracker,
		"whenever a land you control enters, investigate",
		"whenever you sacrifice a clue, put a +1/+1 counter on ~")
	etb := func(e *gameengine.Permanent) {
		gameengine.FireCardTrigger(gs, "permanent_etb", map[string]interface{}{
			"perm": e, "controller_seat": e.Controller, "card": e.Card,
		})
	}
	land := addPerm(gs, 0, "Misty Rainforest", "land")
	etb(land)
	if got := perCardPushes(gs, "Purphoros, God of the Forge"); got != 0 {
		t.Fatalf("Purphoros put %d trigger(s) on the stack for a land entering, want 0", got)
	}
	if got := perCardPushes(gs, "Tireless Tracker"); got != 1 {
		t.Fatalf("Tireless Tracker triggered %d time(s) for a land, want 1", got)
	}
	bear := addPerm(gs, 0, "Grizzly Bears", "creature")
	etb(bear)
	if got := perCardPushes(gs, "Tireless Tracker"); got != 1 {
		t.Fatalf("Tireless Tracker put a trigger on the stack for a creature entering (pushes=%d, want 1)", got)
	}
	if got := perCardPushes(gs, "Purphoros, God of the Forge"); got != 1 {
		t.Fatalf("Purphoros triggered %d time(s) for a creature, want 1", got)
	}
	if gs.Seats[1].Life != 18 {
		t.Fatalf("opponent life %d, want 18", gs.Seats[1].Life)
	}
}

func TestPerCardScope1465_Classification(t *testing.T) {
	cases := []struct {
		text, event string
		want        perCardScopeWant
	}{
		{"whenever sin enters or attacks, exile a permanent card", "creature_attacks", wantSelf},
		{"whenever ~ or another creature you control attacks, scry 1", "creature_attacks", wantSeatOnly},
		{"whenever equipped creature attacks, draw a card", "creature_attacks", wantSeatOnly},
		{"whenever a creature dealt damage by ~ this turn dies, put a +1/+1 counter on ~", "creature_dies", wantNone},
		{"whenever a creature dies, you gain 1 life", "creature_dies", wantNone},
	}
	for _, tc := range cases {
		gs := newGame(t, 2)
		c := &gameengine.Card{Name: "Sin, Spira's Punishment", AST: &gameast.CardAST{Abilities: []gameast.Ability{scopeTrig(tc.text)}}}
		p := &gameengine.Permanent{Card: c, Controller: 0, Flags: map[string]int{}}
		other := &gameengine.Permanent{Card: &gameengine.Card{Name: "Other"}, Controller: 0, Flags: map[string]int{}}
		ctxFor := func(subj *gameengine.Permanent, seat int) map[string]interface{} {
			if tc.event == "creature_dies" {
				return map[string]interface{}{"perm": subj, "controller_seat": seat}
			}
			return map[string]interface{}{"attacker_perm": subj, "attacker_seat": seat}
		}
		selfMine := gameengine.PerCardTriggerOutOfScope(gs, p, tc.event, ctxFor(p, 0))
		otherMine := gameengine.PerCardTriggerOutOfScope(gs, p, tc.event, ctxFor(other, 0))
		otherTheirs := gameengine.PerCardTriggerOutOfScope(gs, p, tc.event, ctxFor(other, 1))
		var got perCardScopeWant
		switch {
		case !selfMine && otherMine && otherTheirs:
			got = wantSelf
		case !selfMine && !otherMine && otherTheirs:
			got = wantSeatOnly
		case !selfMine && !otherMine && !otherTheirs:
			got = wantNone
		default:
			got = -1
		}
		if got != tc.want {
			t.Errorf("%q: got %d, want %d (self=%v otherMine=%v otherTheirs=%v)", tc.text, got, tc.want, selfMine, otherMine, otherTheirs)
		}
	}
}

type perCardScopeWant int

const (
	wantNone perCardScopeWant = iota
	wantSeatOnly
	wantSelf
)

// Queen Marchesa's "At the beginning of your upkeep, if an opponent is the
// monarch, ..." triggered every upkeep while its controller was the
// monarch (tape r4 g302, g305). CR 603.4: a false intervening if means it
// doesn't trigger.
func TestPerCardScope1465_QueenMarchesaNeedsAnOpponentMonarch(t *testing.T) {
	gs := newGame(t, 2)
	q := addPerm(gs, 0, "Queen Marchesa", "legendary", "creature")
	q.Card.AST = &gameast.CardAST{Name: "Queen Marchesa", Abilities: []gameast.Ability{
		&gameast.Keyword{Name: "deathtouch"},
		&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "phase", Phase: "upkeep"},
			Effect: &gameast.Conditional{
				Condition: &gameast.Condition{Kind: "if", Args: []interface{}{"an opponent is the monarch"}},
				Body:      &gameast.CreateToken{Count: *gameast.NumInt(1), PT: &[2]int{1, 1}, Types: []string{"assassin"}},
			},
			Raw: "at the beginning of your upkeep, if an opponent is the monarch, create a 1/1 black assassin creature token with deathtouch and haste",
		},
	}}
	upkeep := func() {
		gs.Active, gs.Phase, gs.Step = 0, "beginning", "upkeep"
		gameengine.FireCardTrigger(gs, "upkeep", map[string]interface{}{"phase": "beginning", "step": "upkeep", "active_seat": 0})
	}
	gameengine.BecomeMonarch(gs, 0)
	upkeep()
	if got := perCardPushes(gs, "Queen Marchesa"); got != 0 {
		t.Fatalf("Queen Marchesa put %d trigger(s) on the stack while its controller is the monarch, want 0", got)
	}
	gameengine.BecomeMonarch(gs, 1)
	upkeep()
	if got := perCardPushes(gs, "Queen Marchesa"); got != 1 {
		t.Fatalf("Queen Marchesa triggered %d time(s) with an opponent as monarch, want 1", got)
	}
}
