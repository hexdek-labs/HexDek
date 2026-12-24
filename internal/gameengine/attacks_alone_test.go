package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Whenever a creature you control attacks alone" exports with event
// attack_alone, which aliases to "attack", so the trigger fired once per
// attacker on any attack. Tape r3 g201 #843-#853: three creatures attacked
// and Rafiq of the Many's trigger fired three times. CR 506.5: a creature
// attacks alone if it's the only creature declared as an attacker. The row
// is the verbatim prod ast_dataset.jsonl entry.
const attacksAloneRows = `{"name": "Rafiq of the Many", "oracle_text": "Exalted (Whenever a creature you control attacks alone, that creature gets +1/+1 until end of turn.)\nWhenever a creature you control attacks alone, it gains double strike until end of turn.", "type_line": "Legendary Creature — Human Knight", "mana_cost": "{1}{G}{W}{U}", "cmc": 4.0, "colors": ["G", "U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Rafiq of the Many", "abilities": [{"__ast_type__": "Keyword", "name": "exalted", "args": [], "raw": "exalted"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack_alone", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "double strike", "target": {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature you control attacks alone, it gains double strike until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func attacksAloneRafiq(t *testing.T, gs *GameState) *Permanent {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(attacksAloneRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Rafiq of the Many")
	rafiq := addBattlefieldWithAST(gs, 0, "Rafiq of the Many", 3, 3, ast, "creature", "human", "knight")
	return rafiq
}

func countTriggerFires(gs *GameState, source string) int {
	n := 0
	for _, e := range gs.EventLog {
		if e.Kind == "trigger_fires" && e.Source == source {
			n++
		}
	}
	return n
}

func TestAttacksAlone_NoTriggerOnAGroupAttack(t *testing.T) {
	gs := newCombatGame(t)
	rafiq := attacksAloneRafiq(t, gs)
	a := addVanillaAttacker(gs, 0, "Setessan Champion")
	b := addVanillaAttacker(gs, 0, "Thalia's Lieutenant")
	fireAttackTriggers(gs, 0, []*Permanent{a, b})
	DrainStack(gs)
	if n := countTriggerFires(gs, "Rafiq of the Many"); n != 0 {
		t.Errorf("Rafiq's attacks-alone trigger fired %d times on a two-creature attack", n)
	}
	for _, p := range []*Permanent{rafiq, a, b} {
		if gs.HasKeywordOf(p, "double strike") {
			t.Errorf("%s gained double strike from a two-creature attack", p.Card.Name)
		}
	}
}

func TestAttacksAlone_LoneAttackerGetsDoubleStrike(t *testing.T) {
	gs := newCombatGame(t)
	rafiq := attacksAloneRafiq(t, gs)
	a := addVanillaAttacker(gs, 0, "Setessan Champion")
	fireAttackTriggers(gs, 0, []*Permanent{a})
	DrainStack(gs)
	if n := countTriggerFires(gs, "Rafiq of the Many"); n != 1 {
		t.Errorf("Rafiq's trigger fired %d times for one creature attacking alone, want 1", n)
	}
	if !gs.HasKeywordOf(a, "double strike") {
		t.Errorf("the lone attacker did not gain double strike")
	}
	if gs.HasKeywordOf(rafiq, "double strike") {
		t.Errorf("Rafiq (not attacking) gained double strike")
	}
}

// Rafiq attacking alone himself: his own trigger fires once, on him.
func TestAttacksAlone_SelfAttackingAlone(t *testing.T) {
	gs := newCombatGame(t)
	rafiq := attacksAloneRafiq(t, gs)
	fireAttackTriggers(gs, 0, []*Permanent{rafiq})
	DrainStack(gs)
	if n := countTriggerFires(gs, "Rafiq of the Many"); n != 1 {
		t.Errorf("Rafiq attacking alone fired his trigger %d times, want 1", n)
	}
	if !gs.HasKeywordOf(rafiq, "double strike") {
		t.Errorf("Rafiq attacking alone did not gain double strike")
	}
}

// Rafiq attacking with another creature: no trigger.
func TestAttacksAlone_SelfInAGroup(t *testing.T) {
	gs := newCombatGame(t)
	rafiq := attacksAloneRafiq(t, gs)
	a := addVanillaAttacker(gs, 0, "Setessan Champion")
	fireAttackTriggers(gs, 0, []*Permanent{rafiq, a})
	DrainStack(gs)
	if n := countTriggerFires(gs, "Rafiq of the Many"); n != 0 {
		t.Errorf("Rafiq attacking with another creature fired his trigger %d times", n)
	}
}

var _ = gameast.Filter{}
