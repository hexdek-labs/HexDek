package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1292 — "Whenever one or more <Goblins / Vampires / Dragons> you control
// attack" (group_attack) was aliased to the bearer's own attack: a
// non-creature bearer (Glass-Cast Heart) never triggered, a creature
// bearer triggered only when it attacked itself. It now fires once per
// declaration when at least one matching creature attacks. Rows are
// verbatim prod ast_dataset.jsonl entries (2026-12-23 export).
const groupAttackRows = `
{"name": "Glass-Cast Heart", "oracle_text": "Whenever one or more Vampires you control attack, create a Blood token. (It's an artifact with \"{1}, {T}, Discard a card, Sacrifice this token: Draw a card.\")\n{B}, {T}, Pay 1 life: Create a 1/1 white and black Vampire creature token with lifelink.\n{B}{B}, {T}, Sacrifice this artifact and thirteen Blood tokens: Each opponent loses 13 life and you gain 13 life.", "type_line": "Artifact", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Glass-Cast Heart", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "group_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["blood", "artifact", "token"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more vampires you control attack, create a blood token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": 1, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["vampire"], "color": ["W", "B"], "keywords": ["lifelink"], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{b}, {t}, pay 1 life: create a 1/1 white and black vampire creature token with lifelink"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 13, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 13, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "timing_restriction": null, "raw": "{b}{b}, {t}, sacrifice this artifact and thirteen blood tokens: each opponent loses 13 life and you gain 13 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "General Kreat, the Boltbringer", "oracle_text": "Whenever one or more Goblins you control attack, create a 1/1 red Goblin creature token that's tapped and attacking.\nWhenever another creature you control enters, General Kreat deals 1 damage to each opponent.", "type_line": "Legendary Creature — Goblin Soldier", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "General Kreat, the Boltbringer", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "group_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create a 1/1 red goblin creature token that's tapped and attacking"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more goblins you control attack, create a 1/1 red goblin creature token that's tapped and attacking"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_typed_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["~ kreat deals 1 damage to each opponent"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another creature you control enters, ~ kreat deals 1 damage to each opponent"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func groupAttackAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(groupAttackRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func countNamed(gs *GameState, seat int, sub string) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Card != nil && strings.Contains(strings.ToLower(p.Card.Name+" "+strings.Join(p.Card.Types, " ")), sub) {
			n++
		}
	}
	return n
}

// Glass-Cast Heart (an artifact): a Vampire attacking makes one Blood.
func TestGroupAttack_GlassCastHeartTriggersOnVampireAttack(t *testing.T) {
	gs := sbGame(t)
	gs.Phase, gs.Step = "combat", "declare_attackers"
	addBattlefieldWithAST(gs, 0, "Glass-Cast Heart", 0, 0, groupAttackAST(t, "Glass-Cast Heart"), "artifact")
	v1 := addBattlefield(gs, 0, "Vampire A", 2, 2, "creature", "vampire")
	v2 := addBattlefield(gs, 0, "Vampire B", 2, 2, "creature", "vampire")
	before := countNamed(gs, 0, "blood")
	fireAttackTriggers(gs, 0, []*Permanent{v1, v2})
	DrainStack(gs)
	if got := countNamed(gs, 0, "blood") - before; got != 1 {
		t.Errorf("%d Blood tokens, want 1 (one trigger per declaration)", got)
	}
}

// General Kreat: a Goblin attacking while Kreat stays home triggers, and
// Kreat attacking with another Goblin triggers once, not twice.
func TestGroupAttack_GeneralKreatOncePerDeclaration(t *testing.T) {
	gs := sbGame(t)
	gs.Phase, gs.Step = "combat", "declare_attackers"
	kreat := addBattlefieldWithAST(gs, 0, "General Kreat, the Boltbringer", 2, 2, groupAttackAST(t, "General Kreat, the Boltbringer"), "legendary", "creature", "goblin", "soldier")
	gob := addBattlefield(gs, 0, "Goblin Guide", 2, 2, "creature", "goblin")
	before := len(gs.Seats[0].Battlefield)
	fireAttackTriggers(gs, 0, []*Permanent{gob})
	DrainStack(gs)
	if got := len(gs.Seats[0].Battlefield) - before; got != 1 {
		t.Fatalf("Kreat at home, Goblin attacks: %d tokens, want 1", got)
	}
	before = len(gs.Seats[0].Battlefield)
	fireAttackTriggers(gs, 0, []*Permanent{kreat, gob})
	DrainStack(gs)
	if got := len(gs.Seats[0].Battlefield) - before; got != 1 {
		t.Errorf("Kreat and a Goblin attack: %d tokens, want 1", got)
	}
}
