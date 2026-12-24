package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1292 — "Whenever you attack" triggers fired only for an attacking
// creature bearer (aliased to the creature's own attack). Rows are
// verbatim prod ast_dataset.jsonl entries.
const youAttackRows = `
{"name": "Family's Favor", "oracle_text": "Whenever you attack, put a shield counter on target attacking creature. Until end of turn, it gains \"Whenever this creature deals combat damage to a player, remove a shield counter from it. If you do, draw a card.\" (If a creature with a shield counter on it would be dealt damage or destroyed, remove a shield counter from it instead.)", "type_line": "Enchantment", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Family's Favor", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "shield", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["attacking"]}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you attack, put a shield counter on target attacking creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["until end of turn, it gains \"whenever this creature deals combat damage to a player, remove a shield counter from it. if you do, draw a card.\""], "layer": null}], "layer": null}, "raw": "until end of turn, it gains \"whenever this creature deals combat damage to a player, remove a shield counter from it. if you do, draw a card.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Military Intelligence", "oracle_text": "Whenever you attack with two or more creatures, draw a card.", "type_line": "Enchantment", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Military Intelligence", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_attack_with", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you attack with two or more creatures, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Labyrinth Adversary", "oracle_text": "Trample (This creature can deal excess combat damage to the player it's attacking.)\nWhenever you attack, you may pay {1}{R}. When you do, target creature can't block this turn.", "type_line": "Creature — Minotaur", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Labyrinth Adversary", "abilities": [{"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may pay {1}{r}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you attack, you may pay {1}{r}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "when_you_do", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "restriction", "args": ["target creature can't block this turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when you do, target creature can't block this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func youAttackGame(t *testing.T) (*GameState, func(string) *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(youAttackRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := sbGame(t)
	gs.Phase, gs.Step = "combat", "declare_attackers"
	add := func(name string) *Permanent {
		ast, _ := c.Get(name)
		return addBattlefieldWithAST(gs, 0, name, 0, 0, ast, "enchantment")
	}
	return gs, add
}

// Military Intelligence (an enchantment): two attackers draw a card, one
// does not.
func TestYouAttack_MilitaryIntelligenceCountsAttackers(t *testing.T) {
	gs, add := youAttackGame(t)
	add("Military Intelligence")
	a := addBattlefield(gs, 0, "Bear A", 2, 2, "creature")
	b := addBattlefield(gs, 0, "Bear B", 2, 2, "creature")
	fireAttackTriggers(gs, 0, []*Permanent{a})
	DrainStack(gs)
	if len(gs.Seats[0].Hand) != 0 {
		t.Fatalf("one attacker drew %d (needs two or more)", len(gs.Seats[0].Hand))
	}
	fireAttackTriggers(gs, 0, []*Permanent{a, b})
	DrainStack(gs)
	if len(gs.Seats[0].Hand) != 1 {
		t.Errorf("two attackers: hand %d, want 1", len(gs.Seats[0].Hand))
	}
}

// Family's Favor: a non-attacking enchantment triggers once per
// declaration, not once per attacker.
func TestYouAttack_FamilysFavorOncePerDeclaration(t *testing.T) {
	gs, add := youAttackGame(t)
	add("Family's Favor")
	a := addBattlefield(gs, 0, "Bear A", 2, 2, "creature")
	b := addBattlefield(gs, 0, "Bear B", 2, 2, "creature")
	a.Flags["attacking"], b.Flags["attacking"] = 1, 1
	fireAttackTriggers(gs, 0, []*Permanent{a, b})
	DrainStack(gs)
	shields := a.Counters["shield"] + b.Counters["shield"]
	if shields != 1 {
		t.Errorf("shield counters %d, want 1 (one trigger for the declaration)", shields)
	}
}

func TestYouAttack_Classifier(t *testing.T) {
	cases := map[string]youAttackSpec{
		"whenever you attack, draw a card":                                  {ok: true, min: 1},
		"whenever you attack with two or more creatures, draw a card":       {ok: true, min: 2},
		"whenever you attack with one or more dinosaurs, create a treasure": {ok: true, min: 1, subtype: "dinosaur"},
		"whenever you attack a player, scry 1":                              {ok: true, min: 1},
		"whenever you attack with exactly one creature, it gets +1/+1":      {ok: true, min: 1, exactly: 1},
		"whenever a creature you control attacks, scry 1":                   {},
	}
	for raw, want := range cases {
		if got := classifyYouAttack(raw); got != want {
			t.Errorf("%q: got %+v want %+v", raw, got, want)
		}
	}
}
