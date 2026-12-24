package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1292 — "gets +X/+X until end of turn, where X is ..." was exported as
// Buff{0, 0}: the X term was dropped and every such pump did nothing
// (Perrie, the Pulverizer's attack trigger was always +0/+0). Rows are
// verbatim prod ast_dataset.jsonl entries (2026-12-23 export).
const buffXRows = `
{"name": "Yew Spirit", "oracle_text": "{2}{G}{G}: This creature gets +X/+X until end of turn, where X is its power.", "type_line": "Creature — Spirit Treefolk", "mana_cost": "{4}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Yew Spirit", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 0, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{2}{g}{g}: this creature gets +x/+x until end of turn, where x is its power"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Elder of Laurels", "oracle_text": "{3}{G}: Target creature gets +X/+X until end of turn, where X is the number of creatures you control.", "type_line": "Creature — Human Advisor", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Elder of Laurels", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 0, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{3}{g}: target creature gets +x/+x until end of turn, where x is the number of creatures you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Perrie, the Pulverizer", "oracle_text": "When Perrie enters, put a shield counter on target creature. (If it would be dealt damage or destroyed, remove a shield counter from it instead.)\nWhenever Perrie attacks, target creature you control gains trample and gets +X/+X until end of turn, where X is the number of different kinds of counters among permanents you control.", "type_line": "Legendary Creature — Rhino Soldier", "mana_cost": "{1}{G}{W}{U}", "cmc": 4.0, "colors": ["G", "U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Perrie, the Pulverizer", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "shield", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, put a shield counter on target creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 0, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ attacks, target creature you control gains trample and gets +x/+x until end of turn, where x is the number of different kinds of counters among permanents you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func buffXAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(buffXRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func firstActivated(ast *gameast.CardAST) int {
	for i, ab := range ast.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			return i
		}
	}
	return -1
}

// Yew Spirit (3/3): "{2}{G}{G}: this creature gets +X/+X until end of
// turn, where X is its power" -> 6/6.
func TestBuffX_YewSpiritDoublesItsPower(t *testing.T) {
	gs := sbGame(t)
	ast := buffXAST(t, "Yew Spirit")
	yew := addBattlefieldWithAST(gs, 0, "Yew Spirit", 3, 3, ast, "creature", "spirit", "treefolk")
	p := EnsureTypedPool(gs.Seats[0])
	*p = ColoredManaPool{Any: 4}
	gs.Seats[0].ManaPool = 4
	if err := ActivateAbility(gs, 0, yew, firstActivated(ast), nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if gs.PowerOf(yew) != 6 || gs.ToughnessOf(yew) != 6 {
		t.Errorf("Yew Spirit %d/%d, want 6/6", gs.PowerOf(yew), gs.ToughnessOf(yew))
	}
}

// Elder of Laurels with three creatures: target creature gets +3/+3.
func TestBuffX_ElderOfLaurelsCountsCreatures(t *testing.T) {
	gs := sbGame(t)
	ast := buffXAST(t, "Elder of Laurels")
	elder := addBattlefieldWithAST(gs, 0, "Elder of Laurels", 2, 3, ast, "creature", "human", "advisor")
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	addBattlefield(gs, 0, "Llanowar Elves", 1, 1, "creature")
	p := EnsureTypedPool(gs.Seats[0])
	*p = ColoredManaPool{Any: 4}
	gs.Seats[0].ManaPool = 4
	tgt := []Target{{Kind: TargetKindPermanent, Permanent: bear, Seat: 0}}
	if err := ActivateAbility(gs, 0, elder, firstActivated(ast), tgt); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if gs.PowerOf(bear) != 5 || gs.ToughnessOf(bear) != 5 {
		t.Errorf("Grizzly Bears %d/%d, want 5/5", gs.PowerOf(bear), gs.ToughnessOf(bear))
	}
}

// Perrie's attack trigger with +1/+1 and shield counters among your
// permanents: the targeted creature gets +2/+2.
func TestBuffX_PerrieCountsCounterKinds(t *testing.T) {
	gs := sbGame(t)
	ast := buffXAST(t, "Perrie, the Pulverizer")
	perrie := addBattlefieldWithAST(gs, 0, "Perrie, the Pulverizer", 4, 4, ast, "creature", "rhino", "performer")
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	bear.Counters["+1/+1"] = 1
	perrie.Counters["shield"] = 1
	var trig *gameast.Triggered
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok && tr.Trigger.Event == "attack" {
			trig = tr
		}
	}
	if trig == nil {
		t.Fatal("no attack trigger")
	}
	before := gs.PowerOf(bear) + gs.PowerOf(perrie)
	PushTriggeredAbilityNode(gs, perrie, trig)
	DrainStack(gs)
	if got := gs.PowerOf(bear) + gs.PowerOf(perrie) - before; got != 2 {
		t.Errorf("pump +%d, want +2 (two counter kinds)", got)
	}
}
