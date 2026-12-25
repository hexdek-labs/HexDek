package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1399: Gelatinous Cube's Engulf (a parsed_tail static) exiled nothing,
// and Dissolve did nothing. Row is the verbatim prod ast_dataset.jsonl
// entry.
const gelatinousCubeRow = `
{"name": "Gelatinous Cube", "oracle_text": "Engulf — When this creature enters, exile target non-Ooze creature an opponent controls until this creature leaves the battlefield.\nDissolve — {X}{B}: Put target creature card with mana value X exiled with this creature into its owner's graveyard.", "type_line": "Creature — Ooze", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Gelatinous Cube", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["engulf - when this creature enters, exile target non-ooze creature an opponent controls until this creature leaves the battlefield"], "layer": null}, "raw": "engulf - when this creature enters, exile target non-ooze creature an opponent controls until this creature leaves the battlefield"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["dissolve - {x}{b}"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put target creature card with mana value x exiled with this creature into its owner's graveyard"], "layer": null}, "timing_restriction": null, "raw": "dissolve - {x}{b}: put target creature card with mana value x exiled with this creature into its owner's graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func gelatinousCubeGame(t *testing.T) (*gameengine.GameState, *gameengine.Permanent, *gameengine.Permanent, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(gelatinousCubeRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Gelatinous Cube")
	gs := newGame(t, 2)
	ooze := addPerm(gs, 1, "Big Ooze", "creature", "ooze")
	ooze.Card.BasePower, ooze.Card.BaseToughness, ooze.Card.CMC = 9, 9, 6
	bear := addPerm(gs, 1, "Grizzly Bears", "creature", "bear")
	bear.Card.BasePower, bear.Card.BaseToughness, bear.Card.CMC = 2, 2, 2
	cube := addPerm(gs, 0, "Gelatinous Cube", "creature", "ooze")
	cube.Card.AST = ast
	cube.Card.BasePower, cube.Card.BaseToughness = 4, 3
	return gs, cube, bear, ooze
}

func TestGelatinousCube_EngulfExilesNonOozeUntilItLeaves(t *testing.T) {
	gs, cube, bear, ooze := gelatinousCubeGame(t)
	gameengine.InvokeETBHook(gs, cube)
	if !cardInZone(gs.Seats[1].Exile, bear.Card) {
		t.Fatal("Engulf did not exile the non-Ooze creature")
	}
	if cardInZone(gs.Seats[1].Exile, ooze.Card) {
		t.Fatal("Engulf exiled an Ooze")
	}
	gameengine.DestroyPermanent(gs, cube, nil)
	gameengine.DrainStack(gs)
	back := false
	for _, p := range gs.Seats[1].Battlefield {
		if p.Card == bear.Card {
			back = true
		}
	}
	if !back {
		t.Fatal("the engulfed creature did not return when the Cube left")
	}
}

func TestGelatinousCube_DissolveMovesExiledCardWithManaValueX(t *testing.T) {
	gs, cube, bear, _ := gelatinousCubeGame(t)
	gameengine.InvokeETBHook(gs, cube)
	gelatinousCubeDissolve(gs, cube, 1, map[string]interface{}{"x": 3, "from_stack": true})
	if !cardInZone(gs.Seats[1].Exile, bear.Card) {
		t.Fatal("X=3 moved a mana value 2 card")
	}
	gelatinousCubeDissolve(gs, cube, 1, map[string]interface{}{"x": 2, "from_stack": true})
	if !cardInZone(gs.Seats[1].Graveyard, bear.Card) {
		t.Fatal("Dissolve X=2 did not put the exiled Bears into its owner's graveyard")
	}
}
