package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1483: per_card handlers that built a token Card literal and called
// enterBattlefieldWithETB skipped the token pipeline: Doubling Season /
// Parallel Lives / Anointed Procession never doubled them, and the
// TokensCreated tally and token_created observers never saw them. These are
// the most-played such handlers in prod decks.

func doublingGame(t *testing.T, seats int) *gameengine.GameState {
	t.Helper()
	gs := newGame(t, seats)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	ds := addPerm(gs, 0, "Doubling Season", "enchantment")
	gameengine.RegisterDoublingSeason(gs, ds)
	return gs
}

func tokensWith(gs *gameengine.GameState, seat int, sub string) []*gameengine.Permanent {
	var out []*gameengine.Permanent
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsToken() && cardHasType(p.Card, sub) {
			out = append(out, p)
		}
	}
	return out
}

func wantDoubled(t *testing.T, gs *gameengine.GameState, seat int, sub string, want int) []*gameengine.Permanent {
	t.Helper()
	got := tokensWith(gs, seat, sub)
	if len(got) != want {
		t.Fatalf("%d %s tokens under Doubling Season, want %d", len(got), sub, want)
	}
	if gs.Seats[seat].Turn.TokensCreated != want {
		t.Fatalf("TokensCreated=%d, want %d", gs.Seats[seat].Turn.TokensCreated, want)
	}
	return got
}

func TestTokenPipeline_TalrandDrakeDoubled(t *testing.T) {
	gs := doublingGame(t, 2)
	tal := addPerm(gs, 0, "Talrand, Sky Summoner", "creature")
	talrandOnCast(gs, tal, map[string]interface{}{"caster_seat": 0})
	for _, d := range wantDoubled(t, gs, 0, "drake", 2) {
		if !gs.HasKeywordOf(d, "flying") {
			t.Fatal("Drake token has no flying")
		}
	}
}

func TestTokenPipeline_TeysaSpiritDoubledAndFlies(t *testing.T) {
	gs := doublingGame(t, 2)
	teysa := addPerm(gs, 0, "Teysa, Orzhov Scion", "creature")
	dying := &gameengine.Card{Name: "Black Guy", Owner: 0, Types: []string{"creature"}, Colors: []string{"B"}}
	teysaOrzhovScionDies(gs, teysa, map[string]interface{}{"controller_seat": 0, "card": dying})
	for _, s := range wantDoubled(t, gs, 0, "spirit", 2) {
		if !gs.HasKeywordOf(s, "flying") {
			t.Fatal("Spirit token has no flying (its literal listed kw:flying among the types)")
		}
	}
}

func TestTokenPipeline_ArmyOfTheDamnedDoubled(t *testing.T) {
	gs := doublingGame(t, 2)
	armyOfTheDamnedResolve(gs, &gameengine.StackItem{Controller: 0, Card: &gameengine.Card{Name: "Army of the Damned", Owner: 0}})
	for _, z := range wantDoubled(t, gs, 0, "zombie", 26) {
		if !z.Tapped {
			t.Fatal("Army of the Damned Zombies enter tapped")
		}
	}
}

func TestTokenPipeline_EdgarWoeStriderMoseoWasteNotDoubled(t *testing.T) {
	gs := doublingGame(t, 2)
	edgar := addPerm(gs, 0, "Edgar Markov", "creature")
	edgarMarkovEminence(gs, edgar, map[string]interface{}{
		"caster_seat": 0,
		"card":        &gameengine.Card{Name: "Some Vampire", Owner: 0, Types: []string{"creature", "vampire"}},
	})
	if got := len(tokensWith(gs, 0, "vampire")); got != 2 {
		t.Fatalf("Edgar: %d Vampire tokens, want 2", got)
	}
	woeStriderETB(gs, addPerm(gs, 0, "Woe Strider", "creature"))
	if got := len(tokensWith(gs, 0, "goat")); got != 2 {
		t.Fatalf("Woe Strider: %d Goats, want 2", got)
	}
	moseoETB(gs, addPerm(gs, 0, "Moseo, Vein's New Dean", "creature"))
	if got := len(tokensWith(gs, 0, "pest")); got != 2 {
		t.Fatalf("Moseo: %d Pests, want 2", got)
	}
	wasteNotTrigger(gs, addPerm(gs, 0, "Waste Not", "enchantment"), map[string]interface{}{
		"discarder_seat": 1,
		"card":           &gameengine.Card{Name: "Discarded Bear", Owner: 1, Types: []string{"creature"}},
	})
	if got := len(tokensWith(gs, 0, "zombie")); got != 2 {
		t.Fatalf("Waste Not: %d Zombies, want 2", got)
	}
	if gs.Seats[0].Turn.TokensCreated != 8 {
		t.Fatalf("TokensCreated=%d, want 8", gs.Seats[0].Turn.TokensCreated)
	}
}

func TestTokenPipeline_KrenkoTinStreetPowerGoblinsDoubled(t *testing.T) {
	gs := doublingGame(t, 4)
	krenko := addPerm(gs, 0, "Krenko, Tin Street Kingpin", "creature", "legendary", "goblin")
	krenko.Card.BasePower, krenko.Card.BaseToughness = 1, 2
	krenkoTinStreetAttack(gs, krenko, map[string]interface{}{"attacker_perm": krenko, "attacker_seat": 0})
	// Doubling Season doubles the counter too: 1 -> 2 counters, power 3,
	// three Goblins, doubled to six.
	if krenko.Counters["+1/+1"] != 2 {
		t.Fatalf("Krenko has %d +1/+1 counters under Doubling Season, want 2", krenko.Counters["+1/+1"])
	}
	wantDoubled(t, gs, 0, "goblin", 6)
}

func TestTokenPipeline_TokenCreatedObserverSeesPerCardTokens(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	seen := 0
	r := Global()
	r.OnTrigger("Lane14 Token Watcher", "token_created", func(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
		if seat, _ := ctx["controller_seat"].(int); seat == perm.Controller {
			seen++
		}
	})
	defer Reset()
	addPerm(gs, 0, "Lane14 Token Watcher", "enchantment")
	woeStriderETB(gs, addPerm(gs, 0, "Woe Strider", "creature"))
	if seen != 1 {
		t.Fatalf("token_created fired %d times for Woe Strider's Goat, want 1", seen)
	}
}

func TestTokenPipeline_SwanSongBirdDoubledAndFlies(t *testing.T) {
	gs := doublingGame(t, 2)
	// Seat 0 controls the countered instant, so seat 0 gets the Bird.
	gs.Stack = append(gs.Stack, &gameengine.StackItem{ID: 1, Controller: 0,
		Card: &gameengine.Card{Name: "Some Instant", Owner: 0, Types: []string{"instant"}}})
	swanSongResolve(gs, &gameengine.StackItem{ID: 2, Controller: 1,
		Card: &gameengine.Card{Name: "Swan Song", Owner: 1, Types: []string{"instant"}}})
	for _, b := range wantDoubled(t, gs, 0, "bird", 2) {
		if !gs.HasKeywordOf(b, "flying") {
			t.Fatal("Swan Song's Bird has no flying")
		}
	}
}
