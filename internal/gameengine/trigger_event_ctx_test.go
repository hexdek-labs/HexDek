package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "that player" / "that many" from the trigger's event context. Rows are
// verbatim prod ast_dataset.jsonl entries (export 2026-10-16).
const triggerCtxRows = `
{"name": "Virtus the Veiled", "oracle_text": "Partner with Gorm the Great (When this creature enters, target player may put Gorm into their hand from their library, then shuffle.)\nDeathtouch\nWhenever Virtus deals combat damage to a player, that player loses half their life, rounded up.", "type_line": "Legendary Creature — Azra Assassin", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Virtus the Veiled", "abilities": [{"__ast_type__": "Keyword", "name": "partner with gorm the great", "args": [], "raw": "partner with gorm the great"}, {"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "lose_half_life", "args": ["up"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever virtus deals combat damage to a player, that player loses half their life, rounded up"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Westgate Regent", "oracle_text": "Flying\nWard—Discard a card. (Whenever this creature becomes the target of a spell or ability an opponent controls, counter it unless that player discards a card.)\nWhenever this creature deals combat damage to a player, put that many +1/+1 counters on it.", "type_line": "Creature — Vampire", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Westgate Regent", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "ward", "args": ["discard a card"], "raw": "ward-discard a card"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "counters_var_on_this", "args": ["it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals combat damage to a player, put that many +1/+1 counters on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Aethertide Whale", "oracle_text": "Flying\nWhen this creature enters, you get six {E} (energy counters).\nPay {E}{E}{E}{E}: Return this creature to its owner's hand.", "type_line": "Creature — Whale", "mana_cost": "{4}{U}{U}", "cmc": 6.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Aethertide Whale", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "energy_gain", "args": ["you get six {e}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you get six {e} "}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["pay {e}{e}{e}{e}"]}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "timing_restriction": null, "raw": "pay {e}{e}{e}{e}: return this creature to its owner's hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ageless Entity", "oracle_text": "Whenever you gain life, put that many +1/+1 counters on this creature.", "type_line": "Creature — Elemental", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Ageless Entity", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "gain_life", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "counters_var_on_this", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you gain life, put that many +1/+1 counters on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func triggerCtxPerm(t *testing.T, gs *GameState, name string, pow, tough int) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(triggerCtxRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return addBattlefieldWithAST(gs, 0, name, pow, tough, ast, "creature")
}

func TestTriggerCtx_VirtusHalvesTheDamagedPlayersLife(t *testing.T) {
	gs := newFixtureGame(t)
	virtus := triggerCtxPerm(t, gs, "Virtus the Veiled", 1, 1)
	gs.Seats[1].Life = 40
	gs.Active = 0
	gs.Phase, gs.Step = "combat", "combat_damage"
	virtus.Flags["attacking"] = 1
	virtus.Flags["defender_seat"] = 1
	DealCombatDamageStep(gs, []*Permanent{virtus}, map[*Permanent][]*Permanent{}, false)
	DrainStack(gs)
	// 40 - 1 combat damage = 39, then loses half rounded up (20) = 19.
	if got := gs.Seats[1].Life; got != 19 {
		t.Errorf("defender life = %d, want 19 (39 then half rounded up)", got)
	}
	if n := virtus.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}
}

func TestTriggerCtx_WestgateRegentCountersEqualDamage(t *testing.T) {
	gs := newFixtureGame(t)
	regent := triggerCtxPerm(t, gs, "Westgate Regent", 4, 4)
	gs.Active = 0
	regent.Flags["attacking"] = 1
	regent.Flags["defender_seat"] = 1
	DealCombatDamageStep(gs, []*Permanent{regent}, map[*Permanent][]*Permanent{}, false)
	DrainStack(gs)
	if got := regent.Counters["+1/+1"]; got != 4 {
		t.Errorf("Westgate Regent got %d +1/+1 counters, want 4 (damage dealt)", got)
	}
}

func TestTriggerCtx_AethertideWhaleSixEnergy(t *testing.T) {
	gs := newFixtureGame(t)
	whale := triggerCtxPerm(t, gs, "Aethertide Whale", 6, 6)
	FirePermanentETBTriggers(gs, whale)
	DrainStack(gs)
	if got := GetEnergy(gs, 0); got != 6 {
		t.Errorf("energy after Aethertide Whale enters = %d, want 6", got)
	}
}

func TestTriggerCtx_AgelessEntityCountersEqualLifeGained(t *testing.T) {
	gs := newFixtureGame(t)
	entity := triggerCtxPerm(t, gs, "Ageless Entity", 4, 4)
	GainLife(gs, 0, 3, "test")
	DrainStack(gs)
	if got := entity.Counters["+1/+1"]; got != 3 {
		t.Errorf("Ageless Entity got %d counters after gaining 3, want 3", got)
	}
}
