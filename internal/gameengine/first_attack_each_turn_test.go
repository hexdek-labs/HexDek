package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Whenever ~ attacks for the first time each turn, untap all creatures
// you control. After this phase, there is an additional combat phase."
// The trigger fired on every attack (each adding a combat, a loop) and the
// untap, exported behind its "for the first time each turn" condition,
// never happened. Rows are verbatim; four seats.
const firstAttackRows = `{"name": "Aurelia, the Warleader", "oracle_text": "Flying, vigilance, haste\nWhenever Aurelia attacks for the first time each turn, untap all creatures you control. After this phase, there is an additional combat phase.", "type_line": "Legendary Creature — Angel", "mana_cost": "{2}{R}{R}{W}{W}", "cmc": 6.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Aurelia, the Warleader", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "for_each_scaling", "args": ["for the first time each turn, untap all creatures you control"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ attacks for the first time each turn, untap all creatures you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "ExtraCombat", "kind": "extra_combat", "after_this": true}], "layer": null}, "raw": "after this phase, there is an additional combat phase"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Godo, Bandit Warlord", "oracle_text": "When Godo enters, you may search your library for an Equipment card, put it onto the battlefield, then shuffle.\nWhenever Godo attacks for the first time each turn, untap it and all Samurai you control. After this phase, there is an additional combat phase.", "type_line": "Legendary Creature — Human Barbarian", "mana_cost": "{5}{R}", "cmc": 6.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Godo, Bandit Warlord", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "equipment_card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}}, "intervening_if": null, "raw": "when ~ enters, you may search your library for an equipment card, put it onto the battlefield, then shuffle"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "for_each_scaling", "args": ["for the first time each turn, untap it and all samurai you control"], "layer": null}, "intervening_if": null, "raw": "whenever ~ attacks for the first time each turn, untap it and all samurai you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "ExtraCombat", "kind": "extra_combat", "after_this": true}], "layer": null}, "raw": "after this phase, there is an additional combat phase"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func firstAttackRun(t *testing.T, name string, subtype string, checkUntap bool) (*GameState, *Permanent, int) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(firstAttackRows))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(508)), nil)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 0, "combat", "declare_attackers"
	atk := addBattlefieldWithAST(gs, 0, name, 3, 4, a, "legendary", "creature", subtype)
	mate := addBattlefield(gs, 0, "Ally", 2, 2, "creature", subtype)
	combats := 0
	for i := 0; i < 2; i++ {
		atk.Tapped, mate.Tapped = true, true
		before := len(gs.EventLog)
		markAttackedThisTurn(gs, atk)
		fireAttackTriggers(gs, 0, []*Permanent{atk})
		DrainStack(gs)
		for _, e := range gs.EventLog[before:] {
			if e.Kind == "extra_combat" {
				combats++
			}
		}
		if checkUntap && i == 0 && mate.Tapped {
			t.Fatalf("%s's first attack untaps its controller's %s", name, subtype)
		}
	}
	return gs, mate, combats
}

func TestFirstAttack_AureliaOnlyOnce(t *testing.T) {
	_, mate, combats := firstAttackRun(t, "Aurelia, the Warleader", "angel", true)
	if combats != 1 {
		t.Fatalf("one additional combat, not one per attack: %d", combats)
	}
	if !mate.Tapped {
		t.Fatal("the second attack does not trigger, so nothing untaps")
	}
}

// Sibling (not on the benchmark): Godo, Bandit Warlord, the same trigger
// gate. (Its "untap it and all Samurai you control" is a separate residual
// gap and is not asserted here.)
func TestFirstAttack_GodoOnlyOnce(t *testing.T) {
	_, _, combats := firstAttackRun(t, "Godo, Bandit Warlord", "samurai", false)
	if combats != 1 {
		t.Fatalf("Godo: one additional combat, got %d", combats)
	}
}
