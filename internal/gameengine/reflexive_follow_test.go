package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Reflexive "when you do" triggers (CR 603.12) and the "you may pay {N}" /
// "you may pay {E}{E}" kinds they hang off. Rows are verbatim prod
// ast_dataset.jsonl entries (export 2026-10-16).
const reflexiveRows = `
{"name": "Terra, Herald of Hope", "oracle_text": "Trance — At the beginning of combat on your turn, mill two cards. Terra gains flying until end of turn.\nWhenever Terra deals combat damage to a player, you may pay {2}. When you do, return target creature card with power 3 or less from your graveyard to the battlefield tapped.", "type_line": "Legendary Creature — Human Wizard Warrior", "mana_cost": "{R}{W}{B}", "cmc": 3.0, "colors": ["B", "R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Terra, Herald of Hope", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["trance - at the beginning of combat on your turn, mill two cards"], "layer": null}, "raw": "trance - at the beginning of combat on your turn, mill two cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["~ gains flying until end of turn"], "layer": null}, "raw": "~ gains flying until end of turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Modification", "kind": "pay_mana_typed", "args": [2], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ deals combat damage to a player, you may pay {2}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "when_you_do", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}, "intervening_if": null, "timing_restriction": null, "raw": "when you do, return target creature card with power 3 or less from your graveyard to the battlefield tapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Go-Shintai of Lost Wisdom", "oracle_text": "Flying\nAt the beginning of your end step, you may pay {1}. When you do, target player mills X cards, where X is the number of Shrines you control. (To mill a card, a player puts the top card of their library into their graveyard.)", "type_line": "Legendary Enchantment Creature — Shrine", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Go-Shintai of Lost Wisdom", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Modification", "kind": "pay_mana_typed", "args": [1], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, you may pay {1}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "when_you_do", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target player mills x cards, where x is the number of shrines you control"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when you do, target player mills x cards, where x is the number of shrines you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Guide of Souls", "oracle_text": "Whenever another creature you control enters, you gain 1 life and get {E} (an energy counter).\nWhenever you attack, you may pay {E}{E}{E}. When you do, put two +1/+1 counters and a flying counter on target attacking creature. It becomes an Angel in addition to its other types.", "type_line": "Creature — Human Cleric", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Guide of Souls", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_typed_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "gain_energy", "args": [1], "layer": null}, "raw": ""}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another creature you control enters, you gain 1 life and get {e} "}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Modification", "kind": "energy_pay", "args": ["you may pay {e}{e}{e}"], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you attack, you may pay {e}{e}{e}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "when_you_do", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put two +1/+1 counters and a flying counter on target attacking creature"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when you do, put two +1/+1 counters and a flying counter on target attacking creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_becomes", "args": ["it becomes an angel in addition to its other types"], "layer": null}, "raw": "it becomes an angel in addition to its other types"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func reflexiveSetup(t *testing.T, name string, types ...string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(reflexiveRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := newFixtureGame(t)
	for s := 0; s < 2; s++ {
		for i := 0; i < 20; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Filler", Owner: s})
		}
	}
	p := addBattlefieldWithAST(gs, 0, name, 2, 2, ast, types...)
	p.Card.TypeLine = "Creature — " + name
	return gs, p
}

// firstTriggerAt returns the card's n-th Triggered ability (0-based).
func firstTriggerAt(t *testing.T, p *Permanent, n int) *gameast.Triggered {
	t.Helper()
	k := 0
	for _, ab := range p.Card.AST.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			if k == n {
				return tr
			}
			k++
		}
	}
	t.Fatalf("%s has no trigger #%d", p.Card.Name, n)
	return nil
}

func TestReflexive_TerraPaysTwoThenReanimates(t *testing.T) {
	gs, terra := reflexiveSetup(t, "Terra, Herald of Hope", "legendary", "creature")
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Small Bear", Owner: 0,
		Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2})
	gs.Seats[0].ManaPool = 2
	PushTriggeredAbilityNode(gs, terra, firstTriggerAt(t, terra, 0))
	DrainStack(gs)
	if gs.Seats[0].ManaPool != 0 {
		t.Errorf("Terra should have paid {2}; pool = %d", gs.Seats[0].ManaPool)
	}
	found := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.Name == "Small Bear" {
			found = true
		}
	}
	if !found {
		t.Errorf("the reflexive 'when you do' reanimation did not happen")
	}
	if n := terra.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}
}

func TestReflexive_CannotPayNoFollower(t *testing.T) {
	gs, terra := reflexiveSetup(t, "Terra, Herald of Hope", "legendary", "creature")
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Small Bear", Owner: 0,
		Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2})
	gs.Seats[0].ManaPool = 1
	PushTriggeredAbilityNode(gs, terra, firstTriggerAt(t, terra, 0))
	DrainStack(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.Name == "Small Bear" {
			t.Errorf("with only {1} available nothing should be reanimated")
		}
	}
	if gs.Seats[0].ManaPool != 1 {
		t.Errorf("a failed payment must not spend mana; pool = %d", gs.Seats[0].ManaPool)
	}
}

func TestReflexive_GoShintaiPaysThenMills(t *testing.T) {
	gs, shintai := reflexiveSetup(t, "Go-Shintai of Lost Wisdom", "legendary", "enchantment", "creature", "shrine")
	shintai.Card.TypeLine = "Legendary Enchantment Creature — Shrine"
	gs.Seats[0].ManaPool = 1
	before := len(gs.Seats[1].Library)
	PushTriggeredAbilityNode(gs, shintai, firstTriggerAt(t, shintai, 0))
	DrainStack(gs)
	if got := before - len(gs.Seats[1].Library); got != 1 {
		t.Errorf("Go-Shintai milled %d, want 1 (one Shrine)", got)
	}
}

func TestReflexive_GuideOfSoulsPaysEnergy(t *testing.T) {
	gs, guide := reflexiveSetup(t, "Guide of Souls", "creature", "human", "cleric")
	GainEnergy(gs, 0, 3)
	PushTriggeredAbilityNode(gs, guide, firstTriggerAt(t, guide, 1))
	DrainStack(gs)
	if got := GetEnergy(gs, 0); got != 0 {
		t.Errorf("energy after paying {E}{E}{E} = %d, want 0", got)
	}
	if n := guide.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}
	reflexive := false
	for _, ev := range gs.EventLog {
		if ev.Kind == "reflexive_trigger" {
			reflexive = true
		}
	}
	if !reflexive {
		t.Errorf("paying the energy should fire the 'when you do' follower")
	}
}
