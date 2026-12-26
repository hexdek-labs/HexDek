package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r9 g803 #1628-1630: Ulrich, enchanted with Giant Inheritance,
// attacked; its granted "whenever this creature attacks, create a Monster
// Role token attached to up to one target attacking creature" never
// happened, so it dealt 9 (4 + 5) instead of 10. Row is the verbatim prod
// entry.
const giantInheritanceRow = `{"name": "Giant Inheritance", "oracle_text": "Enchant creature\nEnchanted creature gets +5/+5 and has \"Whenever this creature attacks, create a Monster Role token attached to up to one target attacking creature.\" (Enchanted creature gets +1/+1 and has trample.)\nWhen this Aura is put into a graveyard from the battlefield, return it to its owner's hand.", "type_line": "Enchantment \u2014 Aura", "mana_cost": "{4}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Giant Inheritance", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_buff_grant", "args": [5, 5, "\"whenever this creature attacks, create a monster role token attached to up to one target attacking creature.\"", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature gets +5/+5 and has \"whenever this creature attacks, create a monster role token attached to up to one target attacking creature.\""}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "to_graveyard", "actor": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "intervening_if": null, "timing_restriction": null, "raw": "when this aura is put into a graveyard from the battlefield, return it to its owner's hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestGiantInheritance_AttackMakesAMonsterRole(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(giantInheritanceRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Giant Inheritance")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 1, "combat", "declare_attackers"
	ulrich := addBattlefield(gs, 1, "Ulrich of the Krallenhorde", 4, 4, "legendary", "creature", "human", "werewolf")
	aura := addBattlefield(gs, 1, "Giant Inheritance", 0, 0, "enchantment", "aura")
	aura.Card.AST = ast
	aura.AttachedTo = ulrich
	RegisterContinuousEffectsForPermanent(gs, aura)
	if got := gs.PowerOf(ulrich); got != 9 {
		t.Fatalf("enchanted Ulrich has power %d before attacking, want 9", got)
	}
	setPermFlag(ulrich, flagAttacking, true)
	fireAttackTriggers(gs, 1, []*Permanent{ulrich})
	DrainStack(gs)

	roles := 0
	for _, p := range gs.Seats[1].Battlefield {
		if p.IsRole() && p.AttachedTo == ulrich {
			roles++
			if p.Card.Name != "Monster" {
				t.Fatalf("Role named %q, want Monster (CR 111.10k)", p.Card.Name)
			}
		}
	}
	if roles != 1 {
		t.Fatalf("%d Roles attached to Ulrich, want 1", roles)
	}
	if got := gs.PowerOf(ulrich); got != 10 {
		t.Fatalf("Ulrich's power is %d with the Monster Role, want 10", got)
	}
	if !gs.HasKeywordOf(ulrich, "trample") {
		t.Fatal("the Monster Role didn't give trample")
	}
}
