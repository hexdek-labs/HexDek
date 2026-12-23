package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Begin-combat double-fire gate. fireBeginningOfCombatTriggers pushed the
// AST begin-combat trigger AND CombatPhase then fired the per_card
// combat_begin handler for the same printed ability. Rows are verbatim
// prod ast_dataset.jsonl entries (export 2026-10-16).
const combatBeginGateRows = `
{"name": "Sam, Loyal Attendant", "oracle_text": "Partner with Frodo, Adventurous Hobbit (When this creature enters, target player may put Frodo into their hand from their library, then shuffle.)\nAt the beginning of combat on your turn, create a Food token. (It's an artifact with \"{2}, {T}, Sacrifice this token: You gain 3 life.\")\nActivated abilities of Foods you control cost {1} less to activate.", "type_line": "Legendary Creature — Halfling Peasant", "mana_cost": "{1}{G}{W}", "cmc": 3.0, "colors": ["G", "W"], "ast": {"__ast_type__": "CardAST", "name": "Sam, Loyal Attendant", "abilities": [{"__ast_type__": "Keyword", "name": "partner", "args": [], "raw": "partner with frodo, adventurous hobbit"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "combat_start_yours", "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["food", "artifact", "token"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of combat on your turn, create a food token"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "activated_abilities_cost_reduce", "args": ["foods", "{1}"], "layer": null}, "raw": "activated abilities of foods you control cost {1} less to activate"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rosa, Resolute White Mage", "oracle_text": "Reach (This creature can block creatures with flying.)\nAt the beginning of combat on your turn, put a +1/+1 counter on target creature you control. It gains lifelink until end of turn. (Damage dealt by the creature also causes you to gain that much life.)", "type_line": "Legendary Creature — Human Noble Cleric", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Rosa, Resolute White Mage", "abilities": [{"__ast_type__": "Keyword", "name": "reach", "args": [], "raw": "reach"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "combat_start_yours", "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of combat on your turn, put a +1/+1 counter on target creature you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_grant_multi", "args": ["lifelink"], "layer": null}, "raw": "it gains lifelink until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func combatBeginGateGame(t *testing.T, name string) (*gameengine.GameState, *gameengine.Permanent, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(combatBeginGateRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := newGame(t, 2)
	p := addPerm(gs, 0, name, "legendary", "creature")
	p.Card.AST = ast
	p.Card.BasePower, p.Card.BaseToughness = 2, 4
	bear := addPerm(gs, 0, "Grizzly Bears", "creature")
	bear.Card.BasePower, bear.Card.BaseToughness = 2, 2
	gs.Active = 0
	gameengine.CombatPhase(gs)
	gameengine.DrainStack(gs)
	return gs, p, bear
}

func TestCombatBeginGate_SamMakesOneFood(t *testing.T) {
	gs, _, _ := combatBeginGateGame(t, "Sam, Loyal Attendant")
	foods := 0
	for _, q := range gs.Seats[0].Battlefield {
		if q != nil && q.Card != nil && strings.Contains(strings.ToLower(q.Card.DisplayName()), "food") {
			foods++
		}
	}
	if foods != 1 {
		t.Errorf("Sam made %d Food in one beginning of combat, want 1", foods)
	}
}

func TestCombatBeginGate_RosaPutsOneCounter(t *testing.T) {
	gs, rosa, bear := combatBeginGateGame(t, "Rosa, Resolute White Mage")
	total := bear.Counters["+1/+1"] + rosa.Counters["+1/+1"]
	for _, q := range gs.Seats[0].Battlefield {
		if q != nil && q != rosa && q != bear {
			total += q.Counters["+1/+1"]
		}
	}
	if total != 1 {
		t.Errorf("Rosa placed %d +1/+1 counters in one beginning of combat, want 1", total)
	}
}
