package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Ability-word cast triggers on a permanent ("Opus — Whenever you cast an
// instant or sorcery spell, ...", "Flurry — Whenever you cast your second
// spell each turn, ...") fire (fireObserverCastTriggers unwraps the
// ability_word static). Candidate re-export rows, 4 seats.
func awCastGame(t *testing.T) (*GameState, *astload.Corpus) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(awCastRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(37)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "precombat_main", "main"
	return gs, c
}

func awCastSpell(gs *GameState) {
	card := &Card{Name: "Shock", Owner: 0, Types: []string{"instant"}}
	IncrementCastCount(gs, 0)
	FireCastTriggers(gs, 0, card)
	DrainStack(gs)
}

func TestAbilityWordCastTrigger_OpusColorstormStallion(t *testing.T) {
	gs, c := awCastGame(t)
	ast, _ := c.Get("Colorstorm Stallion")
	p := addBattlefieldWithAST(gs, 0, "Colorstorm Stallion", 3, 3, ast, "creature", "elemental", "horse")
	awCastSpell(gs)
	if got := gs.PowerOf(p); got != 4 {
		t.Fatalf("after an instant: power %d, want 4 (opus +1/+1)", got)
	}
}

func TestAbilityWordCastTrigger_FlurryJeskaiDevotee(t *testing.T) {
	gs, c := awCastGame(t)
	ast, _ := c.Get("Jeskai Devotee")
	p := addBattlefieldWithAST(gs, 0, "Jeskai Devotee", 2, 2, ast, "creature", "human", "monk")
	awCastSpell(gs)
	if got := gs.PowerOf(p); got != 2 {
		t.Fatalf("after the first spell: power %d, want 2", got)
	}
	awCastSpell(gs)
	if got := gs.PowerOf(p); got != 3 {
		t.Fatalf("after the second spell: power %d, want 3", got)
	}
}

const awCastRows = `{"name": "Colorstorm Stallion", "oracle_text": "Ward {1}, haste\nOpus — Whenever you cast an instant or sorcery spell, this creature gets +1/+1 until end of turn. If five or more mana was spent to cast that spell, create a token that's a copy of this creature.", "type_line": "Creature — Elemental Horse", "mana_cost": "{1}{U}{R}", "cmc": 3.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Colorstorm Stallion", "abilities": [{"__ast_type__": "Keyword", "name": "ward", "args": ["{1}"], "raw": "ward {1}"}, {"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["opus", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast an instant or sorcery spell, this creature gets +1/+1 until end of turn"}], "layer": null}, "raw": "opus - whenever you cast an instant or sorcery spell, this creature gets +1/+1 until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_mode_check", "args": ["five_or_more_mana_spent"], "layer": null}, "create a token that's a copy of this creature"], "layer": null}, "raw": "if five or more mana was spent to cast that spell, create a token that's a copy of this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Jeskai Devotee", "oracle_text": "Flurry — Whenever you cast your second spell each turn, this creature gets +1/+1 until end of turn.\n{1}: Add {U}, {R}, or {W}. Activate only once each turn.", "type_line": "Creature — Orc Monk", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Jeskai Devotee", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["flurry", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "ordinal_trigger_tail", "args": ["your second spell each turn, this creature gets +1/+1 until end of turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast your second spell each turn, this creature gets +1/+1 until end of turn"}], "layer": null}, "raw": "flurry - whenever you cast your second spell each turn, this creature gets +1/+1 until end of turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{U}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{R}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{W}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "pick": 1, "or_more": false}, "timing_restriction": "once_per_turn", "raw": "{1}: add {u}, {r}, or {w}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
