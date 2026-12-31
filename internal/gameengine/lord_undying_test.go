package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Mikaeus, the Unhallowed: "Other non-Human creatures you control get +1/+1
// and have undying." The lord tail parser dropped "undying" (not in the
// grant vocabulary), so the +1/+1 applied but nothing came back. Rows are
// verbatim; four seats.
const lordUndyingRows = `{"name": "Walking Ballista", "oracle_text": "This creature enters with X +1/+1 counters on it.\n{4}: Put a +1/+1 counter on this creature.\nRemove a +1/+1 counter from this creature: It deals 1 damage to any target.", "type_line": "Artifact Creature — Construct", "mana_cost": "{X}{X}", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Walking Ballista", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["x", "+1/+1"], "layer": null}, "raw": "this creature enters with x +1/+1 counters on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{4}", "generic": 4, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{4}: put a +1/+1 counter on this creature"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove a +1/+1 counter from this creature"]}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "remove a +1/+1 counter from this creature: it deals 1 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mikaeus, the Unhallowed", "oracle_text": "Intimidate (This creature can't be blocked except by artifact creatures and/or creatures that share a color with it.)\nWhenever a Human deals damage to you, destroy it.\nOther non-Human creatures you control get +1/+1 and have undying. (When a creature with undying dies, if it had no +1/+1 counters on it, return it to the battlefield under its owner's control with a +1/+1 counter on it.)", "type_line": "Legendary Creature — Zombie Cleric", "mana_cost": "{3}{B}{B}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Mikaeus, the Unhallowed", "abilities": [{"__ast_type__": "Keyword", "name": "intimidate", "args": [], "raw": "intimidate"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "deals_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a human deals damage to you, destroy it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "other_get_and_have", "args": ["non-human creatures", 1, 1, "undying"], "layer": null}, "raw": "other non-human creatures you control get +1/+1 and have undying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func lordUndyingGame(t *testing.T) (*GameState, *Permanent, func(string) *Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(lordUndyingRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(793)), nil)
	ma, _ := corpus.Get("Mikaeus, the Unhallowed")
	m := addBattlefieldWithAST(gs, 0, "Mikaeus, the Unhallowed", 5, 5, ma, "legendary", "creature", "zombie", "cleric")
	RegisterContinuousEffectsForPermanent(gs, m)
	return gs, m, func(n string) *Card {
		a, _ := corpus.Get(n)
		return &Card{Name: n, Owner: 0, AST: a}
	}
}

func luOnBF(gs *GameState, c *Card) *Permanent {
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == c {
			return p
		}
	}
	return nil
}

func TestLordUndying_MikaeusReturnsWalkingBallista(t *testing.T) {
	gs, _, get := lordUndyingGame(t)
	bc := get("Walking Ballista")
	bc.Types = []string{"artifact", "creature", "construct"}
	b := addBattlefieldWithAST(gs, 0, "Walking Ballista", 0, 0, bc.AST, "artifact", "creature", "construct")
	gs.InvalidateCharacteristicsCache()
	SacrificePermanent(gs, b, "test")
	DrainStack(gs)
	back := luOnBF(gs, b.Card)
	if back == nil {
		t.Fatal("undying from Mikaeus returns the Ballista")
	}
	if back.Counters["+1/+1"] != 1 {
		t.Fatalf("it returns with one +1/+1 counter, got %d", back.Counters["+1/+1"])
	}
}

// Sibling (not on the benchmark): Grizzly Bears under the same grant
// returns; a Human and Mikaeus himself ("other") do not.
func TestLordUndying_ScopeNonHumanOther(t *testing.T) {
	gs, m, _ := lordUndyingGame(t)
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature", "bear")
	human := addBattlefield(gs, 0, "Elite Vanguard", 2, 1, "creature", "human", "soldier")
	gs.InvalidateCharacteristicsCache()
	if !keywordActive(gs, bear, "undying") || keywordActive(gs, human, "undying") || keywordActive(gs, m, "undying") {
		t.Fatalf("undying: bear=%v human=%v mikaeus=%v, want true/false/false",
			keywordActive(gs, bear, "undying"), keywordActive(gs, human, "undying"), keywordActive(gs, m, "undying"))
	}
	SacrificePermanent(gs, bear, "test")
	SacrificePermanent(gs, human, "test")
	DrainStack(gs)
	if luOnBF(gs, bear.Card) == nil {
		t.Fatal("Grizzly Bears returns with undying")
	}
	if luOnBF(gs, human.Card) != nil {
		t.Fatal("a Human does not have undying")
	}
}
