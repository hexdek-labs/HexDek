package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// withStaticText gives p one printed static ability (the text the engine
// reads for text-matched replacements).
func withStaticText(p *gameengine.Permanent, raw string) {
	p.Card.AST = &gameast.CardAST{Name: p.Card.Name, Abilities: []gameast.Ability{
		&gameast.Static{Raw: raw, Modification: &gameast.Modification{ModKind: "replacement_static"}},
	}}
}

const (
	chatterfangRaw = "if one or more tokens would be created under your control, those tokens plus that many 1/1 green squirrel creature tokens are created instead"
	ojerTaqRaw     = "if one or more creature tokens would be created under your control, three times that many of those tokens are created instead"
)

func squirrelTokens(gs *gameengine.GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsToken() && cardHasType(p.Card, "squirrel") {
			n++
		}
	}
	return n
}

func goblinMaker(seat int) func() *gameengine.Card {
	return func() *gameengine.Card {
		return &gameengine.Card{Name: "Goblin Token", Owner: seat, Types: []string{"token", "creature", "goblin"}, BasePower: 1, BaseToughness: 1}
	}
}

// Chatterfang, Squirrel General is a replacement effect: the Squirrels are
// created in the same event as the tokens, not by a token_created trigger
// that goes on the stack afterwards.
func TestChatterfang_SquirrelsAreCreatedWithTheTokens(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active = 5, 2
	fang := stampCreaturePT(addPerm(gs, 2, "Chatterfang, Squirrel General", "legendary", "creature", "squirrel", "warrior"), 3, 3)
	withStaticText(fang, chatterfangRaw)
	mintTokens(gs, 2, 2, nil, false, goblinMaker(2))
	if got := squirrelTokens(gs, 2); got != 2 {
		t.Fatalf("Squirrels = %d right after two tokens were created, want 2 (same event, no stack)", got)
	}
	for _, ev := range gs.EventLog {
		if ev.Kind == "triggered_ability" && ev.Source == "Chatterfang, Squirrel General" {
			t.Fatalf("Chatterfang put a trigger on the stack; it is a replacement effect")
		}
	}
	if len(gs.Stack) != 0 {
		t.Fatalf("stack has %d item(s), want 0", len(gs.Stack))
	}
}

// Opponents' tokens are not Chatterfang's ("under your control").
func TestChatterfang_OnlyItsControllersTokens(t *testing.T) {
	gs := newGame(t, 4)
	fang := stampCreaturePT(addPerm(gs, 2, "Chatterfang, Squirrel General", "legendary", "creature"), 3, 3)
	withStaticText(fang, chatterfangRaw)
	mintTokens(gs, 0, 1, nil, false, goblinMaker(0))
	gameengine.CreateTreasureToken(gs, 1)
	if got := squirrelTokens(gs, 0) + squirrelTokens(gs, 1) + squirrelTokens(gs, 2); got != 0 {
		t.Fatalf("Squirrels = %d for opponents' tokens, want 0", got)
	}
}

// Ojer Taq, Deepest Foundation had no handler: creature tokens are
// tripled; noncreature tokens are not.
func TestOjerTaq_TriplesCreatureTokens(t *testing.T) {
	gs := newGame(t, 4)
	taq := stampCreaturePT(addPerm(gs, 1, "Ojer Taq, Deepest Foundation", "legendary", "creature", "god"), 6, 6)
	withStaticText(taq, ojerTaqRaw)
	gameengine.RegisterReplacementsForPermanent(gs, taq)
	got := mintTokens(gs, 1, 1, nil, false, goblinMaker(1))
	if len(got) != 3 {
		t.Fatalf("one creature token under Ojer Taq made %d, want 3", len(got))
	}
	gameengine.CreateTreasureToken(gs, 1)
	if n := len(tokensWith(gs, 1, "treasure")); n != 1 {
		t.Fatalf("Treasures = %d, want 1 (Ojer Taq only affects creature tokens)", n)
	}
}

// Predefined artifact tokens go through the would_create_token chain now,
// so Chatterfang sees a Treasure made by an engine helper.
func TestChatterfang_TreasureFromAHelper(t *testing.T) {
	gs := newGame(t, 4)
	fang := stampCreaturePT(addPerm(gs, 3, "Chatterfang, Squirrel General", "legendary", "creature"), 3, 3)
	withStaticText(fang, chatterfangRaw)
	gameengine.CreateClueToken(gs, 3)
	if got := squirrelTokens(gs, 3); got != 1 {
		t.Fatalf("Squirrels = %d for one Clue, want 1", got)
	}
}
