package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// return_effect residuals ran the untargeted default bounce for every
// text, so "return this card to the battlefield" (Ichorid) and "return it
// to the battlefield tapped" (Tenacious Dead) threw an unrelated creature
// back to its owner's hand, and "return this vehicle to its owner's hand"
// (Smuggler's Buggy) bounced something other than the Buggy. Rows are
// verbatim prod ast_dataset.jsonl entries.
const returnEffectRows = `
{"name": "Ichorid", "oracle_text": "Haste\nAt the beginning of the end step, sacrifice this creature.\nAt the beginning of your upkeep, if this card is in your graveyard, you may exile a black creature card other than this card from your graveyard. If you do, return this card to the battlefield.", "type_line": "Creature — Horror", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Ichorid", "abilities": [{"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of the end step, sacrifice this creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if this card is in your graveyard, you may exile a black creature card other than this card from your graveyard"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Modification", "kind": "return_effect", "args": ["return this card to the battlefield"], "layer": null}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, if this card is in your graveyard, you may exile a black creature card other than this card from your graveyard. if you do, return this card to the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tenacious Dead", "oracle_text": "When this creature dies, you may pay {1}{B}. If you do, return it to the battlefield tapped under its owner's control.", "type_line": "Creature — Skeleton Warrior", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Tenacious Dead", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["pay {1}{b}"]}, "body": {"__ast_type__": "Modification", "kind": "return_effect", "args": ["return it to the battlefield tapped under its owner's control"], "layer": null}, "else_body": null}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, you may pay {1}{b}. if you do, return it to the battlefield tapped under its owner's control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Smuggler's Buggy", "oracle_text": "Hideaway 4 (When this artifact enters, look at the top four cards of your library, exile one face down, then put the rest on the bottom in a random order.)\nWhenever this Vehicle deals combat damage to a player, you may cast the exiled card without paying its mana cost. If you do, return this Vehicle to its owner's hand.\nCrew 2", "type_line": "Artifact — Vehicle", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Smuggler's Buggy", "abilities": [{"__ast_type__": "Keyword", "name": "hideaway", "args": [4], "raw": "hideaway 4"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["cast the exiled card without paying its mana cost"]}, "body": {"__ast_type__": "Modification", "kind": "return_effect", "args": ["return this vehicle to its owner's hand"], "layer": null}, "else_body": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this vehicle deals combat damage to a player, you may cast the exiled card without paying its mana cost. if you do, return this vehicle to its owner's hand"}, {"__ast_type__": "Keyword", "name": "crew", "args": [2], "raw": "crew 2"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func findReturnEffect(e gameast.Effect) *gameast.ModificationEffect {
	switch v := e.(type) {
	case *gameast.ModificationEffect:
		if v.ModKind == "return_effect" {
			return v
		}
	case *gameast.Sequence:
		for _, it := range v.Items {
			if r := findReturnEffect(it); r != nil {
				return r
			}
		}
	case *gameast.Conditional:
		return findReturnEffect(v.Body)
	case *gameast.Optional_:
		return findReturnEffect(v.Body)
	}
	return nil
}

// returnEffectGame seats four players, each with a creature; seat 0 also
// controls the named card. It returns the card's return_effect node.
func returnEffectGame(t *testing.T, name string) (*GameState, *Permanent, *gameast.ModificationEffect) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(returnEffectRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(9)), nil)
	gs.Turn, gs.Active = 4, 0
	for s := 0; s < 4; s++ {
		addCreature(gs, s, "Bear", 2, 2)
	}
	p := addCreature(gs, 0, name, 3, 3)
	p.Card.AST = ast
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			if r := findReturnEffect(tr.Effect); r != nil {
				return gs, p, r
			}
		}
	}
	t.Fatalf("%s has no return_effect", name)
	return nil, nil, nil
}

func TestReturnEffect_ToBattlefieldBouncesNothing(t *testing.T) {
	for _, name := range []string{"Ichorid", "Tenacious Dead"} {
		gs, p, eff := returnEffectGame(t, name)
		ResolveEffect(gs, p, eff)
		for s := 0; s < 4; s++ {
			if n := len(gs.Seats[s].Hand); n != 0 {
				t.Fatalf("%s: seat %d has %d cards in hand after %q; nothing should be bounced", name, s, n, modArgString(eff.Args, 0))
			}
		}
	}
}

func TestReturnEffect_SmugglersBuggyReturnsItself(t *testing.T) {
	gs, p, eff := returnEffectGame(t, "Smuggler's Buggy")
	ResolveEffect(gs, p, eff)
	if permanentOnBattlefield(gs, p) {
		t.Fatal("Smuggler's Buggy is still on the battlefield after returning itself to its owner's hand")
	}
	if len(gs.Seats[0].Hand) != 1 || gs.Seats[0].Hand[0] != p.Card {
		t.Fatalf("seat 0 hand %v, want just the Buggy", gs.Seats[0].Hand)
	}
	for s := 1; s < 4; s++ {
		if len(gs.Seats[s].Battlefield) != 1 || len(gs.Seats[s].Hand) != 0 {
			t.Fatalf("seat %d lost a creature to the Buggy's self-return", s)
		}
	}
}
