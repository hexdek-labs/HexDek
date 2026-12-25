package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1279 — The Unbeatable Squirrel Girl's "I LOVE Squirrels! — {1}{G}{G}{G}:
// Create X Squirrels, where X is the number of Squirrels you control" loaded
// with no mana cost, so it was free: the AI doubled its Squirrels every
// priority window until a single activation minted thousands (Loki seeds 11
// and 13 hung). Exported row verbatim from the prod dataset.
const squirrelGirlRow = `{"name": "The Unbeatable Squirrel Girl", "ast": {"__ast_type__": "CardAST", "name": "The Unbeatable Squirrel Girl", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["i love squirrels! - {1}{g}{g}{g}"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": "x", "pt": [1, 1], "types": ["squirrel"], "color": ["G"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "i love squirrels! - {1}{g}{g}{g}: create x 1/1 green squirrel creature tokens, where x is the number of squirrels you control"}], "parse_errors": [], "fully_parsed": false, "faces": []}}`

func TestSquirrelGirl_ActivationCostsMana(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(squirrelGirlRow))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	ast, ok := c.Get("The Unbeatable Squirrel Girl")
	if !ok {
		t.Fatal("row not loaded")
	}
	gs := newOnceGame(t)
	p := addCreature(gs, 0, "The Unbeatable Squirrel Girl", 2, 2)
	p.Card.AST = ast
	// Legendary Creature — Squirrel Human Hero: she counts toward her own
	// X ("the number of Squirrels you control").
	p.Card.Types = []string{"legendary", "creature", "squirrel", "human", "hero"}
	p.SummoningSick = false

	countTokens := func() int {
		n := 0
		for _, q := range gs.Seats[0].Battlefield {
			if q != p && q.Card != nil && q.IsToken() {
				n++
			}
		}
		return n
	}

	// No mana available: the activation must be refused.
	gs.Seats[0].ManaPool = 0
	EnsureTypedPool(gs.Seats[0])
	if err := ActivateAbility(gs, 0, p, 0, nil); err == nil {
		DrainStack(gs)
		t.Fatalf("activated with an empty mana pool; %d tokens minted for free", countTokens())
	}
	if n := countTokens(); n != 0 {
		t.Fatalf("%d tokens minted by a refused activation", n)
	}

	// With {1}{G}{G}{G} it works and the pool is spent.
	gs.Seats[0].ManaPool = 4
	EnsureTypedPool(gs.Seats[0])
	gs.Seats[0].Mana.G = 4
	if err := ActivateAbility(gs, 0, p, 0, nil); err != nil {
		t.Fatalf("paid activation refused: %v", err)
	}
	DrainStack(gs)
	if gs.Seats[0].ManaPool != 0 {
		t.Fatalf("mana pool = %d after paying {1}{G}{G}{G}, want 0", gs.Seats[0].ManaPool)
	}
	if countTokens() == 0 {
		t.Fatalf("paid activation minted no Squirrels")
	}
}
