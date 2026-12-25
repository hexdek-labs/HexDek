package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// A creature's own "This creature can't block / can't be blocked / can't
// attack or block" (a Static restriction) was never read by combat:
// Phantom Warrior was blocked, Gravecrawler blocked. Rows are verbatim
// prod ast_dataset.jsonl entries (2026-10-16 export).
const selfRestrictionRows = `
{"name": "Gravecrawler", "oracle_text": "This creature can't block.\nYou may cast this card from your graveyard as long as you control a Zombie.", "type_line": "Creature — Zombie", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Gravecrawler", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["cant_block"], "layer": null}, "raw": "this creature can't block"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "cast_from_gy", "args": ["you may cast this card from your graveyard as long as you control a zombie"], "layer": null}, "raw": "you may cast this card from your graveyard as long as you control a zombie"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Phantom Warrior", "oracle_text": "This creature can't be blocked.", "type_line": "Creature — Illusion Warrior", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Phantom Warrior", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["unblockable"], "layer": null}, "raw": "this creature can't be blocked"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Vigean Hydropon", "oracle_text": "Graft 5 (This creature enters with five +1/+1 counters on it. Whenever another creature enters, you may move a +1/+1 counter from this creature onto it.)\nThis creature can't attack or block.", "type_line": "Creature — Plant Mutant", "mana_cost": "{1}{G}{U}", "cmc": 3.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Vigean Hydropon", "abilities": [{"__ast_type__": "Keyword", "name": "graft", "args": [5], "raw": "graft 5"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["cant_attack_or_block"], "layer": null}, "raw": "this creature can't attack or block"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func selfRestrictionAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(selfRestrictionRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func TestSelfRestriction_CantBeBlocked(t *testing.T) {
	gs := newFixtureGame(t)
	pw := addBattlefieldWithAST(gs, 0, "Phantom Warrior", 2, 2, selfRestrictionAST(t, "Phantom Warrior"), "creature", "illusion", "warrior")
	bear := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature", "bear")
	if canBlockGS(gs, pw, bear) {
		t.Fatal("Phantom Warrior (can't be blocked) was blockable")
	}
	if !canBlockGS(gs, bear, pw) {
		t.Fatal("Phantom Warrior should still be able to block")
	}
}

func TestSelfRestriction_CantBlock(t *testing.T) {
	gs := newFixtureGame(t)
	gc := addBattlefieldWithAST(gs, 0, "Gravecrawler", 2, 1, selfRestrictionAST(t, "Gravecrawler"), "creature", "zombie")
	atk := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature", "bear")
	if canBlockGS(gs, atk, gc) {
		t.Fatal("Gravecrawler (can't block) could block")
	}
	gs.Turn = 3
	if !canAttackGS(gs, gc) {
		t.Fatal("Gravecrawler should still be able to attack")
	}
}

func TestSelfRestriction_CantAttackOrBlock(t *testing.T) {
	gs := newFixtureGame(t)
	vh := addBattlefieldWithAST(gs, 0, "Vigean Hydropon", 5, 5, selfRestrictionAST(t, "Vigean Hydropon"), "creature", "plant", "mutant")
	atk := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature", "bear")
	if canAttackGS(gs, vh) {
		t.Fatal("Vigean Hydropon (can't attack or block) could attack")
	}
	if canBlockGS(gs, atk, vh) {
		t.Fatal("Vigean Hydropon (can't attack or block) could block")
	}
}

// "Loses all abilities" removes the restriction (it is read through the
// layer system).
func TestSelfRestriction_GoneWhenAbilitiesLost(t *testing.T) {
	gs := newFixtureGame(t)
	pw := addBattlefieldWithAST(gs, 0, "Phantom Warrior", 2, 2, selfRestrictionAST(t, "Phantom Warrior"), "creature")
	bear := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature", "bear")
	pw.Card.AST = &gameast.CardAST{Name: "Phantom Warrior"}
	gs.InvalidateCharacteristicsCache()
	if !canBlockGS(gs, pw, bear) {
		t.Fatal("with no abilities, Phantom Warrior should be blockable")
	}
}
