package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// #1513: "loses N life for each <X>" exports its amount as the bare
// literal N (multiplier dropped), so Shepherd of Rot always drained 1.
// The AST shapes below match scripts/export_ast_dataset.py output.

func loseLifeNode(n int, base string, targeted bool) *gameast.LoseLife {
	return &gameast.LoseLife{Amount: *gameast.NumInt(n), Target: gameast.Filter{Base: base, Targeted: targeted}}
}

// Shepherd of Rot: "{T}: Each player loses 1 life for each Zombie on the
// battlefield." Three Zombies across both battlefields -> 3 each.
func TestLoseLifePerEach_ShepherdOfRotCountsEveryZombie(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active, gs.Phase = 3, 0, "main"
	ast := &gameast.CardAST{Name: "Shepherd of Rot", Abilities: []gameast.Ability{
		&gameast.Activated{
			Cost:   gameast.Cost{Tap: true},
			Effect: loseLifeNode(1, "each_player", false),
			Raw:    "{t}: each player loses 1 life for each zombie on the battlefield",
		},
	}}
	shep := addBattlefieldWithAST(gs, 0, "Shepherd of Rot", 1, 1, ast, "creature", "zombie")
	addBattlefield(gs, 0, "Own Zombie", 2, 2, "creature", "zombie")
	addBattlefield(gs, 1, "Opp Zombie", 2, 2, "creature", "zombie")
	addBattlefield(gs, 1, "Opp Bear", 2, 2, "creature", "bear")
	l0, l1 := gs.Seats[0].Life, gs.Seats[1].Life
	if err := ActivateAbility(gs, 0, shep, 0, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	for len(gs.Stack) > 0 {
		ResolveStackTop(gs)
	}
	if d0, d1 := l0-gs.Seats[0].Life, l1-gs.Seats[1].Life; d0 != 3 || d1 != 3 {
		t.Fatalf("life lost seat0=%d seat1=%d, want 3 each (3 Zombies)", d0, d1)
	}
}

// Stronghold Discipline: "each player loses 1 life for each creature they
// control" counts on each player's own side.
func TestLoseLifePerEach_TheyControlCountsPerPlayer(t *testing.T) {
	gs := newTestGame(t, 3)
	gs.Turn, gs.Active, gs.Phase = 3, 0, "main"
	trig := &gameast.Triggered{
		Trigger: gameast.Trigger{Event: "etb"},
		Effect:  loseLifeNode(1, "each_player", false),
		Raw:     "each player loses 1 life for each creature they control",
	}
	src := addBattlefieldWithAST(gs, 0, "Stronghold Discipline", 0, 0,
		&gameast.CardAST{Name: "Stronghold Discipline", Abilities: []gameast.Ability{trig}}, "artifact")
	addBattlefield(gs, 1, "A", 1, 1, "creature")
	addBattlefield(gs, 1, "B", 1, 1, "creature")
	addBattlefield(gs, 2, "C", 1, 1, "creature")
	addBattlefield(gs, 2, "Relic", 0, 0, "artifact")
	l0, l1, l2 := gs.Seats[0].Life, gs.Seats[1].Life, gs.Seats[2].Life
	PushTriggeredAbilityNode(gs, src, trig)
	for len(gs.Stack) > 0 {
		ResolveStackTop(gs)
	}
	if d0, d1, d2 := l0-gs.Seats[0].Life, l1-gs.Seats[1].Life, l2-gs.Seats[2].Life; d0 != 0 || d1 != 2 || d2 != 1 {
		t.Fatalf("life lost = %d/%d/%d, want 0/2/1 (creatures each controls)", d0, d1, d2)
	}
}

// Last Stand's first sentence (a typed_spell_effect spell body): "target
// opponent loses 2 life for each Swamp you control".
func TestLoseLifePerEach_SpellSentence(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active, gs.Phase = 3, 0, "main"
	body := loseLifeNode(2, "opponent", true)
	card := &Card{Name: "Last Stand", Owner: 0, Types: []string{"sorcery"}, AST: &gameast.CardAST{
		Name: "Last Stand", Abilities: []gameast.Ability{
			&gameast.Static{
				Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{body}},
				Raw:          "target opponent loses 2 life for each swamp you control",
			},
		},
	}}
	addBattlefield(gs, 0, "Swamp", 0, 0, "land", "swamp")
	addBattlefield(gs, 0, "Swamp", 0, 0, "land", "swamp")
	addBattlefield(gs, 0, "Swamp", 0, 0, "land", "swamp")
	addBattlefield(gs, 0, "Forest", 0, 0, "land", "forest")
	l1 := gs.Seats[1].Life
	gs.Stack = append(gs.Stack, &StackItem{
		ID: 900, Kind: "spell", Controller: 0, Card: card, Effect: body,
		Targets: []Target{{Kind: TargetKindSeat, Seat: 1}},
	})
	ResolveStackTop(gs)
	if d := l1 - gs.Seats[1].Life; d != 6 {
		t.Fatalf("opponent lost %d, want 6 (2 x 3 Swamps)", d)
	}
}

// Text parsing guards: no multiplier for plain loss, for a mismatched N,
// or when the text holds two life-loss phrases.
func TestLoseLifePerEach_ClauseGuards(t *testing.T) {
	if c, ok := loseLifePerEachClause("each player loses 1 life for each zombie on the battlefield", 1); !ok || c != "zombie on the battlefield" {
		t.Fatalf("clause = %q %v", c, ok)
	}
	if _, ok := loseLifePerEachClause("you lose 1 life", 1); ok {
		t.Fatal("plain loss must not scale")
	}
	if _, ok := loseLifePerEachClause("each opponent loses 2 life for each creature you control", 1); ok {
		t.Fatal("N mismatch must not scale")
	}
	if _, ok := loseLifePerEachClause("you lose 1 life and each opponent loses 1 life for each creature you control", 1); ok {
		t.Fatal("two life-loss phrases are ambiguous")
	}
	if c, ok := loseLifePerEachClause("each player loses 1 life for each attacking creature they control if {b} was spent to cast this spell", 1); !ok || c != "attacking creature they control" {
		t.Fatalf("if-tail clause = %q %v", c, ok)
	}
}
